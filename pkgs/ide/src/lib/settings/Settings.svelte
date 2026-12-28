<script lang="ts">
    import AppearanceSettings from './AppearanceSettings.svelte';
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
    let layoutSaving = $state(false);
    async function saveLayout() {
        layoutSaving = true;
        try {
            if (await bench.layout.flush()) bench.notify(prefs.t('layout.saved'));
        } finally {
            layoutSaving = false;
        }
    }
</script>

<AppearanceSettings
    appearance={bench.appearance}
    confirm={(message) => bench.dialogs.confirm(message)}
/>
<SettingsGroup title={prefs.t('menu.appearance')}>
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
