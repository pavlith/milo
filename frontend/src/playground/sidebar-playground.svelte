<script lang="ts">
    import { tick } from "svelte";
    import { ActionRegistry } from "@milo-platform/workbench/actions/registry";
    import { provideActions } from "@milo-platform/workbench/actions/context";
    import { paneAction, workbenchOwner } from "@milo-platform/workbench/actions/ids";
    import { provideWorkbenchPresentation } from "@milo-platform/workbench/components/context";
    import { ContributionRegistry } from "@milo-platform/workbench/contributions";
    import { SearchRegistry } from "@milo-platform/workbench/search/registry";
    import SidebarPart from "@milo-platform/workbench/components/sidebar-part.svelte";
    import {
        defaultViewState, loadViewState, moveSidebarView, saveViewState, sidebarLayout,
        sidebarViewMenuSelector, type ViewState,
    } from "@milo-platform/workbench/components/sidebar-views";
    import SidebarSample from "./sidebar-sample.svelte";
    import { t } from "../lib/i18n";

    let secondaryOpen = $state(true);
    let active = $state(false);

    const actions = provideActions(new ActionRegistry(() => ({ layer: "workbench", flags: ["workbench"] }), () => {}));
    const registry = new ContributionRegistry(actions, new SearchRegistry());
    const { views, activities } = registry;
    registry.activate("playground", (add) => {
        add("activity", { id: "playground.primary", title: "Primary Sidebar" }, {});
        add("action", { id: "playground.open", title: "Overview" }, { run: () => { active = !active; } });
        add("view", { id: "playground.overview", title: "Overview", kind: "navigation", activity: "playground.primary", action: { id: "playground.open" } }, { isActive: () => active });
        add("view", { id: "playground.folders", title: "Folders", kind: "custom", region: "primary", activity: "playground.primary" }, { component: SidebarSample });
        add("view", { id: "playground.pinned", title: "Pinned items with a long title", kind: "custom", region: "primary", activity: "playground.primary", movable: true }, { load: () => import("./sidebar-sample.svelte") });
        add("view", { id: "playground.inspector", title: "Related objects", kind: "custom", region: "secondary" }, { component: SidebarSample });
    });
    registry.register(workbenchOwner, "action", { id: paneAction("secondary"), title: "Toggle Secondary Sidebar" }, { run: () => { secondaryOpen = !secondaryOpen; } });

    const preferences = {
        getItem: (key: string) => sessionStorage.getItem("playground." + key),
        setItem: (key: string, value: string) => sessionStorage.setItem("playground." + key, value),
        removeItem: (key: string) => sessionStorage.removeItem("playground." + key),
    };
    provideWorkbenchPresentation({ translate: t, preferences });
    let viewState = $state.raw(loadViewState(preferences));
    const sidebars = $derived(sidebarLayout($views, $activities, viewState, actions.context()));
    const primaryViews = $derived(sidebars.primary.get("playground.primary") ?? []);
    let fixture: HTMLElement;

    function updateState(next: ViewState) {
        viewState = next;
        saveViewState(preferences, next);
    }

    async function relocate(id: string) {
        const target = sidebars.moves.get(id);
        if (!target) return;
        updateState(moveSidebarView(viewState, id, target));
        if (target === "secondary") secondaryOpen = true;
        await tick();
        fixture.querySelector<HTMLElement>(sidebarViewMenuSelector(id))?.focus();
    }
</script>

<div bind:this={fixture} class="grid min-h-0 grid-cols-2 gap-2">
    <SidebarPart container={{ id: "playground.primary", title: "Primary Sidebar", location: "primary", views: primaryViews }}
        open={true} state={viewState} moves={sidebars.moves} {updateState} {relocate} />
    {#if secondaryOpen}
        <SidebarPart container={{ id: "playground.secondary", title: "Secondary Sidebar", location: "secondary", views: sidebars.secondary }}
            open={true} state={viewState} moves={sidebars.moves} {updateState} {relocate} />
    {:else}
        <button class="ui-focus self-start" onclick={() => secondaryOpen = true}>Open Secondary Sidebar</button>
    {/if}
    <button class="ui-focus justify-self-start" onclick={() => updateState(defaultViewState())}>Reset sidebar layout</button>
</div>
