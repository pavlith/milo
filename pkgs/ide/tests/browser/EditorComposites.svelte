<script lang="ts">
    import { onDestroy } from 'svelte';
    import { EditorTabs } from '@milo-platform/ui/editor-tabs';
    import { Input } from '@milo-platform/ui/input';
    import DialogHost from '../../src/lib/workbench/dialogs/DialogHost.svelte';
    import Settings from '../../src/lib/settings/Settings.svelte';
    import { WorkbenchState } from '../../src/lib/workbench/state.svelte';
    const bench = new WorkbenchState({ name: 'Settings fixture', files: [], defaultLocale: 'ru' });
    onDestroy(() => bench.disposeRegistrations());
    let items = $state(['First', 'Second', 'Protected']);
    let active = $state('First');
    function close(item: string) {
        if (item === 'Protected') return false;
        items = items.filter((value) => value !== item);
        if (active === item) active = items[0] ?? '';
        return true;
    }
</script>

<section aria-label="Editor fixture" class="ide" style="height: 160px">
    <EditorTabs
        {items}
        keyOf={(item) => item}
        titleOf={(item) => item}
        activeKey={active}
        label="Documents"
        toolbarLabel="Document actions"
        closeLabel={(item) => 'Close ' + item}
        select={(item) => (active = item)}
        {close}
        dirty={(item) => item === 'Protected'}
    >
        <Input aria-label="Persistent editor input" />
        <output aria-label="Active document">{active}</output>
    </EditorTabs>
</section>
<section aria-label="Settings fixture" class="ide">
    <Settings {bench} />
    <output aria-label="Settings state">
        {bench.prefs.wrap ? 'wrap' : 'nowrap'}
        {bench.prefs.fontSize}
    </output>
</section>

<DialogHost dialogs={bench.dialogs} t={(key) => bench.prefs.t(key)} />
