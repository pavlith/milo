<script lang="ts">
    import { onDestroy } from 'svelte';
    import { writable } from 'svelte/store';
    import EditorArea from '../../src/desktop/components/editor-area/editor-area.svelte';
    import { provideWorkbenchPresentation } from '../../src/shared/components/context.ts';
    import { provideActions } from '../../src/runtime/actions/context.ts';
    import { createWorkbenchRuntime } from '../../src/runtime/shared/runtime.ts';
    import { serializeEditorWorkspace } from '../../src/runtime/editors/persistence.ts';
    import type { Translate } from '../../src/runtime/model/text.ts';
    import { focusActiveEditor } from '../../src/desktop/components/editor-area/focus';
    import RuntimeEditor from './RuntimeEditor.svelte';

    let { name }: { name: string } = $props();
    const runtime = createWorkbenchRuntime({ context: () => ({ layer: 'workbench', flags: [] }), report: () => {} });
    const { manager, registry } = runtime;
    registry.register({ id: 'test.resource', ownerId: 'test', title: 'Resource', kind: 'resource',
        describe: resource => ({ title: resource }), canRestore: () => true,
        load: async () => ({ default: RuntimeEditor }) });
    manager.restore({ groups: [{ id: 'restored-group', activeId: 'restored-tab', tabs: [{ id: 'restored-tab', ownerId: 'test', editorTypeId: 'test.resource', resource: 'Draft' }] }], focusedGroupId: 'restored-group' });
    let workspace = $state.raw(manager.state);
    const stop = manager.subscribe(value => workspace = value);
    onDestroy(() => { stop(); void runtime.lifetime.dispose(); });
    provideActions(runtime.actions);
    provideWorkbenchPresentation({ translate: writable<Translate>(text => typeof text === 'string' ? text : text.en),
        preferences: { getItem: () => null, setItem: () => {}, removeItem: () => {} } });
</script>
<section aria-label={name}>
    <button onclick={() => focusActiveEditor(manager)}>Focus editor</button>
    <button onclick={() => manager.split('horizontal')}>Split right</button>
    <button onclick={() => manager.split('vertical')}>Split down</button>
    <button onclick={() => manager.toggleMaximizeGroup(manager.focusedGroup.id)}>Maximize group</button>
    <button onclick={() => manager.mergeGroups()}>Merge groups</button>
    <output aria-label="Editor snapshot">{JSON.stringify(serializeEditorWorkspace(workspace, registry))}</output>
    <div style="width: 720px; height: 360px; display: flex;">
        <EditorArea {manager} {workspace} choices={[]} />
    </div>
</section>
