<script lang="ts">
    import { onMount, tick, untrack } from "svelte";
    import type { PluginBridge } from "@milo-platform/plugin-ui";
    import { ConfirmDialog } from "@milo-platform/ui/confirm-dialog";
    import { NavigationItem, PrimarySidebar, SidebarMenu, SidebarSection, SidebarFeedback, type SidebarControl } from "@milo-platform/ui/sidebar/navigation";
    import { latestRequest } from "@milo-platform/view/pagination";
    import PencilIcon from "@lucide/svelte/icons/pencil";
    import TrashIcon from "@lucide/svelte/icons/trash-2";
    import FolderIcon from "@lucide/svelte/icons/folder";
    import ContactsTabs from "../../shared/contacts-tabs.svelte";
    import { sectionResource, type ContactClient, type Group } from "../../shared/client";
    import type { PresentationState } from "../../shared/navigation-state";
    import { createSidebarPresentation, subscribeSidebarRefresh } from "@milo-platform/view/layout";
    import { translator, type Locale } from "../../shared/i18n";

    let { client, locale, active, onRefresh, onDataChanged, onGroupRemoved, presentation, bridge }: {
        bridge: PluginBridge; client: ContactClient; locale: Locale; active?: string; onRefresh: (fn: () => void) => () => void;
        onGroupRemoved: (id: string) => Promise<boolean>; presentation: PresentationState; onDataChanged: (fn: () => void) => () => void;
    } = $props();

    const sidebar = untrack(() => createSidebarPresentation(presentation.initial, presentation.save, { selected: "all", expanded: ["groups"] }));
    const { saved } = sidebar;
    let t = $derived(translator(locale));
    let lastSection = $state(sectionResource(saved.selected) ? saved.selected : "all");
    let expanded = $state(saved.expanded.includes("groups"));
    let scroller = $state<HTMLElement | null>(null);
    let groups = $state.raw<Group[]>([]);
    let loadState = $state<"loading" | "ready" | "failed">("loading");
    let failedSection = $state<string>();
    let actionFailed = $state(false);
    let deleting = $state.raw<Group>();
    let removing = $state(false);
    let confirm: ConfirmDialog;
    let releaseDialog: (() => void) | undefined;
    function dialogOpenChange(open: boolean) {
        if (open) releaseDialog ??= bridge.holdEviction();
        else {
            releaseDialog?.();
            releaseDialog = undefined;
            deleting = undefined;
        }
    }
    let groupRequest: AbortController | undefined;
    const navigationRequest = latestRequest();
    const groupList = $props.id();

    $effect(() => {
        sidebar.save({ selected: lastSection, expanded: expanded ? ["groups"] : [] });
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
            id: "edit", label: t("editGroup") + " · " + group.name, icon: PencilIcon, shortcut: "F2", disabled: removing,
            run: () => {
                actionFailed = false;
                void client.editGroup(group.id).catch(() => { actionFailed = true; });
            },
        }, {
            id: "delete", label: t("deleteGroup") + " · " + group.name, icon: TrashIcon, shortcut: "Delete", destructive: true,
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
            sidebar.restore(scroller);
        });
        const stopEviction = bridge.onPrepareEviction(() => {
            if (releaseDialog || removing || loadState !== "ready") return false;
            sidebar.save({ selected: lastSection, expanded: expanded ? ["groups"] : [] });
            return sidebar.flush();
        });
        const stop = subscribeSidebarRefresh({ onRefresh, onDataChanged }, refresh);
        return () => { groupRequest?.abort(); navigationRequest.invalidate(); stopEviction(); releaseDialog?.(); stop(); };
    });
</script>

<PrimarySidebar standalone aria-label={t("contacts")} aria-busy={loadState === "loading"} bind:ref={scroller}
    onscroll={(event) => sidebar.capture(event.currentTarget)}>
    <ContactsTabs active={lastSection} {t} change={browse} />
    <SidebarSection label={t("groups")} {expanded} controls={groupList}
        toggle={() => { expanded = !expanded; }}>
        {#snippet children()}
            {#if loadState === "loading"}
                <SidebarFeedback state="loading" message={t("loading")} />
            {:else if loadState === "failed"}
                <SidebarFeedback state="error" message={t("groupsFailed")} retry={refresh} retryLabel={t("retry")} />
            {:else if !groups.length}
                <SidebarFeedback state="empty" message={t("emptyGroups")} />
            {/if}
            <SidebarMenu>
                {#each groups as group (group.id)}
                    {@const section = "group:" + group.id}
                    <li>
                        <NavigationItem label={group.name} selected={lastSection === section}
                            actionItems={groupActions(group)} actionPolicy="overflow" overflowVisibility="hover-focus" contextMenu onclick={() => browse(section)}>
                            {#snippet icon()}<FolderIcon aria-hidden="true" />{/snippet}
                        </NavigationItem>
                    </li>
                {/each}
            </SidebarMenu>
        {/snippet}
    </SidebarSection>
    {#if failedSection}
        <SidebarFeedback state="error" message={t("sectionOpenFailed")} retry={() => failedSection && browse(failedSection)} retryLabel={t("retry")} />
    {/if}
    {#if actionFailed}<SidebarFeedback state="error" message={t("actionFailed")} />{/if}
</PrimarySidebar>
<ConfirmDialog bind:this={confirm} title={t("deleteGroup")} description={deleting && t("confirmNamedGroup", deleting.name)}
    confirmLabel={t("deleteGroup")} cancelLabel={t("cancel")} errorMessage={t("actionFailed")}
    confirm={remove} destructive fallback={groupTrigger} onOpenChange={dialogOpenChange} />
