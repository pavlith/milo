<script lang="ts">
    import { onDestroy, type Snippet } from 'svelte';
    import * as AlertDialog from '@milo-platform/ui/alert-dialog';
    import { Button } from '@milo-platform/ui/button';
    import { Input } from '@milo-platform/ui/input';
    import {
        SettingsGroup,
        SettingsRow,
        SettingsChoice,
        SettingsToggle,
    } from '@milo-platform/ui/settings';
    import { ListView, ListItem } from '@milo-platform/view/list';
    import { UserThemeError } from './user-themes.svelte';
    import { appearanceFields } from './appearance-fields';
    import type { AppearanceRuntime } from './appearance.svelte';
    let {
        appearance,
        confirm,
        changeTheme, themeFeedback, themePending = false,
    }: {
        appearance: AppearanceRuntime;
        changeTheme?: (id: string) => void;
        themePending?: boolean;
        themeFeedback?: Snippet;
        confirm?: (message: string) => Promise<boolean>;
    } = $props();
    let pending = $state<{ message: string; resolve: (value: boolean) => void }>();
    function settle(value: boolean) {
        const request = pending;
        pending = undefined;
        request?.resolve(value);
    }
    function ask(message: string) {
        return confirm
            ? confirm(message)
            : new Promise<boolean>((resolve) => {
                  settle(false);
                  pending = { message, resolve };
              });
    }
    onDestroy(() => settle(false));
    const prefs = $derived(appearance.prefs);
    const id = $props.id();
    let picker: HTMLInputElement;
    let reading = $state(false);
    let failure = $state('');
    const busy = $derived(reading || themePending || appearance.userThemes.busy);
    async function importTheme(event: Event) {
        const input = event.currentTarget as HTMLInputElement;
        const file = input.files?.[0];
        input.value = '';
        if (!file || busy) return;
        reading = true;
        failure = '';
        try {
            if (file.size > 2 * 1024 * 1024) throw new UserThemeError('invalid');
            const source = await appearance.userThemes.import(
                await file.text(),
                file.name.replace(/\.json$/i, '')
            );
            if (!appearance.signal.aborted) prefs.theme = source.id;
        } catch (error) {
            if (!appearance.signal.aborted)
                failure = error instanceof UserThemeError ? error.code : 'invalid';
        } finally {
            reading = false;
        }
    }
    async function removeTheme(id: string, label: string) {
        if (busy || !(await ask(prefs.t('theme.removeConfirm').replace('${name}', label)))) return;
        failure = '';
        try {
            const selected = prefs.theme === id;
            await appearance.userThemes.remove(id);
            if (selected) changeTheme?.(prefs.theme);
        } catch (error) {
            if (!appearance.signal.aborted)
                failure = error instanceof UserThemeError ? error.code : 'storage';
        }
    }
    const fields = $derived(appearanceFields(appearance));
    const groups = $derived(new Map(fields.filter(field => field.id !== 'userThemes').map(field => [field.groupID, field.group])));
    function edit(input: HTMLInputElement, key: string) {
        prefs.update({ [key]: input.type === 'number' ? input.valueAsNumber : input.value });
        input.value = String(prefs.getSettings()[key]);
    }
</script>

{#each groups as [groupID, title] (groupID)}
    <SettingsGroup {title} fieldID={groupID}>
        {#each fields as field (field.id)}
            {#if field.id !== 'userThemes' && field.groupID === groupID}
                {@const key = field.id}
                {#if 'options' in field}
                    <SettingsChoice fieldID={key} label={field.name} disabled={key !== 'density' && busy}
                        value={prefs[field.id]} options={field.options} feedback={key === 'theme' ? themeFeedback : undefined}
                        change={value => {
                            if (key === 'theme' && changeTheme) changeTheme(value);
                            else prefs.update({ [key]: value });
                        }} />
                {:else if field.id === 'reducedMotion'}
                    <SettingsToggle fieldID={key} label={field.name} checked={prefs.reducedMotion}
                        change={value => prefs.reducedMotion = value} />
                {:else}
                    <SettingsRow fieldID={key}>
                        <label for={id + key}>{field.name}</label>
                        {#snippet actions()}
                            {#if 'min' in field}
                                <Input id={id + key} type="number" min={field.min} max={field.max} value={prefs[field.id]}
                                    class="w-20" onchange={event => edit(event.currentTarget, key)} />
                            {:else}
                                <Input id={id + key} value={prefs.fontFamily} maxlength={200}
                                    onchange={event => edit(event.currentTarget, key)} />
                            {/if}
                        {/snippet}
                    </SettingsRow>
                {/if}
            {/if}
        {/each}
    </SettingsGroup>
{/each}
<input hidden type="file" accept=".json,application/json" bind:this={picker} onchange={importTheme} />
<SettingsGroup fieldID="userThemes" title={prefs.t('theme.userThemes')}>
    {#snippet actions()}
        <Button size="sm" variant="outline" disabled={busy} onclick={() => picker.click()}>
            {prefs.t('theme.import')}
        </Button>
    {/snippet}
    {#if !appearance.userThemes.persistent}<p class="text-muted-foreground">
            {prefs.t('theme.sessionOnly')}
        </p>{/if}
    {#if failure}<p role="alert">{prefs.t('theme.error.' + failure)}</p>{/if}
    <ListView items={appearance.userThemes.items} keyOf={(theme) => theme.id}>
        {#snippet row(theme)}
            <ListItem>
                <SettingsRow>
                    {theme.label}
                    {#snippet actions()}
                        <Button
                            size="sm"
                            variant="ghost"
                            disabled={busy}
                            aria-label={prefs.t('theme.remove') + ' ' + theme.label}
                            onclick={() => removeTheme(theme.id, theme.label)}
                        >
                            {prefs.t('theme.remove')}
                        </Button>
                    {/snippet}
                </SettingsRow>
            </ListItem>
        {/snippet}
    </ListView>
</SettingsGroup>

<AlertDialog.Root
    open={!!pending}
    onOpenChange={(open) => {
        if (!open) settle(false);
    }}
>
    <AlertDialog.Content>
        <AlertDialog.Header>
            <AlertDialog.Title>{prefs.t('theme.remove')}</AlertDialog.Title>
            <AlertDialog.Description>{pending?.message}</AlertDialog.Description>
        </AlertDialog.Header>
        <AlertDialog.Footer>
            <AlertDialog.Cancel onclick={() => settle(false)}>
                {prefs.t('dialog.cancel')}
            </AlertDialog.Cancel>
            <AlertDialog.Action onclick={() => settle(true)}>
                {prefs.t('dialog.confirm')}
            </AlertDialog.Action>
        </AlertDialog.Footer>
    </AlertDialog.Content>
</AlertDialog.Root>
