<script lang="ts">
    import { onMount, untrack } from "svelte";
    import { SvelteSet } from "svelte/reactivity";
    import type { Account, Folder, Locale, MailClient } from "../../shared/client";
    import { jobLabel, translator } from "../../shared/i18n";
    import { paged } from "../../shared/pages.svelte";
    import { observeStatus } from "../../shared/status.svelte";
    import FolderPicker from "../../shared/folder-picker.svelte";
    import Icon from "../../shared/sidebar-icon.svelte";

    let { client, locale, activeFolder }: { client: MailClient; locale: Locale; activeFolder?: string } = $props();
    let t = $derived(translator(locale));
    let selected = $state.raw<Folder>();
    let error = $state(false);
    let navigationRequest = 0;
    let refreshVersion = $state(0);
    const expanded = new SvelteSet<string>();
    let initialized = false;

    const list = paged(
        async (after) => {
            const { accounts, next } = await client.accounts(after, false);
            return { items: accounts, next };
        },
        "",
        (item: Account) => item.id
    );
    const job = observeStatus(
        untrack(() => client),
        () => {
            if (list.loaded) void list.refresh();
        }
    );

    // Load only the first account by default. Other account folder lists are
    // mounted on demand, avoiding a burst of bridge queries on activation.
    $effect(() => {
        const first = list.items[0];
        if (!initialized && first) {
            initialized = true;
            if (!activeFolder) expanded.add(first.id);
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
                if (folder) expanded.add(folder.accountId);
            }).catch(() => {
                // A failed lookup must not keep an unrelated folder selected.
            });
        }
        return () => { current = false; };
    });

    function refreshLocal() {
        refreshVersion++;
        void list.refresh();
    }

    function toggle(id: string) {
        if (expanded.has(id)) expanded.delete(id);
        else expanded.add(id);
    }

    async function open(folder?: Folder, section?: string) {
        const request = ++navigationRequest;
        error = false;
        try {
            if (folder) await client.openFolder(folder.id);
            else await client.settings(section);
        } catch {
            if (request === navigationRequest) error = true;
        }
    }

    onMount(() => {
        void list.refresh();
        return () => {
            navigationRequest++;
            list.invalidate();
        };
    });
</script>

<nav class="mail-ui mail-sidebar" aria-label={t("mail")}>
    <header class="mail-sidebar-toolbar">
        <h2>{t("accounts")}</h2>
        <div class="mail-sidebar-actions">
            <button type="button" class="mail-sidebar-icon" title={t("add")} aria-label={t("add")} onclick={() => open(undefined, "add")}>
                <Icon name="plus" />
            </button>
            <button type="button" class="mail-sidebar-icon" title={t("refresh")} aria-label={t("refresh")} disabled={list.loading} onclick={refreshLocal}>
                <Icon name="refresh" />
            </button>
        </div>
    </header>

    <div class="mail-sidebar-scroll" aria-busy={list.loading && !list.loaded}>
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
                <button class="mail-button mail-button-primary" type="button" onclick={() => open(undefined, "add")}>
                    <Icon name="plus" />{t("add")}
                </button>
            </div>
        {/if}

        {#each list.items as account (account.id)}
            {@const isOpen = expanded.has(account.id)}
            {@const syncing = job.current?.kind === "sync" && job.current.accountId === account.id && job.current.state === "running"}
            <section class="mail-sidebar-account">
                <div class="mail-sidebar-account-header">
                    <button class="mail-sidebar-account-toggle" type="button" aria-expanded={isOpen} title={account.address} onclick={() => toggle(account.id)}>
                        <span class="mail-sidebar-chevron" class:expanded={isOpen}><Icon name="chevron" /></span>
                        <Icon name="mail" />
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
                {#if isOpen}
                    <FolderPicker {client} account={account.id} revision={job.current?.revision} {refreshVersion} {selected} {t} choose={(folder) => void open(folder)} />
                {/if}
                {#if job.current?.kind === "sync" && job.current.accountId === account.id && job.current.state !== "done"}
                    <p class="mail-sidebar-note mail-account-status" class:mail-error={job.current.state === "failed"} class:mail-muted={job.current.state !== "failed"} role={job.current.state === "failed" ? "alert" : "status"}>
                        {t(jobLabel(job.current))}
                    </p>
                {/if}
            </section>
        {/each}

        {#if job.unavailable}<p class="mail-sidebar-note mail-error" role="alert">{t("statusFailed")}</p>{/if}
        {#if job.rejected === "sync" || job.rejected === "cancel"}
            <p class="mail-sidebar-note mail-error" role="alert">{t(job.rejected === "cancel" ? "cancelFailed" : "syncStartFailed")}</p>
        {/if}
        {#if list.next}
            <button class="mail-sidebar-link" type="button" disabled={list.loading} onclick={list.more}>{t("moreAccounts")}</button>
        {/if}
    </div>

    <footer class="mail-sidebar-footer">
        <button class="mail-sidebar-link" type="button" onclick={() => open()}>
            <Icon name="settings" /><span class="mail-clip">{t("settings")}</span>
        </button>
    </footer>
</nav>
