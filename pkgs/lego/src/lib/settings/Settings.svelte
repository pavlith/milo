<script lang="ts">
    import { Button } from '../components/ui/button';
    import type { WorkbenchState } from '../workbench/state.svelte';
    let { bench }: { bench: WorkbenchState } = $props();
    const prefs = $derived(bench.prefs);
</script>

<label>
    {prefs.t('menu.colorTheme')}
    <select bind:value={prefs.theme}>
        {#each bench.themes.getThemes() as theme}<option value={theme.id}>
                {theme.label}
            </option>{/each}
    </select>
</label>
<label>
    {prefs.t('menu.iconTheme')}
    <select bind:value={prefs.iconTheme}>
        {#each bench.icons.registry.values() as theme}<option value={theme.id}>
                {theme.label ?? theme.id}
            </option>{/each}
    </select>
</label>
<label>
    {prefs.t('menu.displayLanguage')}
    <select bind:value={prefs.locale}>
        {#each prefs.languages as locale}<option value={locale.id}>{locale.name}</option>{/each}
    </select>
</label>
<label>
    Font size · {prefs.fontSize}px<input
        class="w-full"
        type="range"
        min="10"
        max="32"
        bind:value={prefs.fontSize}
    />
</label>
<label><input type="checkbox" bind:checked={prefs.menu} /> {prefs.t('menu.showMenuBar')}</label>
<label><input type="checkbox" bind:checked={prefs.wrap} /> Word wrap</label>
<label><input type="checkbox" bind:checked={prefs.minimap} /> Minimap</label>
<Button size="sm" variant="outline" onclick={() => bench.controllers.settings.open()}>
    Edit settings.json
</Button>

<style>
    label {
        display: block;
    }
    select {
        display: block;
        width: 100%;
        padding: 5px;
        background: var(--color-muted);
        border-radius: 4px;
    }
</style>
