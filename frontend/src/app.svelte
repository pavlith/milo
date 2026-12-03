<script lang="ts">
    import AppMenu from "$lib/components/app-menu.svelte";
    import ContributionContent from "$lib/components/contribution-content.svelte";
    import { ContributionRegistry, type Activity, type ComponentView } from "$lib/contributions";
    import Command from "$lib/components/command.svelte";
    import CloseDialog, { EditorCloseDialog } from "$lib/components/editor-area/close-dialog.svelte";
    import WorkbenchLayout from "$lib/components/workbench-layout.svelte";
    import WorkbenchHeader, { paneIcons } from "$lib/components/workbench-header.svelte";
    import { connectDesktop } from "$lib/desktop";
    import { registerWelcome } from "$lib/editors/builtins";
    import { EditorManager } from "$lib/editors/manager";
    import { activeTab } from "$lib/editors/model";
    import { t } from "$lib/i18n";
    import { focusFlags, provideActions } from "$lib/modules/action/context";
    import { actionIDs, paneAction, welcomeEditor, workbenchOwner } from "$lib/modules/action/ids";
    import {
        ActionRegistry,
        titleOf,
        type Action,
        type ActionLayer,
        type ContextFlag,
    } from "$lib/modules/action/registry";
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
    import { loadWorkbench, saveWorkbench, type ResizableRegion } from "$lib/state";
    import { registerEditorActions } from "$lib/workbench-editor-actions";
    import { registerWorkbenchMenu } from "$lib/workbench-menu";
    import { Columns2, LayoutGrid, MoveHorizontal, Redo2, Search, Undo2, X } from "@lucide/svelte";
    import { Application } from "@wailsio/runtime";
    import { onMount } from "svelte";
    import { toast } from "svelte-sonner";

    let layout: ReturnType<typeof WorkbenchLayout> | undefined = $state();
    let paletteOpen = $state(false);
    let query = $state("");
    let paletteOrigin = $state.raw<HTMLElement>();
    let customTitlebar = $state(false);
    let panelView = $state<string>();
    const appName = "Milo";
    const actions = new ActionRegistry(
        () => {
            const focused = document.activeElement;
            const layer: ActionLayer =
                modal ||
                (!paletteOpen && !!focused?.closest('[role="dialog"][aria-modal="true"], [role="alertdialog"]'))
                    ? "modal"
                    : paletteOpen
                      ? query.startsWith(">")
                          ? "command"
                          : "search"
                      : "workbench";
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
    registerWelcome(contributions);
    const welcome = registry.listChoices()[0];
    let choices = $state.raw(registry.listChoices());
    const dialog = new EditorCloseDialog();
    const manager = new EditorManager(registry, loadWorkbench(registry, { editorTypeId: welcomeEditor }), dialog);
    contributions.bindEditorManager(manager);
    let editor = $state.raw(manager.state);
    let groupIndex = $derived(editor.groups.findIndex(({ id }) => id === editor.focusedGroupId));
    let active = $derived(activeTab(editor.groups[groupIndex]));
    let modal = $derived($settingsOpen || !!(dialog.prompt || dialog.failure));

    const isRegionOpen = (region: ResizableRegion) => layout?.isOpen(region) ?? false;
    const openCenter = (mode: "command" | "search") => {
        if (!paletteOpen) {
            const focused = document.activeElement;
            paletteOrigin = focused instanceof HTMLElement ? focused : undefined;
        }
        query = mode === "command" ? ">" : "";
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
            { id: actionIDs.quit, title: "workbench.menu.quit" },
            {
                icon: X,
                available,
                run: () => Application.Quit(),
            }
        );
        for (const [order, region] of (["primary", "panel", "secondary"] as const).entries()) {
            const id = paneAction(region);
            const title = "workbench." + region;
            const icon = paneIcons[region];
            add(
                "action",
                { id, title },
                {
                    available,
                    icon,
                    formatTitle: (t) =>
                        t(isRegionOpen(region) ? "workbench.command.hide" : "workbench.command.show", t(title)),
                    enabled: () => !!layout,
                    run: () => layout?.toggle(region),
                }
            );
            add(
                "headerAction",
                { id: id + ".header", title, action: { id }, controls: region, order },
                {
                    icon,
                    pressed: () => isRegionOpen(region),
                }
            );
        }
        const activity = workbenchOwner + ".views";
        add("activity", { id: activity, title: "workbench.views" }, { icon: LayoutGrid });
        add(
            "view",
            {
                id: welcomeEditor + ".navigation",
                title: welcome.title,
                activity,
                action: { id: actionIDs.openWelcome },
            },
            { icon: welcome.icon, isActive: () => active?.editorTypeId === welcomeEditor }
        );
    });
    const disposeSystem = registerSystemContributions(contributions, (id) => {
        if (!$panels.some((entry) => entry.id === id)) return;
        panelView = id;
        layout?.setOpen("panel", true);
    });
    const disposeSearch = registerBuiltinSearch(
        contributions,
        () => $actions,
        () => choices,
        () => editor,
        () => $settings,
        () => $t
    );
    const disposeMenu = registerWorkbenchMenu(contributions, isRegionOpen);

    let selectedActivityId = $state<string>();
    let activity = $derived(
        $activities.find(({ id }) => id === selectedActivityId) ??
            $activities.find(({ placement }) => placement !== "footer")
    );
    let overlays = $derived($views.filter((view): view is ComponentView => view.region === "overlay"));
    const selectActivity = (selected: Activity) => {
        if (selected.action) {
            void actions.invoke(selected.action, selected.owner);
            return;
        }
        selectedActivityId = selected.id;
        if ($views.some(({ activity }) => activity === selected.id)) layout?.setOpen("primary", true);
    };

    $effect(() => saveWorkbench(editor, registry));

    onMount(() => {
        const disconnectDesktop = connectDesktop(manager, (titlebar) => (customTitlebar = titlebar));
        const disconnect = connectCommandBackend(contributions);
        const disconnectExtensions = connectExtensions(contributions, manager);
        const unbind = bindShortcuts(actions);
        const endNavigation = () => manager.endNavigation();
        const releaseNavigation = (event: KeyboardEvent) => {
            if (event.key === "Control" || event.key === "Meta") endNavigation();
        };
        window.addEventListener("keyup", releaseNavigation);
        window.addEventListener("blur", endNavigation);
        window.addEventListener("pointerdown", endNavigation);
        const unsubscribeChoices = registry.subscribe(() => (choices = registry.listChoices()));
        const unsubscribe = manager.subscribe((workspace) => (editor = workspace));
        return () => {
            disconnectDesktop();
            disconnectExtensions();
            disconnect();
            unbind();
            window.removeEventListener("keyup", releaseNavigation);
            window.removeEventListener("blur", endNavigation);
            window.removeEventListener("pointerdown", endNavigation);
            unsubscribe();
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
    <WorkbenchHeader {appName} {customTitlebar} items={$headerActions}>
        {#snippet applicationMenu()}<AppMenu {menu} />{/snippet}
    </WorkbenchHeader>

    <WorkbenchLayout
        bind:this={layout}
        activities={$activities}
        {activity}
        views={$views}
        {selectActivity}
        {manager}
        {editor}
        {choices}
    >
        {#snippet panel(open)}<SystemPanel panels={$panels} bind:view={panelView} {open} />{/snippet}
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
