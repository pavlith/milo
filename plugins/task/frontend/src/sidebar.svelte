<script lang="ts">
    import { onMount, untrack } from "svelte";
    import { NavigationItem, PrimarySidebar, SidebarMenu, SidebarSection, SidebarFeedback } from "@milo-platform/ui/sidebar/navigation";
    import { readSidebarState, sidebarStateJSON } from "@milo-platform/view/layout";
    import { latestRequest } from "@milo-platform/view/pagination";
    import ListTodo from "@lucide/svelte/icons/list-todo";
    import Circle from "@lucide/svelte/icons/circle";
    import CircleDot from "@lucide/svelte/icons/circle-dot";
    import CircleCheck from "@lucide/svelte/icons/circle-check";
    import { statuses, type TaskClient, type Status } from "../../shared/client";
    import { translator, type Locale } from "../../shared/i18n";

    let { client, locale, active, initialState, saveState }: {
        client: TaskClient; locale: Locale; active?: string; initialState?: string; saveState: (value: string) => void;
    } = $props();
    const saved = untrack(() => readSidebarState(initialState, { selected: "all", expanded: ["statuses"] }));
    const valid = (value?: string): value is "all" | Status => value === "all" || statuses.some(status => status === value);
    let selected = $state(valid(saved.selected) ? saved.selected : "all");
    let expanded = $state(saved.expanded.includes("statuses"));
    let scroll = $state(saved.scrollTop);
    let scroller = $state<HTMLElement | null>(null);
    let failed = $state<"all" | Status>();
    const request = latestRequest();
    const statusIcons = { todo: Circle, doing: CircleDot, done: CircleCheck };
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

    async function browse(value: "all" | Status) {
        const current = request.begin();
        failed = undefined;
        try {
            await client.browse(value);
            if (current()) selected = value;
        } catch { if (current()) failed = value; }
    }

    onMount(() => {
        if (scroller) scroller.scrollTop = scroll;
        return () => request.invalidate();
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
            {#each statuses as status (status)}
                {@const Icon = statusIcons[status]}
                <li><NavigationItem label={t(status)} selected={selected === status} onclick={() => browse(status)}>
                    {#snippet icon()}<Icon aria-hidden="true" />{/snippet}
                </NavigationItem></li>
            {/each}
        </SidebarMenu>
    </SidebarSection>
    {#if failed}<SidebarFeedback state="error" message={t("actionFailed")} retry={() => failed && browse(failed)} retryLabel={t("retry")} />{/if}
</PrimarySidebar>
