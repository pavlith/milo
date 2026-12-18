<script lang="ts">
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
    import type { WorkbenchState } from '../workbench/state.svelte';
    let { bench }: { bench: WorkbenchState } = $props();
    const prefs = $derived(bench.prefs);
    const id = $props.id();
    let picker: HTMLInputElement;
    let reading = $state(false);
    let layoutSaving = $state(false);
    async function saveLayout() {
        layoutSaving = true;
        try {
            if (await bench.layout.flush()) bench.notify(prefs.t('layout.saved'));
        } finally {
            layoutSaving = false;
        }
    }
    let failure = $state('');
    const busy = $derived(reading || bench.userThemes.busy);
    async function importTheme(event: Event) {
        const input = event.currentTarget as HTMLInputElement;
        const file = input.files?.[0];
        input.value = '';
        if (!file || busy) return;
        reading = true;
        failure = '';
        try {
            if (file.size > 2 * 1024 * 1024) throw new UserThemeError('invalid');
            const source = await bench.userThemes.import(
                await file.text(),
                file.name.replace(/\.json$/i, '')
            );
            if (!bench.lifetime.disposed) prefs.theme = source.id;
        } catch (error) {
            if (!bench.lifetime.disposed)
                failure = error instanceof UserThemeError ? error.code : 'invalid';
        } finally {
            reading = false;
        }
    }
    async function removeTheme(id: string, label: string) {
        if (
            busy ||
            !(await bench.dialogs.confirm(prefs.t('theme.removeConfirm').replace('${name}', label)))
        )
            return;
        failure = '';
        try {
            await bench.userThemes.remove(id);
        } catch (error) {
            if (!bench.lifetime.disposed)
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
        options={bench.themes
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
            ...bench.themes.getThemes().map((theme) => ({ value: theme.id, label: themeLabel(theme) })),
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
    <SettingsChoice
        label={prefs.t('menu.iconTheme')}
        value={prefs.iconTheme}
        options={[...bench.icons.registry.values()].map((theme) => ({
            value: theme.id,
            label: theme.label ?? theme.id,
        }))}
        change={(value) => (prefs.iconTheme = value)}
    />
    <SettingsChoice
        label={prefs.t('menu.displayLanguage')}
        value={prefs.locale}
        options={prefs.languages.map((locale) => ({ value: locale.id, label: locale.name }))}
        change={(value) => prefs.setLocale(value)}
    />
    <SettingsToggle
        label={prefs.t('menu.showMenuBar')}
        checked={prefs.menu}
        change={(value) => (prefs.menu = value)}
    />
</SettingsGroup>
<SettingsGroup title={prefs.t('settings.editor')}>
    <SettingsRow>
        <label for={id}>{prefs.t('settings.fontSize')}</label>
        {#snippet actions()}
            <Input
                {id}
                type="number"
                min="10"
                max="32"
                step="1"
                value={prefs.fontSize}
                class="w-20"
                onchange={(event) => {
                    const value = event.currentTarget.valueAsNumber;
                    if (Number.isFinite(value)) prefs.update({ fontSize: value });
                    event.currentTarget.value = String(prefs.fontSize);
                }}
            />
        {/snippet}
    </SettingsRow>
    <SettingsToggle
        label={prefs.t('settings.wordWrap')}
        checked={prefs.wrap}
        change={(value) => (prefs.wrap = value)}
    />
    <SettingsToggle
        label={prefs.t('settings.minimap')}
        checked={prefs.minimap}
        change={(value) => (prefs.minimap = value)}
    />
    <SettingsRow>
        <Button size="sm" variant="outline" onclick={() => bench.openSettings()}>
            {prefs.t('settings.editJson')}
        </Button>
    </SettingsRow>
</SettingsGroup>

<input hidden type="file" accept=".json,application/json" bind:this={picker} onchange={importTheme} />
<SettingsGroup title={prefs.t('theme.userThemes')}>
    {#snippet actions()}
        <Button size="sm" variant="outline" disabled={busy} onclick={() => picker.click()}>
            {prefs.t('theme.import')}
        </Button>
    {/snippet}
    {#if !bench.userThemes.persistent}<p class="text-muted-foreground">
            {prefs.t('theme.sessionOnly')}
        </p>{/if}
    {#if failure}<p role="alert">{prefs.t('theme.error.' + failure)}</p>{/if}
    <ListView items={bench.userThemes.items} keyOf={(theme) => theme.id}>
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

<SettingsGroup title={prefs.t('layout.title')}>
    {#if !bench.layout.persistent}<p class="text-muted-foreground">
            {prefs.t('layout.sessionOnly')}
        </p>{/if}
    <SettingsRow>
        <Button
            size="sm"
            variant="outline"
            disabled={layoutSaving || !bench.layout.persistent}
            onclick={saveLayout}
        >
            {prefs.t('layout.save')}
        </Button>
        <Button
            size="sm"
            variant="ghost"
            disabled={layoutSaving}
            onclick={async () => {
                if (await bench.dialogs.confirm(prefs.t('layout.resetConfirm'))) bench.layout.reset();
            }}
        >
            {prefs.t('layout.reset')}
        </Button>
    </SettingsRow>
</SettingsGroup>
