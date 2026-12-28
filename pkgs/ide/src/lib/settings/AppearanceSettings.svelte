<script lang="ts">
    import { onDestroy } from 'svelte';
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
    import type { ColorTheme } from './themes.svelte';
    import type { AppearanceRuntime } from './appearance.svelte';
    let {
        appearance,
        confirm,
    }: { appearance: AppearanceRuntime; confirm?: (message: string) => Promise<boolean> } = $props();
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
    const busy = $derived(reading || appearance.userThemes.busy);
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
            await appearance.userThemes.remove(id);
        } catch (error) {
            if (!appearance.signal.aborted)
                failure = error instanceof UserThemeError ? error.code : 'storage';
        }
    }
    function themeLabel(theme: ColorTheme) {
        const keys: Record<string, string> = {
            system: 'theme.system',
            vs: 'theme.light',
            'vs-dark': 'theme.dark',
            'hc-black': 'theme.contrast',
        };
        return keys[theme.id] ? prefs.t(keys[theme.id]) : theme.label;
    }
</script>

<SettingsGroup title={prefs.t('menu.appearance')}>
    <SettingsChoice
        label={prefs.t('settings.shellTheme')}
        disabled={busy}
        value={prefs.theme}
        options={appearance.themes
            .getThemes()
            .map((theme) => ({ value: theme.id, label: themeLabel(theme) }))}
        change={(value) => (prefs.theme = value)}
    />
    <SettingsChoice
        label={prefs.t('settings.editorTheme')}
        disabled={busy}
        value={prefs.editorTheme}
        options={[
            { value: '', label: prefs.t('theme.followShell') },
            ...appearance.themes
                .getThemes()
                .map((theme) => ({ value: theme.id, label: themeLabel(theme) })),
        ]}
        change={(value) => (prefs.editorTheme = value)}
    />
    <SettingsChoice
        label={prefs.t('settings.density')}
        value={prefs.density}
        options={(['compact', 'comfortable', 'touch'] as const).map((value) => ({
            value,
            label: prefs.t('density.' + value),
        }))}
        change={(value) => (prefs.density = value)}
    />
</SettingsGroup>
<SettingsGroup title={prefs.t('menu.appearance')}>
    <SettingsRow>
        <label for={id}>{prefs.t('settings.fontFamily')}</label>
        {#snippet actions()}<Input
                {id}
                value={prefs.fontFamily}
                maxlength={200}
                onchange={(event) => prefs.update({ fontFamily: event.currentTarget.value })}
            />{/snippet}
    </SettingsRow>
    {#each [['uiFontSize', 10, 24], ['iconSize', 12, 28], ['radius', 0, 16], ['spacing', 0, 12]] as const as [key, min, max]}
        <SettingsRow>
            <label for={id + key}>{prefs.t('settings.' + key)}</label>
            {#snippet actions()}<Input
                    id={id + key}
                    type="number"
                    {min}
                    {max}
                    value={prefs[key]}
                    class="w-20"
                    onchange={(event) => prefs.update({ [key]: event.currentTarget.valueAsNumber })}
                />{/snippet}
        </SettingsRow>
    {/each}
    <SettingsToggle
        label={prefs.t('settings.reducedMotion')}
        checked={prefs.reducedMotion}
        change={(value) => (prefs.reducedMotion = value)}
    />
</SettingsGroup>
<input hidden type="file" accept=".json,application/json" bind:this={picker} onchange={importTheme} />
<SettingsGroup title={prefs.t('theme.userThemes')}>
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
