<script lang="ts">
    import { Select } from "@milo-platform/ui/select";
    import Folder from "@lucide/svelte/icons/folder";
    import FileText from "@lucide/svelte/icons/file-text";
    import ContributedDialog from "@milo-platform/workbench/components/contributed-dialog.svelte";
    import { createViewRefresh } from "@milo-platform/workbench/shared/view-refresh";
    import SidebarForm from "./sidebar-form.svelte";
    import { onMount, tick } from "svelte";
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
    import InspectorSample from "./inspector-sample.svelte";
    import { t } from "../lib/i18n";

    let secondaryOpen = $state(true);
    let active = $state(false);
    let sampleWidth = $state("240");

    const actions = provideActions(new ActionRegistry(() => ({ layer: "workbench", flags: ["workbench"] }), () => {}));
    const registry = new ContributionRegistry(actions, new SearchRegistry());
    const { views, activities, activeDialog } = registry;
    const { refresh, attach } = createViewRefresh();
    onMount(() => attach(() => new Promise<void>((resolve) => setTimeout(resolve, 650))));
    const newFolder = { id: "playground.newFolder" };
    const newFile = { id: "playground.newFile" };
    registry.activate("playground", (add) => {
        add("activity", { id: "playground.single", title: "Files", actions: [
            { id: "playground.createFolder", action: newFolder, placement: "create", order: 10 },
            { id: "playground.createFile", action: newFile, placement: "create", order: 20 },
        ] }, {});
        add("view", { id: "playground.files", title: "Files", kind: "custom", region: "primary", activity: "playground.single" },
            { component: SidebarSample, refresh });
        add("dialog", { id: "playground.folderForm", title: "New folder", compact: true }, { component: SidebarForm });
        add("dialog", { id: "playground.fileForm", title: "New file", compact: true }, { component: SidebarForm });
        add("action", { ...newFolder, title: "New folder" }, { icon: Folder, run: () => { registry.openDialog("playground", "playground.folderForm"); } });
        add("action", { ...newFile, title: "New file" }, { icon: FileText, run: () => { registry.openDialog("playground", "playground.fileForm"); } });
        add("activity", { id: "playground.primary", title: "Primary Sidebar" }, {});
        add("action", { id: "playground.open", title: "Overview" }, { run: () => { active = !active; } });
        add("view", { id: "playground.overview", title: "Overview", kind: "navigation", activity: "playground.primary", action: { id: "playground.open" } }, { isActive: () => active });
        add("view", { id: "playground.folders", title: "Folders", kind: "custom", region: "primary", activity: "playground.primary" }, { component: SidebarSample });
        add("view", { id: "playground.pinned", title: "Pinned items with a long title", kind: "custom", region: "primary", activity: "playground.primary", movable: true }, { load: () => import("./sidebar-sample.svelte") });
        add("view", { id: "playground.inspector", title: "Details", kind: "custom", region: "secondary" }, { component: InspectorSample, refresh });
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
    const sample = $derived($activities.find(({ id }) => id === "playground.single"));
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

{#if sample}
    <label class="flex items-center gap-2" for="playground-sidebar-width">Sidebar width
        <Select id="playground-sidebar-width" value={sampleWidth} onchange={(event) => sampleWidth = event.currentTarget.value}>
            <option value="160">160 px</option>
            <option value="200">200 px</option>
            <option value="240">240 px</option>
            <option value="320">320 px</option>
        </Select>
    </label>
    <div class="flex flex-wrap items-start gap-2">
        <div class="max-w-full" style:inline-size={sampleWidth + "px"}>
            <SidebarPart container={{ ...sample, location: "primary", views: sidebars.primary.get(sample.id) ?? [] }}
                open={true} state={viewState} moves={sidebars.moves} {updateState} {relocate} />
        </div>
        <div class="max-w-full" style:inline-size={sampleWidth + "px"}>
            <InspectorSample />
        </div>
    </div>
{/if}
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


{#if $activeDialog}
    {#key $activeDialog}<ContributedDialog dialog={$activeDialog} />{/key}
{/if}
