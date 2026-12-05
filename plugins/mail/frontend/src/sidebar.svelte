<script lang="ts">
    import { onMount, untrack } from "svelte";
    import { SvelteSet } from "svelte/reactivity";
    import { unifiedInboxId, type Account, type Folder, type Locale, type MailClient } from "../../shared/client";
    import { jobLabel, translator } from "../../shared/i18n";
    import { paged } from "@milo-platform/view/paged.svelte";
    import { observeStatus } from "../../shared/status.svelte";
    import DraftNavigation from "../../shared/draft-navigation.svelte";
    import FolderPicker from "../../shared/folder-picker.svelte";
    import Icon from "../../shared/sidebar-icon.svelte";
    import TreeView from "@milo-platform/view/tree-view.svelte";

    let { client, locale, activeFolder, subscribeRefresh }: {
        client: MailClient;
        locale: Locale;
        activeFolder?: string;
        subscribeRefresh?: (listener: () => void) => () => void;
    } = $props();
    let t = $derived(translator(locale));
    let selected = $state.raw<Folder>();
    let unified = $state.raw<Folder>();
    let error = $state(false);
    let navigationRequest = 0;
    let refreshVersion = $state(0);
    const expanded = new SvelteSet<string>();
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

    function refreshLocal() {
        if (list.loading) return;
        refreshVersion++;
        void list.refresh();
        void refreshUnified();
    }

    function toggle(id: string) {
        if (expanded.has(id)) expanded.delete(id);
        else expanded.add(id);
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

<nav class="mail-ui milo-form mail-sidebar" aria-label={t("mail")}>
    <div class="mail-sidebar-scroll" aria-busy={list.loading}>
        {#if error}<p class="mail-sidebar-note mail-error" role="alert">{t("openFailed")}</p>{/if}
        {#if list.failed}
            <p class="mail-sidebar-note mail-error" role="alert">{t("accountsFailed")}</p>
            <button class="mail-sidebar-link" type="button" onclick={() => list.refresh()}>{t("retry")}</button>
        {:else if !list.loaded}
            <p class="mail-sidebar-note mail-muted" role="status">{t("loading")}</p>
        {:else if !list.items.length}
            <div class="mail-sidebar-empty">
                <Icon name="mail" />
                <p>{t("noAccounts")}</p>
                <p>{t("accountsSettingsHint")}</p>
            </div>
        {/if}

        <DraftNavigation {client} {locale} />
        {#if unified && list.items.length}
            <button type="button" class="mail-folder mail-unified-folder" data-selected={activeFolder === unifiedInboxId || undefined} aria-current={activeFolder === unifiedInboxId ? "page" : undefined} onclick={() => open(unified!)} title={t("unified")}>
                <Icon name="inbox" />
                <span class="mail-clip mail-folder-label">{t("unified")}</span>
                {#if unified.unread}<span class="mail-unread-count" aria-label={t("cachedUnread") + ": " + unified.unread}>{unified.unread}</span>{/if}
            </button>
        {/if}

        <TreeView items={list.items} keyOf={(account) => account.id} isExpanded={(account) => expanded.has(account.id)} branchClass="mail-sidebar-account">
            {#snippet header(account, isOpen)}
                {@const syncing = job.current?.kind === "sync" && job.current.accountId === account.id && job.current.state === "running"}
                <div class="mail-sidebar-account-header">
                    <button class="mail-sidebar-account-toggle" type="button" aria-expanded={isOpen} title={account.address} onclick={() => toggle(account.id)}>
                        <span class="mail-sidebar-chevron" class:expanded={isOpen}><Icon name="chevron" /></span>
                        <span class="mail-sidebar-account-icon"><Icon name="mail" /></span>
                        <span class="mail-clip">{account.address}</span>
                    </button>
                    {#if account.host}
                        {#if syncing}
                            <button class="mail-sidebar-icon" type="button" title={t("cancelSync")} aria-label={t("cancelSync") + ": " + account.address} disabled={!!job.pending} onclick={job.cancel}>
                                <Icon name="stop" />
                            </button>
                        {:else}
                            <button class="mail-sidebar-icon" type="button" title={t("sync")} aria-label={t("sync") + ": " + account.address} disabled={job.busy || job.unavailable} onclick={() => job.start("sync", { account: account.id })}>
                                <Icon name="refresh" />
                            </button>
                        {/if}
                    {/if}
                </div>
            {/snippet}
            {#snippet branchChildren(account)}
                <FolderPicker {client} account={account.id} revision={job.current?.revision} {refreshVersion} {selected} {t} choose={(folder) => void open(folder)} />
            {/snippet}
            {#snippet footer(account)}
                {#if job.current?.kind === "sync" && job.current.accountId === account.id && job.current.state !== "done"}
                    <p class="mail-sidebar-note mail-account-status" class:mail-error={job.current.state === "failed"} class:mail-muted={job.current.state !== "failed"} role={job.current.state === "failed" ? "alert" : "status"}>
                        {t(jobLabel(job.current))}
                    </p>
                {/if}
            {/snippet}
        </TreeView>

        {#if job.unavailable}<p class="mail-sidebar-note mail-error" role="alert">{t("statusFailed")}</p>{/if}
        {#if job.rejected === "sync" || job.rejected === "cancel"}
            <p class="mail-sidebar-note mail-error" role="alert">{t(job.rejected === "cancel" ? "cancelFailed" : "syncStartFailed")}</p>
        {/if}
        {#if list.next}
            <button class="mail-sidebar-link" type="button" disabled={list.loading} onclick={list.more}>{t("moreAccounts")}</button>
        {/if}
    </div>
</nav>
