<script lang="ts">
    import { ErrorState } from "@milo-platform/ui/error-state";
    import { EmptyState } from "@milo-platform/ui/empty-state";
    import { LoadingState } from "@milo-platform/ui/loading-state";
    import { InlineStatus } from "@milo-platform/ui/inline-status";
    import { Button } from "@milo-platform/ui/button";
    import { NavigationItem, PrimarySidebar, SidebarMenu, type SidebarControl } from "@milo-platform/ui/sidebar/navigation";
    import InboxIcon from "@lucide/svelte/icons/inbox";
    import MailIcon from "@lucide/svelte/icons/mail";
    import RefreshIcon from "@lucide/svelte/icons/refresh-cw";
    import StopIcon from "@lucide/svelte/icons/square";
    import { onMount, untrack } from "svelte";
    import { SvelteSet } from "svelte/reactivity";
    import { unifiedInboxId, type Account, type Folder, type Locale, type MailClient } from "../../shared/client";
    import { jobLabel, translator } from "../../shared/i18n";
    import { paged } from "@milo-platform/view/pagination";
    import { observeStatus } from "../../shared/status.svelte";
    import DraftNavigation from "../../shared/draft-navigation.svelte";
    import FolderPicker from "../../shared/folder-picker.svelte";

    let { client, locale, activeFolder, activeDraft, subscribeRefresh }: {
        client: MailClient;
        locale: Locale;
        activeFolder?: string;
        activeDraft?: string;
        subscribeRefresh?: (listener: () => Promise<void>) => () => void;
    } = $props();
    let t = $derived(translator(locale));
    let selected = $state.raw<Folder>();
    let unified = $state.raw<Folder>();
    let error = $state(false);
    let navigationRequest = 0;
    let refreshVersion = $state(0);
    const expanded = new SvelteSet<string>();
    const sidebarId = $props.id();
    let initialized = false;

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
        const id = activeFolder;
        let current = true;
        selected = undefined;
        if (id) {
            void client.folder(id).then((folder) => {
                if (!current) return;
                selected = folder ?? undefined;
                if (folder?.accountId) expanded.add(folder.accountId);
            }).catch(() => {
                // A failed lookup must not keep an unrelated folder selected.
            });
        }
        return () => { current = false; };
    });

    async function refreshUnified() {
        try { unified = (await client.folder(unifiedInboxId)) ?? undefined; } catch { unified = undefined; }
    }

    async function refreshLocal() {
        if (list.loading) return;
        refreshVersion++;
        await Promise.all([list.refresh(), refreshUnified()]);
    }

    function toggle(id: string) {
        if (expanded.has(id)) expanded.delete(id);
        else expanded.add(id);
    }

    function accountActions(account: Account): SidebarControl[] {
        if (!account.host) return [];
        const syncing = job.current?.kind === "sync" && job.current.accountId === account.id && job.current.state === "running";
        return [syncing ? {
            id: "sync", label: t("cancelSync") + " · " + account.address, icon: StopIcon,
            disabled: !!job.pending, run: job.cancel,
        } : {
            id: "sync", label: t("sync") + " · " + account.address, icon: RefreshIcon,
            disabled: job.busy || job.unavailable, run: () => job.start("sync", { account: account.id }),
        }];
    }

    async function open(folder: Folder) {
        const request = ++navigationRequest;
        error = false;
        try {
            await client.openFolder(folder.id);
        } catch {
            if (request === navigationRequest) error = true;
        }
    }

    onMount(() => {
        void list.refresh();
        void refreshUnified();
        const unsubscribe = subscribeRefresh?.(refreshLocal);
        return () => {
            unsubscribe?.();
            navigationRequest++;
            list.invalidate();
        };
    });
</script>

<PrimarySidebar standalone aria-label={t("mail")} aria-busy={list.loading}>
    {#if error}<ErrorState class="sidebar-feedback" message={t("openFailed")} />{/if}
    <DraftNavigation {client} {locale} {activeDraft} />
    {#if unified && list.items.length}
        {@const folder = unified}
        <NavigationItem selected={activeFolder === unifiedInboxId} label={t("unified")}
            count={folder.unread || undefined} countLabel={t("cachedUnread") + ": " + folder.unread} onclick={() => open(folder)}>
            {#snippet icon()}<InboxIcon aria-hidden="true" />{/snippet}
        </NavigationItem>
    {/if}
    {#if list.failed}
        <ErrorState class="sidebar-feedback" message={t("accountsFailed")}>
            {#snippet retry()}<Button variant="outline" size="xs" onclick={list.retry}>{t("retry")}</Button>{/snippet}
        </ErrorState>
    {:else if !list.loaded}
        <LoadingState class="sidebar-feedback" message={t("loading")} />
    {:else if !list.items.length}
        <EmptyState class="sidebar-feedback" message={t("noAccounts")} description={t("accountsSettingsHint")} />
    {/if}

    {#if list.items.length}
        <SidebarMenu>
            {#each list.items as account (account.id)}
                <li>
                    <NavigationItem label={account.address} variant="section" expanded={expanded.has(account.id)}
                        controls={sidebarId + "-" + encodeURIComponent(account.id)} lazy actionItems={accountActions(account)} contextMenu onclick={() => toggle(account.id)}>
                        {#snippet icon()}<MailIcon aria-hidden="true" />{/snippet}
                        {#snippet children()}
                            <FolderPicker {client} account={account.id} revision={job.current?.revision} {refreshVersion} {selected} {t} choose={(folder) => void open(folder)} />
                        {/snippet}
                    </NavigationItem>
                    {#if job.current?.kind === "sync" && job.current.accountId === account.id && job.current.state !== "done"}
                        <InlineStatus class="sidebar-feedback" tone={job.current.state === "failed" ? "error" : "muted"} message={t(jobLabel(job.current))} />
                    {/if}
                </li>
            {/each}
        </SidebarMenu>
    {/if}

    {#if job.unavailable}<ErrorState class="sidebar-feedback" message={t("statusFailed")} />{/if}
    {#if job.rejected === "sync" || job.rejected === "cancel"}
        <ErrorState class="sidebar-feedback" message={t(job.rejected === "cancel" ? "cancelFailed" : "syncStartFailed")} />
    {/if}
    {#if list.next}
        <NavigationItem label={t("moreAccounts")} disabled={list.loading} onclick={list.more} />
    {/if}
</PrimarySidebar>
