<script lang="ts">
    import type { Snippet } from 'svelte';
    import { onMount } from 'svelte';
    import { focusActiveEditor } from './focus';
    import Renderer from '@pavlith/ide/layout/renderer';
    import { editorTopology } from '@pavlith/ide/runtime/editors/topology';
    import type { EditorManager } from '@pavlith/ide/runtime/editors/manager';
    import type { EditorChoice, EditorWorkspace } from '@pavlith/ide/runtime/editors/model';
    import { useWorkbenchPresentation } from '@pavlith/ide/presentation/context';
    import EditorGroupPane from './editor-group.svelte';

    let {
        manager,
        workspace,
        choices = [],
        renderGroup,
        registerGroup,
    }: {
        manager: EditorManager;
        workspace: EditorWorkspace;
        choices?: readonly EditorChoice[];
        renderGroup?: Snippet<[string]>;
        registerGroup?: import('svelte').ComponentProps<typeof Renderer>['registerGroup'];
    } = $props();
    const { translate: t } = useWorkbenchPresentation();
    let dragging = $state<string>();
    onMount(() => {
        void focusActiveEditor(manager, true);
    });
    const topology = $derived(editorTopology(workspace.groups, workspace.layout));
</script>

{#snippet renderRegion(id: string)}
    {@const index = workspace.groups.findIndex((group) => group.id === id)}
    {@const group = workspace.groups[index]}
    {#if renderGroup}{@render renderGroup(id)}
    {:else if group}
        <EditorGroupPane
            {manager}
            {group}
            {index}
            {choices}
            {dragging}
            ondragtab={(id) => (dragging = id)}
            focused={group.id === workspace.focusedGroupId}
            split={workspace.groups.length > 1}
        />
    {/if}
{/snippet}

<Renderer
    node={topology.root}
    {renderRegion}
    maximizedRegion={workspace.maximizedGroupId}
    resizeLabel={$t('workbench.editor.resizeGroups')}
    registerGroup={registerGroup ?? (() => () => {})}
    onResetSplit={(id) => manager.resetLayoutSplit(id)}
    onSizes={(...args) => manager.captureLayout(...args)}
/>
