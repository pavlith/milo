<script lang="ts">
    import { onMount, tick, untrack } from "svelte";
    import { Button } from "@milo-platform/ui/button";
    import { ErrorState } from "@milo-platform/ui/error-state";
    import { LoadingState } from "@milo-platform/ui/loading-state";
    import { SearchInput } from "@milo-platform/ui/search-input";
    import { NavigationItem } from "@milo-platform/ui/sidebar/navigation";
    import { latestRequest } from "@milo-platform/view/pagination";
    import ChevronDownIcon from "@lucide/svelte/icons/chevron-down";
    import FolderIcon from "@lucide/svelte/icons/folder";
    import PlusIcon from "@lucide/svelte/icons/plus";
    import SettingsIcon from "@lucide/svelte/icons/settings-2";
    import ContactsTabs from "../../shared/contacts-tabs.svelte";
    import GroupForm from "../../shared/group-form.svelte";
    import { newID, sectionResource, type ContactClient, type Group } from "../../shared/client";
    import { readPresentationState, scrollPosition, type PresentationState } from "../../shared/navigation-state";
    import { translator, type Locale } from "../../shared/i18n";

    let { client, locale, active, onRefresh, presentation }: {
        client: ContactClient; locale: Locale; active?: string; onRefresh: (fn: () => void) => () => void;
        presentation: PresentationState;
    } = $props();

    const saved = untrack(() => readPresentationState(presentation.initial));
    let t = $derived(translator(locale));
    let lastSection = $state(sectionResource(saved.section) ? saved.section : "all");
    let expanded = $state(saved.expanded !== false);
    let query = $state(typeof saved.query === "string" ? saved.query.slice(0, 64) : "");
    let scroll = $state(scrollPosition(saved.scroll));
    let scroller = $state<HTMLDivElement>();
    let addButton = $state<HTMLButtonElement | null>(null);
    let groups = $state.raw<Group[]>([]);
    let editing = $state<Group>();
    let loadState = $state<"loading" | "ready" | "failed">("loading");
    let failedSection = $state<string>();
    let groupRequest: AbortController | undefined;
    const navigationRequest = latestRequest();
    const groupList = $props.id();

    let filtered = $derived.by(() => {
        const needle = query.trim().toLocaleLowerCase(locale);
        return needle ? groups.filter(({ name }) => name.toLocaleLowerCase(locale).includes(needle)) : groups;
    });

    $effect(() => {
        presentation.save(JSON.stringify({ section: lastSection, query, expanded, scroll }));
    });

    $effect(() => {
        const next = active;
        if (!sectionResource(next)) return;
        untrack(() => {
            if (next === lastSection) return;
            lastSection = next;
            if (next === "groups" || next.startsWith("group:")) {
                expanded = true;
                void revealSelected();
            }
        });
    });

    async function revealSelected() {
        await tick();
        scroller?.querySelector('[aria-current="page"]')?.scrollIntoView({ block: "nearest", inline: "nearest" });
    }

    async function refresh() {
        groupRequest?.abort();
        const request = new AbortController();
        groupRequest = request;
        try {
            const result = await client.groups(request.signal);
            if (request.signal.aborted) return;
            groups = result;
            loadState = "ready";
        } catch { if (!request.signal.aborted) loadState = "failed"; }
    }

    async function browse(section: string) {
        const current = navigationRequest.begin();
        failedSection = undefined;
        try {
            await client.browse(section);
            if (current()) lastSection = section;
        } catch { if (current()) failedSection = section; }
    }

    async function finishForm(id?: string) {
        editing = undefined;
        await tick();
        addButton?.focus();
        if (id) {
            query = "";
            await refresh();
            await browse("group:" + id);
        }
    }

    onMount(() => {
        void refresh().then(async () => {
            await tick();
            if (scroller) scroller.scrollTop = scroll;
        });
        const release = onRefresh(refresh);
        return () => { groupRequest?.abort(); navigationRequest.invalidate(); release(); };
    });
</script>

<nav class="plugin-page contact-sidebar" aria-label={t("contacts")}>
    <ContactsTabs active={lastSection} {t} change={browse} />
    <section class="contact-sidebar-groups" aria-label={t("groups")}>
        <div class="contact-sidebar-heading">
            <NavigationItem label={t("groups")} expanded={expanded || !!editing} controls={groupList}
                aria-disabled={editing ? true : undefined}
                onclick={() => { if (!editing) expanded = !expanded; }}>
                {#snippet icon()}<ChevronDownIcon class="contact-sidebar-chevron" aria-hidden="true" />{/snippet}
            </NavigationItem>
            <Button variant="ghost" size="icon-xs" aria-label={t("newGroup")} title={t("newGroup")}
                bind:ref={addButton} disabled={!!editing}
                onclick={() => { expanded = true; editing = { id: newID(), revision: 0, name: "" }; }}>
                <PlusIcon aria-hidden="true" />
            </Button>
        </div>
        <div id={groupList} class="contact-sidebar-body" hidden={!expanded}>
            {#if editing}
                <GroupForm {client} {t} group={editing} saved={finishForm} cancel={() => void finishForm()} />
            {/if}
            <NavigationItem label={t("manageGroups")} selected={lastSection === "groups"} onclick={() => browse("groups")}>
                {#snippet icon()}<SettingsIcon aria-hidden="true" />{/snippet}
            </NavigationItem>
            {#if groups.length || query}
                <SearchInput value={query} label={t("filterGroups")} placeholder={t("groupSearchPlaceholder")}
                    clearLabel={t("clearSearch")}
                    change={(value) => { query = value; }} />
            {/if}
            {#if loadState === "loading"}
                <LoadingState class="contact-sidebar-status" message={t("loading")} />
            {:else if loadState === "failed"}
                <ErrorState class="contact-sidebar-status" message={t("groupsFailed")}>
                    {#snippet retry()}<Button variant="outline" size="xs" onclick={refresh}>{t("retry")}</Button>{/snippet}
                </ErrorState>
            {/if}
            <div class="contact-sidebar-scroll" bind:this={scroller} onscroll={(event) => {
                if (loadState === "ready" && expanded) scroll = event.currentTarget.scrollTop;
            }}>
                {#if loadState === "ready" && !filtered.length}
                    <p class="contact-sidebar-status" role="status">{t(query.trim() ? "noGroupsMatch" : "emptyGroups")}</p>
                {/if}
                <ul class="contact-sidebar-rows">
                    {#each filtered as group (group.id)}
                        {@const section = "group:" + group.id}
                        <li>
                            <NavigationItem label={group.name} selected={lastSection === section} onclick={() => browse(section)}>
                                {#snippet icon()}<FolderIcon aria-hidden="true" />{/snippet}
                            </NavigationItem>
                        </li>
                    {/each}
                </ul>
            </div>
        </div>
    </section>
    {#if failedSection}
        <ErrorState class="contact-sidebar-status" message={t("sectionOpenFailed")}>
            {#snippet retry()}<Button variant="outline" size="xs" onclick={() => failedSection && browse(failedSection)}>{t("retry")}</Button>{/snippet}
        </ErrorState>
    {/if}
</nav>
