<script lang="ts">
    import { ActionRegistry } from "@milo-platform/workbench/actions/registry";
    import { provideActions } from "@milo-platform/workbench/actions/context";
    import { paneAction, workbenchOwner } from "@milo-platform/workbench/actions/ids";
    import { provideWorkbenchPresentation } from "@milo-platform/workbench/components/context";
    import { ContributionRegistry } from "@milo-platform/workbench/contributions";
    import { SearchRegistry } from "@milo-platform/workbench/search/registry";
    import SidebarPart from "@milo-platform/workbench/components/sidebar-part.svelte";
    import SidebarSample from "./sidebar-sample.svelte";
    import { t } from "../lib/i18n";

    let secondaryOpen = $state(true);
    let active = $state(false);
    let viewState = $state.raw({ collapsed: new Set<string>() });

    const actions = provideActions(new ActionRegistry(() => ({ layer: "workbench", flags: ["workbench"] }), () => {}));
    const registry = new ContributionRegistry(actions, new SearchRegistry());
    const { views } = registry;
    registry.activate("playground", (add) => {
        add("action", { id: "playground.open", title: "Overview" }, { run: () => { active = !active; } });
        add("view", { id: "playground.overview", title: "Overview", kind: "navigation", activity: "playground.primary", action: { id: "playground.open" } }, { isActive: () => active });
        add("view", { id: "playground.folders", title: "Folders", kind: "custom", region: "primary", activity: "playground.primary" }, { component: SidebarSample });
        add("view", { id: "playground.pinned", title: "Pinned items with a long title", kind: "custom", region: "primary", activity: "playground.primary" }, { load: () => import("./sidebar-sample.svelte") });
        add("view", { id: "playground.inspector", title: "Related objects", kind: "custom", region: "secondary" }, { component: SidebarSample });
    });
    registry.register(workbenchOwner, "action", { id: paneAction("secondary"), title: "Toggle Secondary Sidebar" }, { run: () => { secondaryOpen = !secondaryOpen; } });

    const values = new Map<string, string>();
    provideWorkbenchPresentation({
        translate: t,
        preferences: {
            getItem: (key) => values.get(key) ?? null,
            setItem: (key, value) => { values.set(key, value); },
            removeItem: (key) => { values.delete(key); },
        },
    });
    function toggle(id: string) {
        const collapsed = new Set(viewState.collapsed);
        if (!collapsed.delete(id)) collapsed.add(id);
        viewState = { collapsed };
    }
</script>

<div class="grid min-h-0 grid-cols-2 gap-2">
    <SidebarPart container={{ id: "playground.primary", title: "Primary Sidebar", location: "primary", views: $views.filter((view) => view.activity === "playground.primary") }} open={true} state={viewState} {toggle} />
    {#if secondaryOpen}
        <SidebarPart container={{ id: "playground.secondary", title: "Secondary Sidebar", location: "secondary", views: $views.filter((view) => view.region === "secondary") }} open={true} state={viewState} {toggle} />
    {:else}
        <button class="ui-focus self-start" onclick={() => secondaryOpen = true}>Open Secondary Sidebar</button>
    {/if}
</div>
