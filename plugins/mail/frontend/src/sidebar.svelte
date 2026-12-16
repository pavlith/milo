<script lang="ts">
    import { InlineStatus } from "@milo-platform/ui/inline-status";
    import { NavigationItem, PrimarySidebar, SidebarMenu, SidebarSection, SidebarFeedback, type SidebarControl } from "@milo-platform/ui/sidebar/navigation";
    import InboxIcon from "@lucide/svelte/icons/inbox";
    import MailIcon from "@lucide/svelte/icons/mail";
    import RefreshIcon from "@lucide/svelte/icons/refresh-cw";
    import StopIcon from "@lucide/svelte/icons/square";
    import { onMount, tick, untrack } from "svelte";
    import { SvelteSet } from "svelte/reactivity";
    import { unifiedInboxId, type Account, type Folder, type Locale, type MailClient } from "../../shared/client";
    import { jobLabel, translator } from "../../shared/i18n";
    import { latestRequest, paged } from "@milo-platform/view/pagination";
    import { TreeView } from "@milo-platform/view/tree";
    import { createSidebarScroll, readSidebarState, sidebarStateJSON } from "@milo-platform/view/layout";
    import { observeStatus } from "../../shared/status.svelte";
    import DraftNavigation from "../../shared/draft-navigation.svelte";
    import FolderPicker from "../../shared/folder-picker.svelte";

    let { client, locale, activeFolder, activeDraft, onRefresh, onDataChanged, initialState, saveState }: {
        client: MailClient;
        locale: Locale;
        activeFolder?: string;
        activeDraft?: string;
        onRefresh?: (listener: () => Promise<void>) => () => void;
        onDataChanged?: (listener: () => void) => () => void;
        initialState?: string;
        saveState: (value: string) => void;
    } = $props();
    let t = $derived(translator(locale));
    let selected = $state.raw<Folder>();
    let unified = $state.raw<Folder>();
    let failedFolder = $state.raw<Folder>();
    const navigation = latestRequest();
    let refreshVersion = $state(0);
    const saved = untrack(() => readSidebarState(initialState, { expanded: ["accounts"] }));
    const expanded = new SvelteSet(saved.expanded.filter(id => id.startsWith("account:")).map(id => id.slice(8)));
    let accountsOpen = $state(saved.expanded.includes("accounts"));
    let draftsOpen = $state(saved.expanded.includes("drafts"));
    let scroll = $state(saved.scrollTop);
    const sidebarScroll = createSidebarScroll(saved.scrollTop);
    let scroller = $state<HTMLElement | null>(null);
    let initialized = untrack(() => !!initialState);
    let selection = $state(saved.selected);
    let folderID = $derived(selection?.startsWith("folder:") ? selection.slice(7) : undefined);
    let draftID = $derived(selection?.startsWith("draft:") ? selection.slice(6) : undefined);
    $effect(() => {
        const next = activeDraft ? "draft:" + activeDraft : activeFolder ? "folder:" + activeFolder : undefined;
        if (next) untrack(() => { navigation.invalidate(); selection = next; failedFolder = undefined; });
    });
    $effect(() => {
        saveState(sidebarStateJSON({ selected: selection,
            expanded: [...Array.from(expanded, id => "account:" + id), ...(accountsOpen ? ["accounts"] : []), ...(draftsOpen ? ["drafts"] : [])], scrollTop: scroll }));
    });

    const list = paged(
        async (after, signal) => {
            const { accounts, next } = await client.accounts(after, false, signal);
            return { items: accounts, next };
        },
        "",
        (item: Account) => item.id
    );
    const job = observeStatus(
        untrack(() => client),
        () => {
            if (list.loaded) void list.refresh();
            void refreshUnified();
        }
    );

    // Load only the first account by default. Other account folder lists are
    // mounted on demand, avoiding a burst of bridge queries on activation.
    $effect(() => {
        const first = list.items[0];
        if (!initialized && first) {
            initialized = true;
            // A stale or unresolved active resource must not leave the only
            // visible account collapsed on startup.
            const preferred = untrack(() => selected?.accountId);
            expanded.add(list.items.find(({ id }) => id === preferred)?.id ?? first.id);
        }
    });

    $effect(() => {
        const id = folderID;
        let current = true;
        selected = undefined;
        if (id) {
            void client.folder(id).then((folder) => {
                if (!current) return;
                selected = folder ?? undefined;
                if (!folder && !activeFolder && selection === "folder:" + id) selection = undefined;
                if (folder?.accountId) { expanded.add(folder.accountId); accountsOpen = true; }
            }).catch(() => {
                // A failed lookup must not keep an unrelated folder selected.
            });
        }
        return () => { current = false; };
    });

    $effect(() => {
        if (!list.loaded || list.loading || list.failed || list.next) return;
        const available = new Set(list.items.map(account => account.id));
        untrack(() => { for (const id of expanded) if (!available.has(id)) expanded.delete(id); });
    });

    async function refreshUnified() {
        try { unified = (await client.folder(unifiedInboxId)) ?? undefined; } catch { unified = undefined; }
    }

    async function refreshLocal() {
        refreshVersion++;
        await Promise.all([list.refresh(), refreshUnified()]);
    }

    function toggle(id: string) {
        if (expanded.has(id)) expanded.delete(id);
        else expanded.add(id);
    }

    function isSyncing(account: Account) {
        return job.current?.kind === "sync" && job.current.accountId === account.id && job.current.state === "running";
    }

    function accountActions(account: Account): SidebarControl[] {
        if (!account.host) return [];
        return [isSyncing(account) ? {
            id: "sync", label: t("cancelSync") + " · " + account.address, icon: StopIcon,
            visibility: "always", disabled: !!job.pending, run: job.cancel,
        } : {
            id: "sync", label: t("sync") + " · " + account.address, icon: RefreshIcon,
            disabled: job.busy || job.unavailable, run: () => job.start("sync", { account: account.id }),
        }];
    }

    async function open(folder: Folder) {
        const current = navigation.begin();
        failedFolder = undefined;
        try {
            await client.openFolder(folder.id);
            if (current()) selection = "folder:" + folder.id;
        } catch {
            if (current()) failedFolder = folder;
        }
    }

    onMount(() => {
        void list.refresh().then(async () => {
            await tick();
            sidebarScroll.restore(scroller);
        });
        void refreshUnified();
        const unsubscribe = onRefresh?.(refreshLocal);
        const changed = onDataChanged?.(() => { void refreshLocal(); });
        return () => {
            unsubscribe?.();
            changed?.();
            navigation.invalidate();
            list.invalidate();
        };
    });
</script>

<PrimarySidebar standalone aria-label={t("mail")} aria-busy={list.loading} bind:ref={scroller}
    onscroll={(event) => { scroll = sidebarScroll.capture(event.currentTarget) ?? scroll; }}>
    {#if failedFolder}<SidebarFeedback state="error" message={t("openFailed")} retry={() => failedFolder && open(failedFolder)} retryLabel={t("retry")} />{/if}
    {#if unified && list.items.length}
        {@const folder = unified}
        <SidebarMenu><li>
            <NavigationItem selected={folderID === unifiedInboxId} label={t("unified")}
                count={folder.unread || undefined} countLabel={t("cachedUnread") + ": " + folder.unread} onclick={() => open(folder)}>
                {#snippet icon()}<InboxIcon aria-hidden="true" />{/snippet}
            </NavigationItem>
        </li></SidebarMenu>
    {/if}
    <DraftNavigation {client} {locale} activeDraft={draftID} {refreshVersion} bind:open={draftsOpen} />
    <SidebarSection label={t("accounts")} lazy expanded={accountsOpen} toggle={() => { accountsOpen = !accountsOpen; }}>
        {#if list.failed}
            <SidebarFeedback state="error" message={t("accountsFailed")} retry={list.retry} retryLabel={t("retry")} />
        {:else if !list.loaded}
            <SidebarFeedback state="loading" message={t("loading")} />
        {:else if !list.items.length}
            <SidebarFeedback state="empty" message={t("noAccounts")} description={t("accountsSettingsHint")} />
        {/if}
        <TreeView items={list.items} keyOf={account => account.id} isExpanded={account => expanded.has(account.id)}>
            {#snippet header(account, isOpen, controls)}
                <SidebarSection label={account.address} expanded={isOpen} {controls}
                    actionItems={accountActions(account)} actionPolicy={isSyncing(account) ? "always" : "overflow"} overflowVisibility="hover-focus" contextMenu toggle={() => toggle(account.id)}>
                    {#snippet icon()}<MailIcon aria-hidden="true" />{/snippet}
                </SidebarSection>
            {/snippet}
            {#snippet branchChildren(account)}
                <FolderPicker {client} account={account.id} revision={job.current?.revision} {refreshVersion} {selected} {t} choose={(folder) => void open(folder)} />
            {/snippet}
            {#snippet footer(account)}
                {#if job.current?.kind === "sync" && job.current.accountId === account.id && job.current.state !== "done"}
                    <InlineStatus class="sidebar-feedback" tone={job.current.state === "failed" ? "error" : "muted"} message={t(jobLabel(job.current))} />
                {/if}
            {/snippet}
        </TreeView>
        {#if list.next}
            <SidebarFeedback state="more" message={t("moreAccounts")} disabled={list.loading} more={list.more} />
        {/if}
    </SidebarSection>

    {#if job.unavailable}<SidebarFeedback state="error" message={t("statusFailed")} />{/if}
    {#if job.rejected === "sync" || job.rejected === "cancel"}
        <SidebarFeedback state="error" message={t(job.rejected === "cancel" ? "cancelFailed" : "syncStartFailed")} />
    {/if}
</PrimarySidebar>
