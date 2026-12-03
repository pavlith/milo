<script lang="ts">
    import AppMenu from "$lib/components/app-menu.svelte";
    import {
        loadContributionSelection,
        panelStorageKey,
        saveContributionSelection,
        selectedPanel,
        type ContributionSelection,
    } from "$lib/components/layout-visibility";
    import ContributionContent from "$lib/components/contribution-content.svelte";
    import { ContributionRegistry, type ComponentView } from "$lib/contributions";
    import Command from "$lib/components/command.svelte";
    import CloseDialog, { EditorCloseDialog } from "$lib/components/editor-area/close-dialog.svelte";
    import WorkbenchLayout from "$lib/components/workbench-layout.svelte";
    import { focusWorkbenchRegion } from "$lib/components/workbench-focus";
    import { focusActiveEditor } from "$lib/components/editor-area/focus";
    import WorkbenchHeader, { paneIcons } from "$lib/components/workbench-header.svelte";
    import { connectDesktop } from "$lib/desktop";
    import { registerWelcome } from "$lib/editors/builtins";
    import { EditorManager } from "$lib/editors/manager";
    import { activeTab } from "$lib/editors/model";
    import { t } from "$lib/i18n";
    import { actionLayer, focusFlags, provideActions } from "$lib/modules/action/context";
    import { actionIDs, welcomeEditor, workbenchOwner } from "$lib/modules/action/ids";
    import { ActionRegistry, titleOf, type Action, type ContextFlag } from "$lib/modules/action/registry";
    import { bindShortcuts } from "$lib/modules/action/shortcuts";
    import { connectCommandBackend } from "$lib/modules/command-backend";
    import { registerSystemContributions } from "$lib/modules/contributions";
    import { connectExtensions } from "$lib/modules/extensions/controller";
    import SystemFooter from "$lib/modules/footer.svelte";
    import SystemPanel from "$lib/modules/panel.svelte";
    import { registerBuiltinSearch } from "$lib/modules/search/builtins";
    import { SearchRegistry } from "$lib/modules/search/registry";
    import { settings, settingsOpen } from "$lib/modules/settings/state";
    import SettingsTheme from "$lib/modules/settings/theme.svelte";
    import { loadWorkbench, workspacePersistence, type ResizableRegion } from "$lib/state";
    import { registerEditorActions } from "$lib/workbench-editor-actions";
    import { registerLayoutActions } from "$lib/workbench-layout-actions";
    import { registerWorkbenchMenu } from "$lib/workbench-menu";
    import { Columns2, Focus, Maximize2, MoveHorizontal, Redo2, RotateCcw, Search, Undo2, X } from "@lucide/svelte";
    import { Application } from "@wailsio/runtime";
    import { onMount } from "svelte";
    import { writable } from "svelte/store";
    import { toast } from "svelte-sonner";

    let layout: ReturnType<typeof WorkbenchLayout> | undefined = $state();
    let paletteOpen = $state(false);
    const extensionsOpen = writable(false);
    let query = $state("");
    let paletteOrigin = $state.raw<HTMLElement>();
    let focusedElement = $state.raw<Element | null>(null);
    let customTitlebar = $state(false);
    let panelPreference = $state.raw(loadContributionSelection(panelStorageKey));
    const appName = "Milo";
    const actions = new ActionRegistry(
        () => {
            focusedElement;
            const focused = document.activeElement;
            const layer = actionLayer(modal, paletteOpen, query);
            const flags: ContextFlag[] = [layer, ...focusFlags(focused)];
            if (layer === "command" || layer === "search") flags.push("workbench");
            if (groupIndex >= 0) flags.push("group");
            if (active) flags.push("editor");
            if (editor.groups.length > 1) flags.push("multiple-groups");
            return { layer, flags };
        },
        (failure, id, title) => {
            if (failure === "failed") console.error("Action failed", id);
            const label = title ? titleOf(title, $t) : id;
            toast.error($t("workbench.action." + failure, label));
        }
    );
    provideActions(actions);
    const searches = new SearchRegistry();
    const contributions = new ContributionRegistry(actions, searches);
    const { editors: registry, activities, views, menus: menu, headerActions, panels, statusItems } = contributions;
    let panelView = $derived(selectedPanel($panels, panelPreference));
    function setPanelPreference(entry?: ContributionSelection) {
        panelPreference = entry && { id: entry.id, owner: entry.owner };
        saveContributionSelection(panelStorageKey, panelPreference);
    }
    function selectPanel(id: string) {
        const entry = $panels.find((panel) => panel.id === id);
        if (!entry) return false;
        setPanelPreference(entry);
        return true;
    }
    registerWelcome(contributions);
    let choices = $state.raw(registry.listChoices());
    const dialog = new EditorCloseDialog();
    const manager = new EditorManager(registry, loadWorkbench(registry, { editorTypeId: welcomeEditor }), dialog);
    contributions.bindEditorManager(manager);
    let editor = $state.raw(manager.state);
    let groupIndex = $derived(editor.groups.findIndex(({ id }) => id === editor.focusedGroupId));
    let active = $derived(activeTab(editor.groups[groupIndex]));
    let modal = $derived($settingsOpen || $extensionsOpen || !!(dialog.prompt || dialog.failure));

    const isRegionOpen = (region: ResizableRegion) => layout?.isOpen(region) ?? false;
    const isFocusMode = () => layout?.isFocusMode() ?? false;
    const openCenter = (mode: "command" | "search" | "shortcuts") => {
        if (!paletteOpen) {
            const focused = document.activeElement;
            paletteOrigin = focused instanceof HTMLElement ? focused : undefined;
        }
        query = mode === "command" ? ">" : mode === "shortcuts" ? "?" : "";
        paletteOpen = true;
    };

    const available: Action["available"] = ({ layer }) => layer !== "modal";
    const disposeWorkbench = contributions.activate(workbenchOwner, (add) => {
        registerEditorActions(add, manager, () => editor, {
            [actionIDs.split]: Columns2,
            [actionIDs.focusOther]: MoveHorizontal,
            [actionIDs.moveGroup]: MoveHorizontal,
            [actionIDs.nextTab]: Redo2,
            [actionIDs.previousTab]: Undo2,
            [actionIDs.closeTab]: X,
            [actionIDs.reopenTab]: Undo2,
            [actionIDs.closeGroup]: X,
        });
        add(
            "action",
            {
                id: actionIDs.commands,
                title: "workbench.command",
                binding: { key: "p", shift: true, editable: true },
                listed: false,
            },
            { available, icon: Search, run: () => openCenter("command") }
        );
        add(
            "action",
            {
                id: actionIDs.search,
                title: "workbench.search",
                binding: { key: "p", editable: true },
                listed: false,
            },
            { available, icon: Search, run: () => openCenter("search") }
        );
        add(
            "action",
            { id: actionIDs.shortcuts, title: "workbench.shortcuts" },
            { available, run: () => openCenter("shortcuts") }
        );
        add(
            "action",
            { id: actionIDs.quit, title: "workbench.menu.quit" },
            {
                icon: X,
                available,
                run: () => Application.Quit(),
            }
        );
        for (const [index, id] of [actionIDs.focusFirstGroup, actionIDs.focusSecondGroup].entries()) {
            add(
                "action",
                { id, title: index === 0 ? "workbench.editor.focusFirst" : "workbench.editor.focusSecond",
                    category: "workbench.editor", binding: { key: String(index + 1), code: "Digit" + (index + 1), editable: true } },
                {
                    available,
                    enabled: () => !!editor.groups[index],
                    run: async () => {
                        const group = editor.groups[index];
                        if (!group) return;
                        if (layout?.isPanelMaximized()) layout.togglePanelMaximized();
                        manager.focusGroup(group.id);
                        await focusActiveEditor(manager);
                    },
                }
            );
        }
        for (const [id, title, direction] of [
            [actionIDs.focusNextRegion, "workbench.layout.focusNext", 1],
            [actionIDs.focusPreviousRegion, "workbench.layout.focusPrevious", -1],
        ] as const) {
            add(
                "action",
                { id, title, binding: { key: "F6", noPrimary: true, shift: direction === -1, editable: true } },
                { available, run: () => focusWorkbenchRegion(direction) }
            );
        }
        registerLayoutActions(add, () => layout, {
            ...paneIcons,
            focusMode: Focus,
            reset: RotateCcw,
            maximizePanel: Maximize2,
        });
    });
    const disposeSystem = registerSystemContributions(contributions, (id) => {
        if (selectPanel(id)) layout?.setOpen("panel", true);
    });
    const disposeSearch = registerBuiltinSearch(
        contributions,
        () => $actions,
        () => choices,
        () => editor,
        () => $settings,
        () => $t
    );
    const disposeMenu = registerWorkbenchMenu(contributions, isRegionOpen, isFocusMode);

    let overlays = $derived($views.filter((view): view is ComponentView => view.region === "overlay"));

    const persistence = workspacePersistence(registry);

    onMount(() => {
        const syncFocus = () => (focusedElement = document.activeElement);
        const settleFocus = () => queueMicrotask(syncFocus);
        document.addEventListener("focusin", syncFocus);
        document.addEventListener("focusout", settleFocus);
        const disconnectDesktop = connectDesktop(manager, (titlebar) => (customTitlebar = titlebar), () => persistence.flush(manager.state));
        const disconnect = connectCommandBackend(contributions);
        const disconnectExtensions = connectExtensions(contributions, manager, extensionsOpen, (owner) => {
            layout?.forgetActivity(owner);
            if (panelPreference?.owner === owner) setPanelPreference();
        });
        const unbind = bindShortcuts(actions);
        const endNavigation = () => manager.endNavigation();
        const releaseNavigation = (event: KeyboardEvent) => {
            if (event.key === "Control" || event.key === "Meta") endNavigation();
        };
        window.addEventListener("keyup", releaseNavigation);
        window.addEventListener("blur", endNavigation);
        window.addEventListener("pointerdown", endNavigation);
        const unsubscribeChoices = registry.subscribe(() => (choices = registry.listChoices()));
        const unsubscribe = manager.subscribe((workspace) => {
            editor = workspace;
            persistence.schedule(workspace);
        });
        const flushWorkspace = () => persistence.flush(manager.state);
        window.addEventListener("pagehide", flushWorkspace);
        return () => {
            document.removeEventListener("focusin", syncFocus);
            document.removeEventListener("focusout", settleFocus);
            disconnectDesktop();
            disconnectExtensions();
            disconnect();
            unbind();
            window.removeEventListener("keyup", releaseNavigation);
            window.removeEventListener("blur", endNavigation);
            window.removeEventListener("pointerdown", endNavigation);
            unsubscribe();
            window.removeEventListener("pagehide", flushWorkspace);
            persistence.dispose();
            unsubscribeChoices();
            disposeMenu();
            disposeSearch();
            disposeSystem();
            void disposeWorkbench();
        };
    });
</script>

<svelte:head>
    <title>{active ? `${$t(active.title)} | ${appName}` : appName}</title>
</svelte:head>
<SettingsTheme />

<div class="contents" inert={paletteOpen}>
    <WorkbenchHeader {appName} {customTitlebar} items={$headerActions} {isRegionOpen} {isFocusMode}>
        {#snippet applicationMenu()}<AppMenu {menu} />{/snippet}
    </WorkbenchHeader>

    <WorkbenchLayout bind:this={layout} activities={$activities} views={$views} {manager} {editor} {choices}>
        {#snippet panel(open, maximized)}
            <SystemPanel panels={$panels} selected={panelView} select={selectPanel} {open} {maximized} />
        {/snippet}
    </WorkbenchLayout>

    <SystemFooter
        title={active ? $t(active.title) : $t("pane.empty.title")}
        group={editor.groups.length > 1 ? groupIndex + 1 : undefined}
        dirty={active?.dirty}
        items={$statusItems}
    />
</div>

<Command bind:open={paletteOpen} bind:query {searches} origin={paletteOrigin} />

{#each overlays as entry (entry.id)}
    <ContributionContent {entry} props={{}} />
{/each}

<CloseDialog {dialog} />
