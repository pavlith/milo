<script lang="ts">
    import {
        WorkbenchShell, WorkbenchHeader, paneIcons, ContributionLayout as WorkbenchLayout,
        CommandCenter as Command, BottomPanel as SystemPanel, provideWorkbenchPresentation,
    } from "@pavlith/ide/shell";
    import { profileAppearance } from '$lib/appearance.svelte';
    import { settingsIndex } from "$lib/modules/settings/entries";
    import { appearanceFields, provideAppearance, AppearanceLifecycle } from '@pavlith/ide/appearance';
    import { provideUIStyleScope } from "@milo-platform/ui/style-scope";
    import { provideWorkbenchUILabels } from "$lib/components/ui-labels";
    import AppMenu from "@pavlith/ide/desktop/components/app-menu.svelte";
    import {
        loadContributionSelection,
        panelStorageKey,
        saveContributionSelection,
        type ContributionSelection,
    } from "@pavlith/ide/desktop/components/layout-visibility";
    import ContributionContent from "@pavlith/ide/presentation/contribution-content.svelte";
    import type { ComponentView } from "@pavlith/ide/runtime/contributions";
    import ContributedDialog from "@pavlith/ide/desktop/components/contributed-dialog.svelte";
    import CloseDialog, { EditorCloseDialog } from "@pavlith/ide/desktop/components/editor-area/close-dialog.svelte";
    import mark from "./assets/milo-mark.svg";
    import { focusWorkbenchRegion } from "@pavlith/ide/desktop/components/workbench-focus";
    import { focusActiveEditor } from "@pavlith/ide/desktop/components/editor-area/focus";
    import { registerWelcome } from "$lib/editors/builtins";
    import { activeTab } from "@pavlith/ide/runtime/editors/model";
    import { t, language } from "$lib/i18n";
    import { actionLayer, focusFlags, provideActions } from "@pavlith/ide/runtime/actions/context";
    import { actionIDs, welcomeEditor, workbenchOwner } from "@pavlith/ide/runtime/actions/ids";
    import { titleOf, type Action, type ContextFlag } from "@pavlith/ide/runtime/actions/registry";
    import { bindShortcuts } from "@pavlith/ide/runtime/actions/shortcuts";
    import { nativeCommandIcon } from "$lib/modules/command-icons";
    import { connectCommandBackend } from "$lib/modules/command-backend";
    import { registerSystemContributions } from "$lib/modules/contributions";
    import { agentActivityID, agentSettingsPageID, provideAgentRegistry, registerAgent } from "$lib/modules/agent/contributions";
    import { restoreProviderPreferences } from "$lib/modules/agent/providers";
    import { audioSettingsPageID, registerAudio } from "$lib/modules/audio/contributions";
    import { registerData } from "$lib/modules/data/contributions";
    import { dataActivityID, dataEditorID } from "$lib/modules/data/navigation";
    import { graphActivityID, graphSettingsPageID, registerGraph } from "$lib/modules/graph/contributions";
    import { graphEditorTarget } from "$lib/modules/graph/navigation";
    import { connectPlugins } from "$lib/modules/plugins/controller";
    import SystemFooter from "$lib/modules/footer.svelte";
    import { registerBuiltinSearch } from "$lib/modules/search/builtins";
    import { settingsOpen } from "$lib/modules/settings/dialog";
    import { createSystemState, provideSystemState } from "$lib/modules/system-state";
    import SettingsLanguage from "$lib/modules/settings/language.svelte";
    import { providePlatform } from "$lib/platform/context";
    import type { DesktopPlatform } from "$lib/platform/types";
    import { loadWorkbench, workspacePersistence, type ResizableRegion } from "@pavlith/ide/runtime/state";
    import { registerEditorActions } from "$lib/workbench-editor-actions";
    import { registerLayoutActions } from "@pavlith/ide/runtime/actions/layout";
    import { registerWorkbenchMenu } from "$lib/workbench-menu";
    import { createWorkbenchRuntime } from "@pavlith/ide/runtime";
    import { Columns2, Focus, Maximize2, MoveHorizontal, Redo2, RotateCcw, Search, Undo2, X } from "@lucide/svelte";
    import { onDestroy, onMount, untrack } from "svelte";
    import { writable } from "svelte/store";
    import { toast } from "svelte-sonner";

    const props: { platform: DesktopPlatform } = $props();
    const platform = untrack(() => props.platform);
    providePlatform(platform);
    provideWorkbenchPresentation({ translate: t, preferences: platform.preferences, root: () => shell });
    provideWorkbenchUILabels();
    const { preferences, window: windowControls, lifecycle } = platform;
    let shell = $state<HTMLElement>(undefined!);
    let layout: ReturnType<typeof WorkbenchLayout> | undefined = $state();
    let paletteOpen = $state(false);
    let query = $state("");
    let paletteOrigin = $state.raw<HTMLElement>();
    let focusedElement = $state.raw<Element | null>(null);
    let customTitlebar = $state(false);
    let panelPreference = $state.raw(loadContributionSelection(panelStorageKey, preferences));
    const appName = "Milo";
    const dialog = new EditorCloseDialog();
    const runtime = createWorkbenchRuntime({
        context: () => {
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
        report: (failure, id, title) => {
            if (failure === "failed") console.error("Action failed", id);
            const label = title ? titleOf(title, $t) : id;
            toast.error($t("workbench.action." + failure, label));
        },
        registerEditors: registerWelcome,
        loadWorkspace: (registry) => loadWorkbench(registry, { editorTypeId: welcomeEditor }, preferences),
        editorFeedback: dialog,
    });
    const { actions, contributions, registry, manager, lifetime } = runtime;
    const appearanceProfile = profileAppearance(preferences);
    const appearance = appearanceProfile.appearance;
    provideAppearance(appearance);
    $effect(() => platform.theme.setMode(appearance.themes.getColorThemeMode()));
    lifetime.add(() => appearance.dispose());
    $effect(() => {
        appearance.prefs.locale = $language;
    });
    $effect(() => { try { appearanceProfile.save(); } catch (error) { console.error('Could not save appearance', error); toast.error($t('settings.saveError')); } });
    lifetime.add(platform.dispose);
    onDestroy(() => { void lifetime.dispose(); });
    provideActions(actions);
    provideUIStyleScope({ className: 'workbench-scope-' + manager.instanceId, style: () => appearance.variables, density: () => appearance.prefs.density });
    provideAgentRegistry(contributions);
    const system = createSystemState(platform.system, runtime);
    provideSystemState(system);
    const { settings } = system;
    const { activities, views, menus: menu, headerActions, panels, statusItems, activeDialog } = contributions;
    function setPanelPreference(entry?: ContributionSelection) {
        panelPreference = entry && { id: entry.id, owner: entry.owner };
        saveContributionSelection(panelStorageKey, panelPreference, preferences);
    }
    function selectPanel(id: string) {
        const entry = $panels.find((panel) => panel.id === id);
        if (!entry) return false;
        setPanelPreference(entry);
        return true;
    }
    let choices = $state.raw(registry.listChoices());
    let editor = $state.raw(manager.state);
    let groupIndex = $derived(editor.groups.findIndex(({ id }) => id === editor.focusedGroupId));
    let active = $derived(activeTab(editor.groups[groupIndex]));
    let modal = $derived($settingsOpen || !!$activeDialog || !!(dialog.prompt || dialog.failure));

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
    contributions.activate(workbenchOwner, (add) => {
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
                run: () => lifecycle.requestQuit(),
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
                { available, run: () => focusWorkbenchRegion(direction, shell) }
            );
        }
        registerLayoutActions(add, () => layout, {
            ...paneIcons,
            focusMode: Focus,
            reset: RotateCcw,
            maximizePanel: Maximize2,
        });
    });
    const settingsPages = contributions.settingsPages;
    const desktopSettings = $derived(settingsIndex(
        $settings.status === "ready" ? $settings.value.entries ?? [] : [],
        $settingsPages, appearanceFields(appearance), $t
    ));
    const systemContributions = registerSystemContributions(contributions, (id) => {
        if (selectPanel(id)) layout?.setOpen("panel", true);
    }, preferences, () => desktopSettings);
    lifetime.add(systemContributions.dispose);
    lifetime.add(restoreProviderPreferences(preferences));
    const disposeAgent = registerAgent(contributions, () => {
        layout?.revealActivity(agentActivityID);
    }, () => systemContributions.navigation.openCategory(agentSettingsPageID));
    lifetime.add(() => { void disposeAgent(); });
    const disposeAudio = registerAudio(contributions, () => systemContributions.navigation.openCategory(audioSettingsPageID));
    lifetime.add(() => { void disposeAudio(); });
    const disposeData = registerData(contributions, () => layout?.revealActivity(dataActivityID), async id => {
        if (!manager.open({ editorTypeId: dataEditorID, resource: id }, { preview: false })) throw Error("Data unavailable");
        await focusActiveEditor(manager);
    });
    lifetime.add(() => { void disposeData(); });
    const disposeGraph = registerGraph(contributions, () => layout?.revealActivity(graphActivityID), async (resource) => {
        if (!manager.open(graphEditorTarget(resource), { preview: false })) throw Error("Graph unavailable");
        await focusActiveEditor(manager);
    }, () => systemContributions.navigation.openCategory(graphSettingsPageID), preferences);
    lifetime.add(() => { void disposeGraph(); });
    registerBuiltinSearch(
        contributions,
        () => $actions,
        () => choices,
        () => editor,
        () => $settings,
        () => $t,
        () => desktopSettings
    );
    registerWorkbenchMenu(contributions, isRegionOpen, isFocusMode);

    let overlays = $derived($views.filter((view): view is ComponentView => view.region === "overlay"));

    const persistence = workspacePersistence(registry, preferences);
    lifetime.add(() => persistence.dispose());

    onMount(() => {
        const syncFocus = () => {
            if (!lifetime.signal.aborted) focusedElement = document.activeElement;
        };
        const settleFocus = () => queueMicrotask(syncFocus);
        document.addEventListener("focusin", syncFocus);
        lifetime.add(() => document.removeEventListener("focusin", syncFocus));
        document.addEventListener("focusout", settleFocus);
        lifetime.add(() => document.removeEventListener("focusout", settleFocus));
        const disconnectDesktop = lifecycle.connect(
            (titlebar) => (customTitlebar = titlebar),
            async (approve) => {
                if (!(await contributions.requestDialogClose())) return false;
                return manager.requestShutdown(() => {
                    persistence.flush(manager.state);
                    return approve();
                });
            }
        );
        lifetime.add(disconnectDesktop);
        const disconnect = connectCommandBackend(contributions, platform.system, () => {
            console.error("Could not load the native command catalog");
            toast.error($t("workbench.command.catalogError"));
        }, nativeCommandIcon);
        lifetime.add(disconnect);
        const disconnectPlugins = connectPlugins(contributions, manager, systemContributions.navigation, platform.preferences, (owner) => {
            layout?.forgetActivity(owner);
            if (panelPreference?.owner === owner) setPanelPreference();
        }, (id) => layout?.revealActivity(id));
        lifetime.add(disconnectPlugins);
        const unbind = bindShortcuts(actions, window, undefined, undefined, event =>
            event.target instanceof Element && (shell?.contains(event.target) || !!event.target.closest('.workbench-scope-' + manager.instanceId)));
        lifetime.add(unbind);
        const endNavigation = () => manager.endNavigation();
        const releaseNavigation = (event: KeyboardEvent) => {
            if (event.key === "Control" || event.key === "Meta") endNavigation();
        };
        window.addEventListener("keyup", releaseNavigation);
        lifetime.add(() => window.removeEventListener("keyup", releaseNavigation));
        window.addEventListener("blur", endNavigation);
        lifetime.add(() => window.removeEventListener("blur", endNavigation));
        window.addEventListener("pointerdown", endNavigation);
        lifetime.add(() => window.removeEventListener("pointerdown", endNavigation));
        const unsubscribeChoices = registry.subscribe(() => (choices = registry.listChoices()));
        lifetime.add(unsubscribeChoices);
        const unsubscribe = manager.subscribe((workspace) => {
            editor = workspace;
            persistence.schedule(workspace);
        });
        lifetime.add(unsubscribe);
        const flushWorkspace = () => persistence.flush(manager.state);
        window.addEventListener("pagehide", flushWorkspace);
        lifetime.add(() => window.removeEventListener("pagehide", flushWorkspace));
    });
</script>

<svelte:head>
    <title>{active ? `${$t(active.title)} | ${appName}` : appName}</title>
</svelte:head>
<AppearanceLifecycle {appearance} report={error => console.error(error)} />
<SettingsLanguage />

<WorkbenchShell zen={layout?.isZenMode()} style={appearance.variables} data-density={appearance.prefs.density} onfocusin={() => appearance.activate()} bind:element={shell} inert={paletteOpen || !!$activeDialog}>
    {#snippet header()}
    <WorkbenchHeader {appName} {customTitlebar} {windowControls} items={$headerActions} {isRegionOpen}>
        {#snippet brand()}<img src={mark} alt={appName} class="size-5 bg-foreground rounded-sm invert dark:invert-0" />{/snippet}
        {#snippet applicationMenu()}<AppMenu {menu} />{/snippet}
    </WorkbenchHeader>
    {/snippet}
    {#snippet children()}
    <WorkbenchLayout bind:this={layout} activities={$activities} views={$views} {manager} {editor} {choices}>
        {#snippet panel(open, maximized)}
            <SystemPanel panels={$panels} selected={panelPreference} select={selectPanel} {open} {maximized} />
        {/snippet}
    </WorkbenchLayout>
    {/snippet}
    {#snippet status()}
    <SystemFooter
        title={active ? $t(active.title) : $t("pane.empty.title")}
        group={editor.groups.length > 1 ? groupIndex + 1 : undefined}
        dirty={active?.dirty}
        items={$statusItems}
    />
    {/snippet}
</WorkbenchShell>

<Command bind:open={paletteOpen} bind:query {runtime} origin={paletteOrigin} />

{#each overlays as entry (entry.id)}
    <ContributionContent {entry} props={{}} />
{/each}

<CloseDialog {dialog} />

{#if $activeDialog}
    {#key $activeDialog}<ContributedDialog dialog={$activeDialog} />{/key}
{/if}
