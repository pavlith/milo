<script lang="ts">
    import { onMount, tick, untrack } from "svelte";
    import { NavigationItem, PrimarySidebar, SidebarMenu, SidebarSection, SidebarFeedback, type SidebarControl } from "@milo-platform/ui/sidebar/navigation";
    import { createSidebarScroll, readSidebarState, sidebarStateJSON } from "@milo-platform/view/layout";
    import { latestRequest } from "@milo-platform/view/pagination";
    import { ConfirmDialog } from "@milo-platform/ui/confirm-dialog";
    import ArrowUpRight from "@lucide/svelte/icons/arrow-up-right";
    import SettingsIcon from "@lucide/svelte/icons/settings";
    import TrashIcon from "@lucide/svelte/icons/trash-2";
    import Bookmark from "@lucide/svelte/icons/bookmark";
    import ListTodo from "@lucide/svelte/icons/list-todo";
    import CalendarDays from "@lucide/svelte/icons/calendar-days";
    import CalendarRange from "@lucide/svelte/icons/calendar-range";
    import Clock from "@lucide/svelte/icons/clock";
    import CircleCheck from "@lucide/svelte/icons/circle-check";
    import Folder from "@lucide/svelte/icons/folder";
    import { isSystemResource, systemResources, statusResource, savedViewResource, savedViewID, projectResource, projectResourceID, type Project, type SavedView, type TaskClient } from "../../shared/client";
    import { translator, type Locale } from "../../shared/i18n";

    let { client, locale, active, initialState, saveState, onDataChanged, onRefresh, manageProjects, onChanged, onViewRemoved }: {
        client: TaskClient; locale: Locale; active?: string; initialState?: string; saveState: (value: string) => void;
        onDataChanged?: (refresh: () => void) => () => void;
        onRefresh?: (refresh: () => void) => () => void;
        manageProjects: () => Promise<boolean>;
        onChanged: () => void;
        onViewRemoved: (id: string) => Promise<boolean>;
    } = $props();

    const saved = untrack(() => readSidebarState(initialState, { selected: "all", expanded: ["projects", "views"] }));
    // Legacy status tabs remain valid browser resources, but are no longer
    // permanent navigation items.
    const valid = (value?: string): value is string => !!value &&
        (isSystemResource(value) || !!statusResource(value) || !!savedViewID(value) || !!projectResourceID(value));
    let selected = $state(valid(saved.selected) ? saved.selected : "all");
    let projectsExpanded = $state(saved.expanded.includes("projects") || saved.expanded.includes("statuses"));
    let viewsExpanded = $state(saved.expanded.includes("views"));
    let projects = $state.raw<Project[]>([]);
    let views = $state.raw<SavedView[]>([]);
    let scroll = $state(saved.scrollTop);
    const sidebarScroll = createSidebarScroll(saved.scrollTop);
    let scroller = $state<HTMLElement | null>(null);
    let failed = $state<string>();
    let loadState = $state<"loading" | "ready" | "failed">("loading");
    const navigation = latestRequest();
    const icons = { all: ListTodo, today: CalendarDays, upcoming: CalendarRange, overdue: Clock, completed: CircleCheck };
    let t = $derived(translator(locale));
    let scope: AbortController | undefined;
    let actionFailed = $state(false);
    let deleting = $state.raw<SavedView>();
    let removing = $state(false);
    let confirm: ConfirmDialog;
    const viewListID = $props.id();

    async function reveal() {
        await tick();
        scroller?.querySelector('[aria-current="page"]')?.scrollIntoView({ block: "nearest", inline: "nearest" });
    }
    $effect(() => {
        if (!valid(active)) return;
        const value = active;
        untrack(() => {
            navigation.invalidate();
            selected = value;
            failed = undefined;
            if (savedViewID(value)) viewsExpanded = true;
            if (projectResourceID(value)) projectsExpanded = true;
            void reveal();
        });
    });
    $effect(() => {
        saveState(sidebarStateJSON({ selected, expanded: [...(projectsExpanded ? ["projects"] : []), ...(viewsExpanded ? ["views"] : [])], scrollTop: scroll }));
    });

    async function browse(value: string) {
        const current = navigation.begin();
        failed = undefined;
        try {
            await client.browse(value);
            if (current()) selected = value;
        } catch { if (current()) failed = value; }
    }

    function projectActions(project: Project): SidebarControl[] {
        return [
            { id: "open", label: t("open") + " · " + project.name, icon: ArrowUpRight, run: () => browse(projectResource(project.id)) },
            { id: "manage", label: t("manageProjects"), icon: SettingsIcon, run: () => {
                actionFailed = false;
                void manageProjects().then(ok => { if (!ok) actionFailed = true; }).catch(() => { actionFailed = true; });
            } },
        ];
    }

    function viewActions(view: SavedView): SidebarControl[] {
        return [
            { id: "open", label: t("open") + " · " + view.name, icon: ArrowUpRight, disabled: removing, run: () => browse(savedViewResource(view.id)) },
            { id: "delete", label: t("deleteView") + " · " + view.name, icon: TrashIcon, shortcut: "Delete", destructive: true,
                disabled: removing, run: origin => { actionFailed = false; deleting = view; confirm.show(origin); } },
        ];
    }

    async function removeView() {
        if (!deleting || removing) return;
        const view = deleting;
        removing = true;
        try {
            await client.deleteView(view);
            onChanged();
            try { actionFailed = !await onViewRemoved(view.id); } catch { actionFailed = true; }
            await refresh();
        } finally { removing = false; }
    }

    function viewTrigger() {
        return scroller?.querySelector<HTMLButtonElement>('[aria-controls="' + viewListID + '"]') ?? undefined;
    }

    async function refresh() {
        scope?.abort();
        const request = new AbortController();
        scope = request;
        try {
            const [nextProjects, nextViews] = await Promise.all([client.projectCatalog(request.signal), client.savedViews(request.signal)]);
            if (request.signal.aborted) return;
            projects = nextProjects;
            views = nextViews;
            loadState = "ready";
            if ((projectResourceID(selected) && !projects.some(item => projectResource(item.id) === selected)) ||
                (savedViewID(selected) && !views.some(item => savedViewResource(item.id) === selected))) selected = "all";
        } catch { if (!request.signal.aborted) loadState = "failed"; }
    }

    onMount(() => {
        void refresh().then(async () => {
            await tick();
            sidebarScroll.restore(scroller);
        });
        const release = onDataChanged?.(refresh);
        const releaseRefresh = onRefresh?.(refresh);
        return () => { scope?.abort(); release?.(); releaseRefresh?.(); navigation.invalidate(); };
    });
</script>

<PrimarySidebar standalone aria-label={t("title")} aria-busy={loadState === "loading"} bind:ref={scroller}
    onscroll={(event) => { scroll = sidebarScroll.capture(event.currentTarget) ?? scroll; }}>
    <SidebarMenu>
        {#each systemResources as resource (resource)}
            {@const Icon = icons[resource]}
            <li><NavigationItem label={t(resource === "all" ? "allTasks" : resource)} selected={selected === resource} onclick={() => browse(resource)}>
                {#snippet icon()}<Icon aria-hidden="true" />{/snippet}
            </NavigationItem></li>
        {/each}
    </SidebarMenu>
    {#if loadState === "loading"}
        <SidebarFeedback state="loading" message={t("loading")} />
    {:else if loadState === "failed"}
        <SidebarFeedback state="error" message={t("sidebarFailed")} retry={refresh} retryLabel={t("retry")} />
    {/if}
    <SidebarSection label={t("projects")} expanded={projectsExpanded} toggle={() => { projectsExpanded = !projectsExpanded; }}>
        {#snippet children()}
            {#if loadState === "ready" && !projects.length}<SidebarFeedback state="empty" message={t("emptyProjects")} />{/if}
            <SidebarMenu>
                {#each projects as project (project.id)}
                    {@const resource = projectResource(project.id)}
                    <li><NavigationItem label={project.name} selected={selected === resource} actionItems={projectActions(project)} actionPolicy="overflow" overflowVisibility="hover-focus" contextMenu onclick={() => browse(resource)}>
                        {#snippet icon()}<Folder aria-hidden="true" />{/snippet}
                    </NavigationItem></li>
                {/each}
            </SidebarMenu>
        {/snippet}
    </SidebarSection>
    <SidebarSection label={t("savedViews")} expanded={viewsExpanded} controls={viewListID} toggle={() => { viewsExpanded = !viewsExpanded; }}>
        {#snippet children()}
            {#if loadState === "ready" && !views.length}<SidebarFeedback state="empty" message={t("emptyViews")} />{/if}
            <SidebarMenu>
                {#each views as view (view.id)}
                    {@const resource = savedViewResource(view.id)}
                    <li><NavigationItem label={view.name} selected={selected === resource} actionItems={viewActions(view)} actionPolicy="overflow" overflowVisibility="hover-focus" contextMenu onclick={() => browse(resource)}>
                        {#snippet icon()}<Bookmark aria-hidden="true" />{/snippet}
                    </NavigationItem></li>
                {/each}
            </SidebarMenu>
        {/snippet}
    </SidebarSection>
    {#if failed}<SidebarFeedback state="error" message={t("actionFailed")} retry={() => failed && browse(failed)} retryLabel={t("retry")} />{/if}
    {#if actionFailed}<SidebarFeedback state="error" message={t("actionFailed")} />{/if}
</PrimarySidebar>
<ConfirmDialog bind:this={confirm} title={t("deleteView")} description={deleting && deleting.name + " · " + t("viewDeleteConfirm")}
    confirmLabel={t("deleteView")} cancelLabel={t("cancel")} errorMessage={t("viewFailed")}
    confirm={removeView} destructive fallback={viewTrigger} />
