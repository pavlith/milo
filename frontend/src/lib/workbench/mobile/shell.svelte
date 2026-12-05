<script lang="ts">
    import { provideWorkbenchPresentation } from "@milo-platform/workbench/components/context";
    import { provideWorkbenchUILabels } from "$lib/components/ui-labels";
    import Activity from "@lucide/svelte/icons/activity";
    import Bell from "@lucide/svelte/icons/bell";
    import ListTodo from "@lucide/svelte/icons/list-todo";
    import Terminal from "@lucide/svelte/icons/terminal";
    import House from "@lucide/svelte/icons/house";
    import Info from "@lucide/svelte/icons/info";
    import SearchIcon from "@lucide/svelte/icons/search";
    import SettingsIcon from "@lucide/svelte/icons/settings";
    import { onDestroy, onMount, untrack } from "svelte";
    import { derived, get, readable, writable } from "svelte/store";
    import ContributionContent from "@milo-platform/workbench/components/contribution-content.svelte";
    import CloseDialog, { EditorCloseDialog } from "@milo-platform/workbench/components/editor-area/close-dialog.svelte";
    import EditorRenderer from "@milo-platform/workbench/components/editor-area/editor-renderer.svelte";
    import type { HeaderAction } from "@milo-platform/workbench/contributions";
    import { language, t } from "$lib/i18n";
    import { actionIDs, workbenchOwner } from "@milo-platform/workbench/actions/ids";
    import { titleOf, type ActionContext } from "@milo-platform/workbench/actions/registry";
    import { Toaster } from "@milo-platform/ui/sonner";
    import { nativeCommandIcon } from "$lib/modules/command-icons";
    import { connectCommandBackend } from "$lib/modules/command-backend";
    import { withSignal } from "$lib/modules/backend-catalog";
    import { registerBuiltinSearch } from "$lib/modules/search/builtins";
    import { createSystemState, provideSystemState } from "$lib/modules/system-state";
    import SettingsLanguage from "$lib/modules/settings/language.svelte";
    import { whileMobileVisible } from "$lib/platform/mobile/lifecycle";
    import { providePlatform } from "$lib/platform/context";
    import type { AndroidPlatform, SystemBarInsets } from "$lib/platform/types";
    import { createEditorNavigation } from "@milo-platform/workbench/shared/navigation";
    import { createWorkbenchRuntime } from "@milo-platform/workbench/shared/runtime";
    import ActionSheet from "@milo-platform/workbench/mobile/components/action-sheet.svelte";
    import AppBar from "@milo-platform/workbench/mobile/components/app-bar.svelte";
    import BottomNavigation from "@milo-platform/workbench/mobile/components/bottom-navigation.svelte";
    import ListItem from "@milo-platform/workbench/mobile/components/list-item.svelte";
    import Screen from "@milo-platform/workbench/mobile/components/screen.svelte";
    import State from "@milo-platform/workbench/mobile/components/state.svelte";
    import { aboutAction, aboutId, homeId, mobileOwner, searchId, settingsId, setMobileContext } from "./context";
    import { diagnosticsId, diagnosticsOwner, probeAction, registerMobileDiagnostics } from "./diagnostics";
    import { connectMobilePlugins, type BundledUI } from "./plugins";
    import "@milo-platform/workbench/mobile/mobile.css";
    import { mobileViewportMetrics, dismissNativeOverlay } from "@milo-platform/workbench/mobile/viewport";
    import { createMobileNavigation } from "@milo-platform/workbench/mobile/navigation";
    import { createMobilePreferences } from "./preferences";
    import { createMobileSearch, mobileSearchTranslation } from "@milo-platform/workbench/mobile/search";
    import Home from "./screens/home.svelte";
    import { mobileSetting, registerMobileSystem } from "./system";

    const props: { platform: AndroidPlatform; bundledUI: Readonly<Record<string, BundledUI>> } = $props();
    const platform = untrack(() => props.platform);
    providePlatform(platform);
    provideWorkbenchPresentation({ translate: t, preferences: platform.preferences });
    provideWorkbenchUILabels();
    const dialog = new EditorCloseDialog();
    let overflow = $state(false);
    let modal = $derived(overflow || !!dialog.prompt || !!dialog.failure);
    let actionError = $state("");
    let heading = $state<HTMLHeadingElement>();
    let portal = $state<HTMLDivElement>();
    let overflowButton = $state<HTMLButtonElement | null>(null);
    let viewportHeight = $state<number>();
    let viewportTop = $state(0);
    let compactViewport = $state(false);
    let obscuredBottom = $state(0);
    let systemBars = $state<SystemBarInsets | null>(null);

    const editorIsVisible = writable(false);
    function context(layer: ActionContext["layer"]): ActionContext {
        return { layer, flags: get(editorIsVisible) ? [layer, "editor", "group"] : [layer] };
    }

    const runtime = createWorkbenchRuntime({
        context: () => context(modal ? "modal" : "workbench"),
        report: (failure, id, title) => {
            if (!runtime.lifetime.signal.aborted) {
                const translate = get(t);
                actionError = translate("mobile.action." + failure, titleOf(title ?? id, translate));
            }
        },
        editorFeedback: dialog,
    });

    const { actions, contributions, lifetime, manager, registry } = runtime;
    lifetime.add(platform.dispose);
    lifetime.add(() => dialog.dismiss());
    onDestroy(() => void lifetime.dispose());

    const { mobileDestinations, headerActions, settingsPages } = contributions;
    const destinations = derived([mobileDestinations, settingsPages], ([screens, pages]) => [
        ...screens,
        ...pages.map((page) => ({ ...page, placement: "screen" as const, settingsPage: true as const })),
    ]);
    function openSettingsPage(id: string, section?: string) {
        if (!get(settingsPages).some((page) => page.id === id)) return;
        if (get(navigation).current.id !== id) navigation.openScreen(settingsId);
        navigation.openScreen(id, section);
    }
    const navigation = createMobileNavigation(
        manager,
        destinations,
        homeId,
        lifetime,
        platform.navigation.nativeBack,
        dismissOverlay
    );
    const presentation = platform.lifecycle ?? undefined;
    const visible = presentation?.visible ?? readable(true);
    const system = createSystemState(platform.system, runtime, presentation);
    provideSystemState(system);
    const { settings } = system;
    const { theme } = platform;
    $effect(() => {
        const mode = $theme;
        const setStatusBar = platform.native?.setStatusBarTheme;
        if (setStatusBar) {
            return whileMobileVisible(presentation, () => {
                const request = new AbortController();
                void setStatusBar(mode, request.signal).catch(() => {});
                return () => request.abort();
            });
        }
    });
    const preferences = createMobilePreferences(
        platform,
        settings,
        async (mode, signal) => {
            const api = await platform.system.settings.connect();
            return withSignal(signal, () => api.ImportMobileTheme(mode));
        },
        lifetime.signal
    );
    const settingsCategory = writable<string | undefined>();
    function mobileSettings() {
        const state = get(settings);
        return state.status === "ready" ? (state.value.entries?.filter(mobileSetting) ?? []) : [];
    }
    registerMobileSystem(
        contributions,
        navigation.openScreen,
        settingsId,
        mobileSettings,
        settingsCategory.set,
        {
            settings: SettingsIcon,
            notifications: Bell,
            tasks: ListTodo,
            output: Terminal,
        },
        openSettingsPage
    );
    const diagnostics = registerMobileDiagnostics(runtime, platform.diagnostics);
    const search = createMobileSearch(runtime);
    const choices = writable(registry.listChoices());
    lifetime.add(registry.subscribe(() => choices.set(registry.listChoices())));
    let workspace = $state.raw(manager.state);
    lifetime.add(manager.subscribe((state) => (workspace = state)));
    lifetime.add(
        navigation.subscribe(({ current }) => {
            editorIsVisible.set(current.kind === "resource");
            actionError = "";
        })
    );

    function dismissOverlay() {
        if (dialog.prompt || dialog.failure) dialog.dismiss();
        else if (overflow) overflow = false;
        else return dismissNativeOverlay(document);
        return true;
    }

    const openResource = (choice: string) => {
        actionError = "";
        return actions.invoke({ id: actionIDs.openEditor, args: { choice } }, workbenchOwner, {
            signal: lifetime.signal,
        });
    };

    const plugins = connectMobilePlugins(runtime, untrack(() => props.bundledUI), navigation.openScreen, navigation.showActiveResource, visible);
    if (presentation) lifetime.add(presentation.onResume(() => void plugins.refresh(true)));

    setMobileContext({
        locale: language,
        visible,
        runtime,
        navigation,
        preferences,
        settingsCategory,
        diagnostics,
        plugins,
        search,
        choices,
        openResource,
        openSettingsPage,
    });

    contributions.activate(mobileOwner, (add) => {
        add(
            "mobileDestination",
            { id: homeId, title: "mobile.home", placement: "primary", order: 0 },
            { component: Home, icon: House }
        );
        add(
            "mobileDestination",
            { id: searchId, title: "workbench.search", placement: "primary", order: 10 },
            { load: () => import("./screens/search.svelte"), icon: SearchIcon }
        );
        add(
            "mobileDestination",
            { id: settingsId, title: "tab.settings", placement: "primary", order: 20 },
            { load: () => import("./screens/settings.svelte"), icon: SettingsIcon }
        );
        add(
            "mobileDestination",
            { id: aboutId, title: "mobile.about", placement: "screen" },
            { load: () => import("./screens/about.svelte"), icon: Info }
        );
        add(
            "action",
            { id: aboutAction, title: "mobile.about", delegates: [workbenchOwner] },
            { icon: Info, run: () => navigation.openScreen(aboutId) }
        );
        add(
            "headerAction",
            {
                id: aboutId + ".header",
                title: "mobile.about",
                action: { id: aboutAction },
                mobileDestination: homeId,
            },
            { icon: Info }
        );
    });
    contributions.register(
        diagnosticsOwner,
        "editor",
        {
            id: diagnosticsId,
            title: "mobile.diagnostics.title",
            kind: "singleton",
            preview: false,
        },
        { icon: Activity, load: () => import("./screens/diagnostics.svelte") }
    );

    const editors = createEditorNavigation(manager, undefined, navigation.showActiveResource);
    contributions.activate(workbenchOwner, editors.register);
    registerBuiltinSearch(
        contributions,
        () => actions.list(),
        () => registry.listChoices(),
        () => manager.state,
        () => {
            const state = get(settings);
            return state.status === "ready"
                ? { status: "ready", value: { ...state.value, entries: mobileSettings() } }
                : state;
        },
        () => mobileSearchTranslation(get(t))
    );

    const route = $derived($navigation.current);
    const screen = $derived(route.kind === "screen" ? $destinations.find(({ id }) => id === route.id) : undefined);
    const resource = $derived(
        route.kind === "resource"
            ? workspace.groups.flatMap(({ tabs }) => tabs).find(({ id }) => id === route.id)
            : undefined
    );
    const primary = $derived($mobileDestinations.filter(({ placement }) => placement === "primary"));
    const fullScreen = $derived(screen?.placement !== "primary");
    const contextual = $derived(
        $headerActions.filter(
            ({ mobileDestination }) => mobileDestination && mobileDestination === (resource?.editorTypeId ?? screen?.id)
        )
    );
    const hasOverflow = $derived(contextual.length > 0);

    function invokeHeader(item: HeaderAction) {
        overflow = false;
        actionError = "";
        void actions.invoke(item.action, item.owner, { signal: lifetime.signal });
    }

    let previousRoute = untrack(() => route);
    $effect(() => {
        if (route !== previousRoute) {
            previousRoute = route;
            heading?.focus({ preventScroll: true });
        }
        if (!hasOverflow) overflow = false;
    });

    onMount(() => {
        lifetime.add(
            whileMobileVisible(presentation, () =>
                connectCommandBackend(
                    contributions,
                    platform.system,
                    () => {
                        actionError = get(t)("workbench.command.catalogError");
                    },
                    nativeCommandIcon
                )
            )
        );
        function pageHide(event: PageTransitionEvent) {
            if (!event.persisted) void lifetime.dispose();
        }
        window.addEventListener("pagehide", pageHide);
        lifetime.add(() => window.removeEventListener("pagehide", pageHide));
        // WebView adjustResize covers the layout viewport. Some hosts resize only the visual viewport.
        const viewport = window.visualViewport;
        function resize() {
            const metrics = mobileViewportMetrics(window.innerHeight, viewport);
            viewportHeight = metrics.height;
            viewportTop = metrics.top;
            obscuredBottom = metrics.obscuredBottom;
            compactViewport = metrics.compact;
        }
        resize();
        window.addEventListener("resize", resize);
        viewport?.addEventListener("resize", resize);
        viewport?.addEventListener("scroll", resize);
        lifetime.add(() => {
            window.removeEventListener("resize", resize);
            viewport?.removeEventListener("resize", resize);
            viewport?.removeEventListener("scroll", resize);
        });
        const readSystemBars = platform.native?.systemBarInsets;
        if (readSystemBars) {
            let pending: AbortController | undefined;
            const refreshSystemBars = () => {
                pending?.abort();
                const request = new AbortController();
                pending = request;
                void readSystemBars(request.signal)
                    .then((insets) => {
                        if (!request.signal.aborted) systemBars = insets;
                    })
                    .catch(() => {});
            };
            lifetime.add(
                whileMobileVisible(presentation, () => {
                    refreshSystemBars();
                    window.addEventListener("resize", refreshSystemBars);
                    return () => {
                        pending?.abort();
                        window.removeEventListener("resize", refreshSystemBars);
                    };
                })
            );
        }
        void diagnostics.invoke(probeAction);
    });
</script>
<SettingsLanguage />

<div
    class="mobile-shell"
    data-density="touch"
    data-compact-viewport={compactViewport || undefined}
    data-obscured-viewport={obscuredBottom > 80 || undefined}
    style:--mobile-visible-height={viewportHeight === undefined ? undefined : viewportHeight + "px"}
    style:--mobile-visible-top={viewportTop + "px"}
    style:--mobile-obscured-bottom={obscuredBottom + "px"}
    style:--mobile-system-top={systemBars ? systemBars.top + "px" : undefined}
    style:--mobile-system-right={systemBars ? systemBars.right + "px" : undefined}
    style:--mobile-system-bottom={systemBars ? systemBars.bottom + "px" : undefined}
    style:--mobile-system-left={systemBars ? systemBars.left + "px" : undefined}
>
    <Toaster
        theme={$theme}
        position="top-center"
        offset={{ top: "calc(var(--mobile-top) + 60px)" }}
        mobileOffset={{
            top: "calc(var(--mobile-top) + 60px)",
            left: "calc(var(--mobile-padding) + var(--mobile-left))",
            right: "calc(var(--mobile-padding) + var(--mobile-right))",
        }}
    />
    <AppBar
        title={$t(screen?.id === homeId ? "mobile.app" : (resource?.title ?? screen?.title ?? "mobile.app"))}
        home={screen?.id === homeId}
        onback={$navigation.canGoBack ? () => void navigation.back() : undefined}
        onoverflow={hasOverflow ? () => (overflow = true) : undefined}
        expanded={overflow}
        bind:heading
        bind:overflowButton
    />

    {#key route}
        <Screen {fullScreen}>
            {#if actionError}<State state="error" message={actionError} />{/if}
            {#if resource}
                <EditorRenderer tab={resource} {manager} onclose={() => void navigation.back()} />
            {:else if screen}
                <svelte:boundary>
                    {#if "settingsPage" in screen}
                        <ContributionContent entry={screen} props={{ section: route.section }} />
                    {:else}
                        <ContributionContent entry={screen} props={{}} />
                    {/if}
                    {#snippet failed()}<State
                            state="error"
                            message={$t("workbench.contribution.unavailable")}
                        />{/snippet}
                </svelte:boundary>
            {/if}
        </Screen>
    {/key}

    {#if !fullScreen}
        <BottomNavigation destinations={primary} current={route.id} onselect={navigation.selectPrimary} />
    {/if}

    <div bind:this={portal}></div>
    {#if portal}
        <ActionSheet
            open={overflow}
            onOpenChange={(open) => (overflow = open)}
            {portal}
            restoreFocus={() => (overflowButton?.isConnected ? overflowButton : heading)?.focus({ preventScroll: true })}
        >
            <ul class="mobile-panel" role="list">
                {#each contextual as item (item.id)}
                    <ListItem
                        title={$t(item.title)}
                        icon={item.icon}
                        disabled={actions.status(item.action, item.owner, context("workbench")) !== "enabled"}
                        onclick={() => invokeHeader(item)}
                    />
                {/each}
            </ul>
        </ActionSheet>
        <CloseDialog {dialog} {portal} />
    {/if}
</div>
