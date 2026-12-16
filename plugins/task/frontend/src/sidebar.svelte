<script lang="ts">
    import { onMount, untrack } from "svelte";
    import { NavigationItem, PrimarySidebar, SidebarMenu, SidebarSection, SidebarFeedback } from "@milo-platform/ui/sidebar/navigation";
    import { readSidebarState, sidebarStateJSON } from "@milo-platform/view/layout";
    import { latestRequest } from "@milo-platform/view/pagination";
    import ListTodo from "@lucide/svelte/icons/list-todo";
    import Circle from "@lucide/svelte/icons/circle";
    import CircleDot from "@lucide/svelte/icons/circle-dot";
    import CircleCheck from "@lucide/svelte/icons/circle-check";
    import { builtinStatuses, statusResource, statusLabel, type StatusDefinition, type TaskClient } from "../../shared/client";
    import { translator, type Locale } from "../../shared/i18n";

    let { client, locale, active, initialState, saveState, onDataChanged }: {
        client: TaskClient; locale: Locale; active?: string; initialState?: string; saveState: (value: string) => void; onDataChanged?: (refresh: () => void) => () => void;
    } = $props();
    const saved = untrack(() => readSidebarState(initialState, { selected: "all", expanded: ["statuses"] }));
    const valid = (value?: string): value is string => !!value && (value === "all" || !!statusResource(value));
    let selected = $state(valid(saved.selected) ? saved.selected : "all");
    let expanded = $state(saved.expanded.includes("statuses"));
    let scroll = $state(saved.scrollTop);
    let scroller = $state<HTMLElement | null>(null);
    let failed = $state<string>();
    const request = latestRequest();
    const statusIcons = { backlog: Circle, unstarted: Circle, started: CircleDot, completed: CircleCheck, cancelled: Circle };
    let definitions = $state.raw<StatusDefinition[]>(builtinStatuses);
    let t = $derived(translator(locale));

    $effect(() => {
        if (!valid(active)) return;
        const value = active;
        untrack(() => {
            request.invalidate();
            selected = value;
            failed = undefined;
            if (value !== "all") expanded = true;
        });
    });
    $effect(() => {
        saveState(sidebarStateJSON({ selected, expanded: expanded ? ["statuses"] : [], scrollTop: scroll }));
    });

    async function browse(value: string) {
        const current = request.begin();
        failed = undefined;
        try {
            await client.browse(value);
            if (current()) selected = value;
        } catch { if (current()) failed = value; }
    }

    onMount(() => {
        if (scroller) scroller.scrollTop = scroll;
        const scope = new AbortController();
        let generation = 0;
        async function refresh() {
            const current = ++generation;
            try {
                const next = await client.statusCatalog(scope.signal);
                if (!scope.signal.aborted && current === generation) {
                    definitions = next;
                    if (selected !== "all" && !next.some(item => item.id === selected)) selected = "all";
                }
            } catch { /* retain the last successful catalog */ }
        }
        void refresh();
        const release = onDataChanged?.(() => { void refresh(); });
        return () => { scope.abort(); release?.(); request.invalidate(); };
    });
</script>

<PrimarySidebar standalone aria-label={t("title")} bind:ref={scroller}
    onscroll={(event) => { scroll = event.currentTarget.scrollTop; }}>
    <SidebarMenu>
        <li><NavigationItem label={t("all")} selected={selected === "all"} onclick={() => browse("all")}>
            {#snippet icon()}<ListTodo aria-hidden="true" />{/snippet}
        </NavigationItem></li>
    </SidebarMenu>
    <SidebarSection label={t("status")} {expanded} toggle={() => { expanded = !expanded; }}>
        <SidebarMenu>
            {#each definitions as status (status.id)}
                {@const Icon = statusIcons[status.category]}
                <li><NavigationItem label={statusLabel(status.id, definitions, t)} selected={selected === status.id} onclick={() => browse(status.id)}>
                    {#snippet icon()}<Icon aria-hidden="true" />{/snippet}
                </NavigationItem></li>
            {/each}
        </SidebarMenu>
    </SidebarSection>
    {#if failed}<SidebarFeedback state="error" message={t("actionFailed")} retry={() => failed && browse(failed)} retryLabel={t("retry")} />{/if}
</PrimarySidebar>
