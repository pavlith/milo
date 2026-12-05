<script lang="ts">
    import { horizontalScroll } from "@milo-platform/workbench/components/horizontal-scroll";
    import { Button } from "@milo-platform/ui/button";
    import { cn } from "@milo-platform/ui/utils";
    import type { EditorManager } from "@milo-platform/workbench/editors/manager";
    import { activeTab, type CloseMode, type EditorChoice, type EditorGroup } from "@milo-platform/workbench/editors/model";
    import { useActions } from "@milo-platform/workbench/actions/context";
    import { actionIDs, welcomeEditor } from "@milo-platform/workbench/actions/ids";
    import { useWorkbenchPresentation } from "@milo-platform/workbench/components/context";
    const { translate: t } = useWorkbenchPresentation();
    import EditorRenderer from "./editor-renderer.svelte";
    import EditorTab from "./editor-tab.svelte";
    import { focusActiveEditor } from "./focus";
    import { tabNavigationTarget } from "./tab-navigation.ts";
    import { EmptyState } from "@milo-platform/ui/empty-state";
    import OpenEditorMenu from "./open-editor-menu.svelte";

    interface Props {
        manager: EditorManager;
        group: EditorGroup;
        choices: readonly EditorChoice[];
        focused: boolean;
        split: boolean;
        maximized: boolean;
        index: number;
        dragging: string | undefined;
        ondragtab: (id: string | undefined) => void;
    }

    const dragType = "application/x-milo-editor-tab";
    let { manager, group, choices, focused, split, maximized, index, dragging, ondragtab }: Props = $props();

    const actions = useActions();
    let active = $derived(activeTab(group));
    let dropBefore = $state<string | null>();
    let contentDrop = $state(false);

    let welcome = $derived(choices.find(({ id }) => id === welcomeEditor));

    const close = async (mode: CloseMode, id: string) => {
        if (mode === "self") {
            await actions.invoke({ id: actionIDs.closeTab, args: { tab: id } });
            return;
        }
        const focusedTab = document.activeElement?.closest<HTMLElement>("[data-tab]")?.dataset.tab;
        if (await manager.close(group.id, mode, id)) {
            if (focused && (!focusedTab || !manager.focusedGroup.tabs.some((tab) => tab.id === focusedTab))) {
                void focusActiveEditor(manager);
            }
        }
    };

    function navigateTab(event: KeyboardEvent, id: string) {
        const rtl = event.currentTarget instanceof HTMLElement && getComputedStyle(event.currentTarget).direction === "rtl";
        const target = tabNavigationTarget(group.tabs.map((tab) => tab.id), id, event, rtl);
        if (!target) return;
        event.preventDefault();
        event.stopPropagation();
        manager.focusTab(target);
        void focusActiveEditor(manager);
    }

    const startDrag = (event: DragEvent, id: string) => {
        if (!event.dataTransfer) return;
        event.dataTransfer.setData(dragType, id);
        event.dataTransfer.effectAllowed = "move";
        ondragtab(id);
    };

    const insertionPoint = (event: DragEvent) => {
        const element = (event.target as Element | null)?.closest<HTMLElement>("[data-tab]");
        if (!element) return null;
        const bounds = element.getBoundingClientRect();
        const index = group.tabs.findIndex((tab) => tab.id === element.dataset.tab);
        return (event.clientX < bounds.x + bounds.width / 2 ? group.tabs[index] : group.tabs[index + 1])?.id ?? null;
    };

    const dragOver = (event: DragEvent) => {
        if (!dragging || !event.dataTransfer?.types.includes(dragType)) return;
        event.preventDefault();
        event.dataTransfer.dropEffect = "move";
        dropBefore = insertionPoint(event);
    };

    const leave = (event: DragEvent) => {
        if (event.relatedTarget instanceof Node && (event.currentTarget as HTMLElement).contains(event.relatedTarget))
            return;
        dropBefore = undefined;
    };

    const contentDragOver = (event: DragEvent) => {
        if (!dragging || group.tabs.some((tab) => tab.id === dragging) || !event.dataTransfer?.types.includes(dragType))
            return;
        event.preventDefault();
        event.dataTransfer.dropEffect = "move";
        contentDrop = true;
    };

    const contentDragLeave = (event: DragEvent) => {
        if (event.relatedTarget instanceof Node && (event.currentTarget as HTMLElement).contains(event.relatedTarget))
            return;
        contentDrop = false;
    };

    const contentDropTab = (event: DragEvent) => {
        contentDrop = false;
        const id = event.dataTransfer?.getData(dragType);
        if (!id || id !== dragging || group.tabs.some((tab) => tab.id === id)) return;
        event.preventDefault();
        manager.moveTab(id, group.id);
        ondragtab(undefined);
        void focusActiveEditor(manager);
    };

    const drop = (event: DragEvent) => {
        const id = event.dataTransfer?.getData(dragType);
        if (!id || id !== dragging) return;
        event.preventDefault();
        const before = insertionPoint(event);
        manager.moveTab(id, group.id, before ?? undefined);
        dropBefore = undefined;
        ondragtab(undefined);
        void focusActiveEditor(manager);
    };
</script>

<section
    id={"editor-group-" + group.id}
    data-editor-group={group.id}
    data-focused={focused}
    aria-label={$t("workbench.editor.group", index + 1)}
    class="flex h-full min-w-0 flex-col"
    onfocusin={() => manager.focusGroup(group.id)}
    onpointerdown={() => manager.focusGroup(group.id)}
>
    <!-- The strip draws its own baseline; an opaque active tab covers it. -->
    <div class="bg-sidebar h-editor-tab min-h-editor-tab flex w-full items-stretch shadow-[inset_0_-1px_0_var(--border)]">
        <div
            class={cn(
                "flex min-w-0 flex-1 scrollbar-none overflow-x-auto",
                dragging && dropBefore !== undefined && "bg-accent",
                dragging && dropBefore === null && "shadow-[inset_-2px_0_var(--ring)]"
            )}
            use:horizontalScroll
            role="group"
            aria-label={$t("workbench.editor.tabs")}
            ondragover={dragOver}
            ondragleave={leave}
            ondrop={drop}
        >
            {#each group.tabs as tab (tab.id)}
                <div
                    id={"editor-tab-" + tab.id}
                    class={cn("shrink-0", dragging && dropBefore === tab.id && "shadow-[inset_2px_0_var(--ring)]")}
                    data-tab={tab.id}
                    role="presentation"
                    draggable="true"
                    ondragstart={(event) => startDrag(event, tab.id)}
                    ondragend={() => {
                        dropBefore = undefined;
                        contentDrop = false;
                        ondragtab(undefined);
                    }}
                >
                    <EditorTab
                        tabId={tab.id}
                        name={$t(tab.title)}
                        icon={tab.icon}
                        active={group.activeId === tab.id}
                        focusedGroup={focused}
                        pinned={tab.pinned}
                        dirty={tab.dirty}
                        preview={tab.preview}
                        canMoveLeft={manager.canStepTab(group, tab.id, -1)}
                        canMoveRight={manager.canStepTab(group, tab.id, 1)}
                        onclick={() => manager.focusTab(tab.id)}
                        onkeydown={(event) => navigateTab(event, tab.id)}
                        onclose={(mode) => close(mode, tab.id)}
                        onpin={(pinned) => manager.pin(tab.id, pinned)}
                        onmove={(direction) => manager.stepTab(tab.id, direction)}
                        onpromote={() => manager.promote(tab.id)}
                        onnew={tab.resource === undefined
                            ? undefined
                            : () => {
                                  manager.open(tab, { groupId: group.id, newInstance: true });
                                  void focusActiveEditor(manager);
                              }}
                        onothergroup={() => void actions.invoke({ id: actionIDs.moveGroup, args: { tab: tab.id } })}
                    />
                </div>
            {/each}
        </div>

        <OpenEditorMenu
            {choices}
            tabs={group.tabs}
            activeId={group.activeId}
            onselecttab={(id) => void actions.invoke({ id: actionIDs.focusTab, args: { tab: id } })}
            onopen={(choice) =>
                void actions.invoke({ id: actionIDs.openEditor, args: { choice: choice.id, group: group.id } })}
            onsplit={!split && index === 0
                ? () => void actions.invoke({ id: actionIDs.split, args: { group: group.id } })
                : undefined}
            onfocusother={split
                ? () => void actions.invoke({ id: actionIDs.focusOther, args: { group: group.id } })
                : undefined}
            {maximized}
            onmaximize={split
                ? () => void actions.invoke({ id: actionIDs.maximizeGroup, args: { group: group.id } })
                : undefined}
            onmerge={split
                ? () => void actions.invoke({ id: actionIDs.mergeGroups, args: { group: group.id } })
                : undefined}
            onclosegroup={split
                ? () => void actions.invoke({ id: actionIDs.closeGroup, args: { group: group.id } })
                : undefined}
        />
    </div>

    <div
        class={cn(
            "@container/editor bg-background min-h-0 flex-1 overflow-auto",
            dragging && contentDrop && "ring-ring ring-2 ring-inset"
        )}
        role="group"
        aria-label={$t("workbench.editor")}
        ondragover={contentDragOver}
        ondragleave={contentDragLeave}
        ondrop={contentDropTab}
    >
        {#if active}
            {#each group.tabs.filter(tab => tab.id === active?.id || tab.dirty) as tab (tab.id)}
                <div class={["h-full min-h-0", tab.id !== active.id && "hidden"]} inert={tab.id !== active.id}>
                    <EditorRenderer {manager} {tab} onclose={() => close("self", tab.id)} />
                </div>
            {/each}
        {:else}
            <div class="flex h-full flex-col items-center justify-center gap-3 p-3 text-center">
                <EmptyState class="text-muted-foreground text-sm" message={$t("pane.empty.title")} />
                {#if welcome}
                    <Button
                        size="sm"
                        variant="outline"
                        onclick={() =>
                            void actions.invoke({
                                id: actionIDs.openEditor,
                                args: { choice: welcome.id, group: group.id },
                            })}
                    >
                        {$t("workbench.openWelcome")}
                    </Button>
                {/if}
            </div>
        {/if}
    </div>
</section>
