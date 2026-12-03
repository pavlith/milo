<script lang="ts">
    import { ResizableHandle, ResizablePane, ResizablePaneGroup } from "$lib/components/ui/resizable";
    import type { EditorManager } from "$lib/editors/manager";
    import { splitMinSize, type EditorChoice, type EditorGroup, type EditorWorkspace } from "$lib/editors/model";
    import { t } from "$lib/i18n";
    import EditorGroupPane from "./editor-group.svelte";

    interface Props {
        manager: EditorManager;
        workspace: EditorWorkspace;
        choices: readonly EditorChoice[];
    }

    let { manager, workspace, choices }: Props = $props();
    let dragging = $state<string>();
    let left: ReturnType<typeof ResizablePane> | undefined = $state();
    const groupId = "milo.workbench.editors";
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
    />
{/snippet}

<ResizablePaneGroup
    id={groupId}
    autoSaveId={workspace.groups.length === 2 ? groupId : null}
    direction="horizontal"
    keyboardResizeBy={2}
>
    <ResizablePane bind:this={left} id="editor-left" order={1} defaultSize={50} minSize={splitMinSize}>
        {@render editorGroup(workspace.groups[0], 0)}
    </ResizablePane>
    {#if workspace.groups[1]}
        <ResizableHandle
            id="resize-editor"
            aria-label={$t("workbench.editor.resizeGroups")}
            data-editor-resizer
            ondblclick={() => left?.resize(50)}
        />
        <ResizablePane id="editor-right" order={2} defaultSize={50} minSize={splitMinSize}>
            {@render editorGroup(workspace.groups[1], 1)}
        </ResizablePane>
    {/if}
</ResizablePaneGroup>
