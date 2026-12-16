<script lang="ts">
    import { onMount, tick, untrack } from "svelte";
    import { ConfirmDialog } from "@milo-platform/ui/confirm-dialog";
    import { EmptyState } from "@milo-platform/ui/empty-state";
    import { Button } from "@milo-platform/ui/button";
    import { ErrorState } from "@milo-platform/ui/error-state";
    import { LoadingState } from "@milo-platform/ui/loading-state";
    import { NavigationItem, PrimarySidebar, SidebarMenu, type SidebarControl } from "@milo-platform/ui/sidebar/navigation";
    import { latestRequest } from "@milo-platform/view/pagination";
    import PencilIcon from "@lucide/svelte/icons/pencil";
    import TrashIcon from "@lucide/svelte/icons/trash-2";
    import FolderIcon from "@lucide/svelte/icons/folder";
    import ContactsTabs from "../../shared/contacts-tabs.svelte";
    import { sectionResource, type ContactClient, type Group } from "../../shared/client";
    import { readPresentationState, scrollPosition, type PresentationState } from "../../shared/navigation-state";
    import { translator, type Locale } from "../../shared/i18n";

    let { client, locale, active, onRefresh, onDataChanged, onGroupRemoved, presentation }: {
        client: ContactClient; locale: Locale; active?: string; onRefresh: (fn: () => void) => () => void;
        onGroupRemoved: (id: string) => Promise<boolean>; presentation: PresentationState; onDataChanged: (fn: () => void) => () => void;
    } = $props();

    const saved = untrack(() => readPresentationState(presentation.initial));
    let t = $derived(translator(locale));
    let lastSection = $state(sectionResource(saved.section) ? saved.section : "all");
    let expanded = $state(saved.expanded !== false);
    let scroll = $state(scrollPosition(saved.scroll));
    let scroller = $state<HTMLElement | null>(null);
    let groups = $state.raw<Group[]>([]);
    let loadState = $state<"loading" | "ready" | "failed">("loading");
    let failedSection = $state<string>();
    let actionFailed = $state(false);
    let deleting = $state.raw<Group>();
    let removing = $state(false);
    let confirm: ConfirmDialog;
    let groupRequest: AbortController | undefined;
    const navigationRequest = latestRequest();
    const groupList = $props.id();

    $effect(() => {
        presentation.save(JSON.stringify({ section: lastSection, expanded, scroll }));
    });

    $effect(() => {
        const next = active;
        if (!sectionResource(next)) return;
        untrack(() => {
            navigationRequest.invalidate();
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
            if (lastSection.startsWith("group:") && !result.some(({ id }) => "group:" + id === lastSection)) {
                lastSection = "all";
            }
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

    function groupActions(group: Group): SidebarControl[] {
        return [{
            id: "edit", label: t("editGroup") + " · " + group.name, icon: PencilIcon, disabled: removing,
            run: () => {
                actionFailed = false;
                void client.editGroup(group.id).catch(() => { actionFailed = true; });
            },
        }, {
            id: "delete", label: t("deleteGroup") + " · " + group.name, icon: TrashIcon, destructive: true,
            disabled: removing,
            run: (origin) => {
                actionFailed = false;
                deleting = group;
                confirm.show(origin);
            },
        }];
    }

    async function remove() {
        if (!deleting || removing) return;
        const group = deleting;
        removing = true;
        try {
            await client.deleteGroup(group);
            try {
                actionFailed = !await onGroupRemoved(group.id);
            } catch { actionFailed = true; }
        } catch (error) {
            void refresh();
            throw error;
        } finally { removing = false; }
    }

    function groupTrigger() {
        return scroller?.querySelector<HTMLButtonElement>('[aria-controls="' + groupList + '"]') ?? undefined;
    }

    onMount(() => {
        void refresh().then(async () => {
            await tick();
            if (scroller) scroller.scrollTop = scroll;
        });
        const release = onRefresh(refresh);
        const unsubscribe = onDataChanged(refresh);
        return () => { groupRequest?.abort(); navigationRequest.invalidate(); release(); unsubscribe(); };
    });
</script>

<PrimarySidebar standalone aria-label={t("contacts")} bind:ref={scroller}
    onscroll={(event) => { if (loadState === "ready") scroll = event.currentTarget.scrollTop; }}>
    <ContactsTabs active={lastSection} {t} change={browse} />
    <NavigationItem label={t("groups")} variant="section" {expanded} controls={groupList}
        onclick={() => { expanded = !expanded; }}>
        {#snippet children()}
            {#if loadState === "loading"}
                <LoadingState class="sidebar-feedback" message={t("loading")} />
            {:else if loadState === "failed"}
                <ErrorState class="sidebar-feedback" message={t("groupsFailed")}>
                    {#snippet retry()}<Button variant="outline" size="xs" onclick={refresh}>{t("retry")}</Button>{/snippet}
                </ErrorState>
            {:else if !groups.length}
                <EmptyState class="sidebar-feedback" message={t("emptyGroups")} />
            {/if}
            <SidebarMenu>
                {#each groups as group (group.id)}
                    {@const section = "group:" + group.id}
                    <li>
                        <NavigationItem label={group.name} selected={lastSection === section}
                            actionItems={groupActions(group)} contextMenu onclick={() => browse(section)}>
                            {#snippet icon()}<FolderIcon aria-hidden="true" />{/snippet}
                        </NavigationItem>
                    </li>
                {/each}
            </SidebarMenu>
        {/snippet}
    </NavigationItem>
    {#if failedSection}
        <ErrorState class="sidebar-feedback" message={t("sectionOpenFailed")}>
            {#snippet retry()}<Button variant="outline" size="xs" onclick={() => failedSection && browse(failedSection)}>{t("retry")}</Button>{/snippet}
        </ErrorState>
    {/if}
    {#if actionFailed}<ErrorState class="sidebar-feedback" message={t("actionFailed")} />{/if}
</PrimarySidebar>
<ConfirmDialog bind:this={confirm} title={t("deleteGroup")} description={deleting && t("confirmNamedGroup", deleting.name)}
    confirmLabel={t("deleteGroup")} cancelLabel={t("cancel")} errorMessage={t("actionFailed")}
    confirm={remove} destructive fallback={groupTrigger} />
