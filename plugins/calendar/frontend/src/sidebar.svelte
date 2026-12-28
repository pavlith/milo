<script lang="ts">
    import { onMount, tick, untrack } from "svelte";
    import type { PluginBridge } from "@milo-platform/plugin-ui";
    import { NavigationItem, PrimarySidebar, SidebarMenu, SidebarFeedback } from "@milo-platform/ui/sidebar/navigation";
    import { createSidebarPresentation, subscribeSidebarRefresh } from "@milo-platform/view/layout";
    import { latestRequest } from "@milo-platform/view/pagination";
    import { translator, type Locale } from "../../shared/i18n";
    import type { Calendar, CalendarClient } from "../../shared/client";

    let { bridge, client, locale, active }: {
        bridge: PluginBridge; client: CalendarClient; locale: Locale; active?: string;
    } = $props();

    const sidebar = untrack(() => createSidebarPresentation(bridge.surfaceState, bridge.setSurfaceState, { selected: "all" }));
    const navigation = latestRequest();
    let scroller = $state<HTMLElement | null>(null);
    let selected = $state(sidebar.saved.selected ?? "all");
    let calendars = $state.raw<Calendar[]>([]);
    let loading = $state(true);
    let failed = $state(false);
    let failedSelection = $state<string>();
    let request: AbortController | undefined;
    let t = $derived(translator(locale));

    $effect(() => {
        if (active) {
            navigation.invalidate();
            selected = active;
            failedSelection = undefined;
        }
    });
    $effect(() => sidebar.save({ selected, expanded: [] }));

    async function refresh() {
        request?.abort();
        const current = new AbortController();
        request = current;
        loading = true;
        failed = false;
        try {
            const values = await client.calendars(current.signal);
            if (current.signal.aborted) return;
            calendars = values;
            if (selected !== "all" && !values.some((calendar) => calendar.id === selected)) selected = "all";
            await tick();
            if (!current.signal.aborted) sidebar.restore(scroller);
        } catch {
            if (!current.signal.aborted) failed = true;
        } finally {
            if (!current.signal.aborted) loading = false;
        }
    }

    async function browse(id: string) {
        const current = navigation.begin();
        failedSelection = undefined;
        try {
            await client.open(id);
            if (current()) selected = id;
        } catch {
            if (current()) failedSelection = id;
        }
    }

    onMount(() => {
        void refresh();
        const stop = subscribeSidebarRefresh(bridge, refresh);
        return () => {
            stop();
            request?.abort();
            navigation.invalidate();
        };
    });
</script>

<PrimarySidebar standalone aria-label={t("calendar")} aria-busy={loading} bind:ref={scroller}
    onscroll={(event) => sidebar.capture(event.currentTarget)}>
    <SidebarMenu>
        <li><NavigationItem label={t("all")} selected={selected === "all"} onclick={() => browse("all")} /></li>
        {#each calendars as calendar (calendar.id)}
            <li><NavigationItem label={calendar.name} selected={selected === calendar.id} onclick={() => browse(calendar.id)}>
                {#snippet icon()}<span class="calendar-dot" style:background={calendar.color}></span>{/snippet}
            </NavigationItem></li>
        {/each}
    </SidebarMenu>
    {#if loading}<SidebarFeedback state="loading" message={t("loading")} />
    {:else if failed}<SidebarFeedback state="error" message={t("failed")} retry={refresh} retryLabel={t("retry")} />
    {:else if !calendars.length}<SidebarFeedback state="empty" message={t("emptyCalendars")} />{/if}
    {#if failedSelection}
        <SidebarFeedback state="error" message={t("failed")} retry={() => { if (failedSelection) return browse(failedSelection); }} retryLabel={t("retry")} />
    {/if}
</PrimarySidebar>
