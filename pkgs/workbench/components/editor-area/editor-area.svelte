<script lang="ts">
    import { ResizableHandle, ResizablePane, ResizablePaneGroup } from "@milo-platform/ui/resizable";
    import type { EditorManager } from "@milo-platform/workbench/editors/manager";
    import { splitMinSize, type EditorChoice, type EditorGroup, type EditorWorkspace } from "@milo-platform/workbench/editors/model";
    import { useWorkbenchPresentation } from "@milo-platform/workbench/components/context";
    const { translate: t } = useWorkbenchPresentation();
    import EditorGroupPane from "./editor-group.svelte";

    interface Props {
        manager: EditorManager;
        workspace: EditorWorkspace;
        choices: readonly EditorChoice[];
    }

    let { manager, workspace, choices }: Props = $props();
    const { preferences } = useWorkbenchPresentation();
    let dragging = $state<string>();
    let left: ReturnType<typeof ResizablePane> | undefined = $state();
    const groupId = "milo.workbench.editors";
    function paneClass(group: EditorGroup) {
        if (!workspace.maximizedGroupId) return undefined;
        return workspace.maximizedGroupId === group.id ? "milo-editor-maximized" : "milo-editor-hidden";
    }
</script>

{#snippet editorGroup(group: EditorGroup, index: number)}
    <EditorGroupPane
        {manager}
        {group}
        {index}
        {choices}
        {dragging}
        ondragtab={(id) => (dragging = id)}
        focused={group.id === workspace.focusedGroupId}
        split={workspace.groups.length === 2}
        maximized={workspace.maximizedGroupId === group.id}
    />
{/snippet}

<ResizablePaneGroup
    id={groupId}
    autoSaveId={workspace.groups.length === 2 ? groupId : null}
    storage={preferences}
    direction="horizontal"
    keyboardResizeBy={2}
>
    <ResizablePane
        bind:this={left}
        id="editor-left"
        order={1}
        defaultSize={50}
        minSize={splitMinSize}
        class={paneClass(workspace.groups[0])}
    >
        {@render editorGroup(workspace.groups[0], 0)}
    </ResizablePane>
    {#if workspace.groups[1]}
        <ResizableHandle
            id="resize-editor"
            aria-label={$t("workbench.editor.resizeGroups")}
            data-editor-resizer
            class={workspace.maximizedGroupId ? "milo-editor-hidden" : undefined}
            ondblclick={() => left?.resize(50)}
        />
        <ResizablePane
            id="editor-right"
            order={2}
            defaultSize={50}
            minSize={splitMinSize}
            class={paneClass(workspace.groups[1])}
        >
            {@render editorGroup(workspace.groups[1], 1)}
        </ResizablePane>
    {/if}
</ResizablePaneGroup>

<style>
    /* Maximization is a transient presentation state, not a persisted PaneForge layout. */
    :global(.milo-editor-hidden) {
        display: none !important;
    }
    :global(.milo-editor-maximized) {
        flex: 1 1 0% !important;
        min-width: 0 !important;
    }
</style>
