<script lang="ts">
    import type { Snippet } from 'svelte';
    import { editorDragType, readEditorDrag, writeEditorDrag } from '../../../runtime/editors/drag';
    import type { EditorTab as Tab } from '../../../runtime/editors/model';
    import { EditorTabs } from '@milo-platform/ui/editor-tabs';
    import { Button } from '@milo-platform/ui/button';
    import { cn } from '@milo-platform/ui/utils';
    import type { EditorManager } from '@pavlith/ide/runtime/editors/manager';
    import {
        activeTab,
        type CloseMode,
        type EditorChoice,
        type EditorGroup,
    } from '@pavlith/ide/runtime/editors/model';
    import { useActions } from '@pavlith/ide/runtime/actions/context';
    import { actionIDs, welcomeEditor } from '@pavlith/ide/runtime/actions/ids';
    import { useWorkbenchPresentation } from '@pavlith/ide/presentation/context';
    const { translate: t } = useWorkbenchPresentation();
    import EditorRenderer from './editor-renderer.svelte';
    import EditorTab from './editor-tab.svelte';
    import { focusActiveEditor } from './focus';
    import { EmptyState } from '@milo-platform/ui/empty-state';
    import ShellAction from '../../../shared/components/shell-action.svelte';
    import { Columns2, Rows2, X } from '@lucide/svelte';

    interface Props {
        manager: EditorManager;
        group: EditorGroup;
        choices?: readonly EditorChoice[];
        focused: boolean;
        split: boolean;
        index: number;
        dragging?: string;
        ondragtab?: (id: string | undefined) => void;
        selectTab?: (tab: Tab) => void;
        closeTabs?: (mode: CloseMode, id: string) => Promise<unknown>;
        renderLabel?: Snippet<[Tab]>;
        tabMenu?: Snippet<[Tab]>;
        toolbar?: Snippet;
        breadcrumbs?: Snippet;
        empty?: Snippet;
        keepAlive?: (tab: Tab) => boolean;
        dirty?: (tab: Tab) => boolean;
        dropResource?: (event: DragEvent, index: number) => void;
        dragResource?: (event: DragEvent, tab: Tab) => void;
        splitGroup?: (direction: 'horizontal' | 'vertical') => void;
        closeGroup?: () => void;
        moveToGroup?: (tab: Tab) => void;
    }

    let {
        manager,
        group,
        choices = [],
        focused,
        split,
        index,
        dragging,
        ondragtab = () => {},
        selectTab,
        closeTabs,
        renderLabel,
        tabMenu,
        toolbar,
        breadcrumbs,
        empty,
        keepAlive = (tab) => tab.dirty,
        dirty = (tab) => tab.dirty,
        dropResource,
        dragResource,
        splitGroup,
        closeGroup,
        moveToGroup,
    }: Props = $props();

    const actionRegistry = useActions();
    let active = $derived(activeTab(group));
    let contentDrop = $state(false);

    let welcome = $derived(choices.find(({ id }) => id === welcomeEditor));

    const close = async (mode: CloseMode, id: string) => {
        if (closeTabs) {
            await closeTabs(mode, id);
            return;
        }
        if (mode === 'self') {
            await actionRegistry.invoke({ id: actionIDs.closeTab, args: { tab: id } });
            return;
        }
        const focusedTab = document.activeElement?.closest<HTMLElement>('[data-tab]')?.dataset.tab;
        if (await manager.close(group.id, mode, id)) {
            if (
                focused &&
                (!focusedTab || !manager.focusedGroup.tabs.some((tab) => tab.id === focusedTab))
            ) {
                void focusActiveEditor(manager);
            }
        }
    };

    const startDrag = (event: DragEvent, id: string) => {
        if (!event.dataTransfer) return;
        writeEditorDrag(event, manager, id);
        const tab = group.tabs.find((tab) => tab.id === id);
        if (tab) dragResource?.(event, tab);
        ondragtab(id);
    };

    const insertionPoint = (event: DragEvent) => {
        const element = (event.target as Element | null)?.closest<HTMLElement>('[data-tab]');
        if (!element) return null;
        const bounds = element.getBoundingClientRect();
        const index = group.tabs.findIndex((tab) => tab.id === element.dataset.tab);
        return (
            (event.clientX < bounds.x + bounds.width / 2 ? group.tabs[index] : group.tabs[index + 1])
                ?.id ?? null
        );
    };

    const contentDragOver = (event: DragEvent) => {
        if (
            !dragging ||
            group.tabs.some((tab) => tab.id === dragging) ||
            !event.dataTransfer?.types.includes(editorDragType)
        )
            return;
        event.preventDefault();
        event.dataTransfer.dropEffect = 'move';
        contentDrop = true;
    };

    const contentDragLeave = (event: DragEvent) => {
        if (
            event.relatedTarget instanceof Node &&
            (event.currentTarget as HTMLElement).contains(event.relatedTarget)
        )
            return;
        contentDrop = false;
    };

    const contentDropTab = (event: DragEvent) => {
        contentDrop = false;
        const id = readEditorDrag(event, manager);
        if (!id || id !== dragging || group.tabs.some((tab) => tab.id === id)) return;
        event.preventDefault();
        manager.moveTab(id, group.id);
        ondragtab(undefined);
        void focusActiveEditor(manager);
    };

    const drop = (event: DragEvent) => {
        const id = readEditorDrag(event, manager);
        if (!id) {
            dropResource?.(event, group.tabs.length);
            return;
        }
        event.preventDefault();
        const before = insertionPoint(event);
        manager.moveTab(id, group.id, before ?? undefined);
        ondragtab(undefined);
        void focusActiveEditor(manager);
    };
</script>

<section
    id={'editor-group-' + manager.instanceId + '-' + group.id}
    data-editor-group={group.id}
    data-focused={focused}
    aria-label={$t('workbench.editor.group', index + 1)}
    class="flex h-full min-w-0 flex-col"
    onfocusin={() => manager.focusGroup(group.id)}
    onpointerdown={() => manager.focusGroup(group.id)}
>
    <EditorTabs
        items={group.tabs}
        keyOf={(tab) => tab.id}
        titleOf={(tab) => $t(tab.title)}
        activeKey={group.activeId ?? undefined}
        {focused}
        label={$t('workbench.editor.tabs')}
        toolbarLabel={$t('workbench.editor.groupActions')}
        closeLabel={(tab) => $t('workbench.tab.close', $t(tab.title))}
        stateLabel={(tab) =>
            [
                $t(tab.title),
                tab.pinned && $t('workbench.tab.pinned'),
                tab.dirty && $t('workbench.editor.dirty'),
                tab.preview && $t('workbench.editor.preview'),
            ]
                .filter(Boolean)
                .join(' · ')}
        select={(tab) => (selectTab ? selectTab(tab) : manager.focusTab(tab.id))}
        close={(tab) => close('self', tab.id)}
        {dirty}
        pinned={(tab) => tab.pinned}
        preview={(tab) => tab.preview}
        promote={(tab) => manager.promote(tab.id)}
        dragStart={(event, tab) => startDrag(event, tab.id)}
        dragEnd={() => {
            contentDrop = false;
            ondragtab(undefined);
        }}
        drop={(event) => drop(event)}
    >
        {#snippet renderLabel(tab)}
            {#if renderLabel}{@render renderLabel(tab)}{:else}
                {@const Icon = tab.icon}
                {#if Icon}<Icon class="size-toolbar-icon shrink-0" aria-hidden="true" />{/if}
                <span class="truncate">{$t(tab.title)}</span>
            {/if}
        {/snippet}
        {#snippet wrapTab(tab, content)}
            <EditorTab
                extras={tabMenu ? () => tabMenu(tab) : undefined}
                name={$t(tab.title)}
                pinned={tab.pinned}
                preview={tab.preview}
                canMoveLeft={manager.canStepTab(group, tab.id, -1)}
                canMoveRight={manager.canStepTab(group, tab.id, 1)}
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
                onothergroup={() =>
                    moveToGroup
                        ? moveToGroup(tab)
                        : void actionRegistry.invoke({ id: actionIDs.moveGroup, args: { tab: tab.id } })}
            >
                {@render content()}
            </EditorTab>
        {/snippet}
        {#snippet actions()}
            {@render toolbar?.()}

            {#if split}
                <ShellAction
                    class="mx-0.5"
                    label={$t('workbench.editor.closeGroup')}
                    data-editor-actions
                    onclick={() =>
                        closeGroup
                            ? closeGroup()
                            : void actionRegistry.invoke({
                                  id: actionIDs.closeGroup,
                                  args: { group: group.id },
                              })}
                >
                    <X aria-hidden="true" />
                </ShellAction>
            {/if}
            <ShellAction
                class="mx-0.5"
                label={$t('workbench.editor.split')}
                data-editor-actions
                onclick={() =>
                    splitGroup
                        ? splitGroup('horizontal')
                        : void actionRegistry.invoke({ id: actionIDs.split, args: { group: group.id } })}
            >
                <Columns2 aria-hidden="true" />
            </ShellAction>
            <ShellAction
                class="mx-0.5"
                label={$t('workbench.editor.splitDown')}
                data-editor-actions
                onclick={() =>
                    splitGroup
                        ? splitGroup('vertical')
                        : void actionRegistry.invoke({
                              id: actionIDs.splitDown,
                              args: { group: group.id },
                          })}
            >
                <Rows2 aria-hidden="true" />
            </ShellAction>
        {/snippet}
        {#snippet children()}
            {@render breadcrumbs?.()}
            <div
                class={cn(
                    '@container/editor bg-background min-h-0 flex-1 overflow-auto',
                    dragging && contentDrop && 'ring-ring ring-2 ring-inset'
                )}
                role="group"
                aria-label={$t('workbench.editor')}
                ondragover={contentDragOver}
                ondragleave={contentDragLeave}
                ondrop={contentDropTab}
            >
                {#if active}
                    {#each group.tabs.filter((tab) => tab.id === active?.id || keepAlive(tab)) as tab (tab.id)}
                        <div
                            class={['h-full min-h-0', tab.id !== active.id && 'hidden']}
                            inert={tab.id !== active.id}
                        >
                            <EditorRenderer {manager} {tab} onclose={() => close('self', tab.id)} />
                        </div>
                    {/each}
                {:else if empty}{@render empty()}
                {:else}
                    <div class="flex h-full flex-col items-center justify-center gap-3 p-3 text-center">
                        <EmptyState
                            class="text-muted-foreground text-sm"
                            message={$t('pane.empty.title')}
                        />
                        {#if welcome}
                            <Button
                                size="sm"
                                variant="outline"
                                onclick={() =>
                                    void actionRegistry.invoke({
                                        id: actionIDs.openEditor,
                                        args: { choice: welcome.id, group: group.id },
                                    })}
                            >
                                {$t('workbench.openWelcome')}
                            </Button>
                        {/if}
                    </div>
                {/if}
            </div>
        {/snippet}
    </EditorTabs>
</section>
