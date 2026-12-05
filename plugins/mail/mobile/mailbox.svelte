<script lang="ts">
    import { FormField } from "@milo-platform/ui/form-field";
    import { Toolbar } from "@milo-platform/ui/toolbar";
    import { ErrorState } from "@milo-platform/ui/error-state";
    import { LoadingState } from "@milo-platform/ui/loading-state";
    import { EmptyState } from "@milo-platform/ui/empty-state";
    import { Select } from "@milo-platform/ui/select";
    import { onMount, untrack } from "svelte";
    import { unifiedInboxId, type Account, type Folder, type Locale, type MailClient } from "../shared/client";
    import { jobLabel, translator } from "../shared/i18n";
    import { paged } from "@milo-platform/view/pagination";
    import { latestRequest } from "../shared/pagination";
    import { observeStatus } from "../shared/status.svelte";
    import { Button } from "@milo-platform/ui/button";
    import DraftNavigation from "../shared/draft-navigation.svelte";
    import FolderPicker from "../shared/folder-picker.svelte";
    import Inbox from "../shared/inbox.svelte";
    import type { MailView } from "./client";

    let { client, locale, view }: { client: MailClient; locale: Locale; view: MailView } = $props();
    let t = $derived(translator(locale));
    let account = $state(untrack(() => view.account));
    let remembered = $state.raw<Account>();
    let folder = $state.raw<Folder>();
    let restoring = $state(untrack(() => !!view.folder));
    let settingsFailed = $state(false);
    const restoringFolder = latestRequest();

    const list = paged(
        async (after, signal) => {
            const { accounts, next } = await client.accounts(after, false, signal);
            return { items: accounts, next };
        },
        "",
        (item: Account) => item.id
    );
    let active = $derived(list.items.find(({ id }) => id === account) ?? remembered);
    let options = $derived(
        remembered && !list.items.some(({ id }) => id === remembered?.id) ? [remembered, ...list.items] : list.items
    );
    const job = observeStatus(
        untrack(() => client),
        () => { void list.refresh(); if (account === unifiedInboxId && !restoring) void loadUnified(); }
    );

    async function loadUnified() {
        const current = restoringFolder.begin();
        try {
            const item = await client.folder(unifiedInboxId);
            if (current() && account === unifiedInboxId && item) selectFolder(item);
        } catch { /* a later refresh can retry */ }
    }

    function selectAccount(id: string) {
        restoringFolder.invalidate();
        restoring = false;
        remembered = undefined;
        account = view.account = id;
        view.folder = "";
        view.list = undefined;
        folder = undefined;
        if (id === unifiedInboxId) void loadUnified();
    }

    function selectFolder(item: Folder) {
        if (item.id !== view.folder) view.list = undefined;
        view.folder = item.id;
        view.list ??= { search: "", pages: 1, scroll: 0 };
        folder = item;
    }

    async function restore() {
        const current = restoringFolder.begin();
        try {
            if (account === unifiedInboxId && !view.folder) {
                const item = await client.folder(unifiedInboxId);
                if (current() && item) selectFolder(item);
            } else if (view.folder) {
                const previous = await client.folder(view.folder);
                if (!current()) return;
                if (account === unifiedInboxId && previous?.id === unifiedInboxId) selectFolder(previous);
                else if (previous?.accountId === account) {
                    remembered = { id: account, address: previous.address };
                    selectFolder(previous);
                }
            }
        } catch {
            // The folder picker can retry and select an available folder.
        } finally {
            if (current()) restoring = false;
        }
    }

    async function settings(add = false) {
        settingsFailed = false;
        try {
            await client.settings(add ? "add" : undefined);
        } catch {
            settingsFailed = true;
        }
    }

    $effect(() => {
        if (!restoring && list.loaded && account !== unifiedInboxId && !active && list.items.length) selectAccount(list.items[0].id);
    });

    onMount(() => {
        void list.refresh();
        void restore();
        return () => {
            restoringFolder.invalidate();
            list.invalidate();
        };
    });
</script>

<div class="mail-ui milo-form mail-touch mail-stack">
    <Toolbar aria-label={t("settings")}>
        <Button variant="ghost" onclick={() => settings()}>{t("settings")}</Button>
        {#if !list.items.length}<Button variant="ghost" onclick={() => settings(true)}>+ {t("add")}</Button>{/if}
    </Toolbar>
    <DraftNavigation {client} {locale} mobile />
    {#if settingsFailed}<ErrorState class="mail-error" message={t("openFailed")} />{/if}
    {#if list.failed}
        <ErrorState class="mail-error" message={t("accountsFailed")}>
            {#snippet retry()}<Button variant="outline" onclick={() => list.refresh()}>{t("retry")}</Button>{/snippet}
        </ErrorState>
    {:else if !list.loaded || restoring}
        <LoadingState class="mail-muted" message={t("loading")} />
    {:else if !options.length}
        <EmptyState class="mail-muted" message={t("noAccounts")} />
    {/if}
    {#if options.length}
        <FormField label={t("account")}>
            {#snippet children(control)}<Select {...control} value={account} onchange={(event) => selectAccount(event.currentTarget.value)}>
                <option value={unifiedInboxId}>{t("unified")}</option>
                {#each options as item (item.id)}<option value={item.id}>{item.address}</option>{/each}
            </Select>{/snippet}
        </FormField>
    {/if}
    {#if list.next}
        <div><Button variant="outline" disabled={list.loading} onclick={list.more}>{t("moreAccounts")}</Button></div>
    {/if}
    {#if active && !restoring && account !== unifiedInboxId}
        {#key account}
            <FolderPicker
                {client}
                {account}
                {t}
                mobile
                selected={folder}
                revision={job.current?.revision}
                choose={selectFolder}
            />
        {/key}
        {#if !folder && active.host}
            <div class="mail-flex">
                {#if job.current?.kind === "sync" && job.current.accountId === account && job.current.state === "running"}
                    <Button variant="outline" disabled={!!job.pending} onclick={job.cancel}>{t("cancelSync")}</Button>
                {:else}
                    <Button variant="outline" disabled={job.busy} onclick={() => job.start("sync", { account })}>{t("sync")}</Button>
                {/if}
                {#if job.current?.kind === "sync" && job.current.accountId === account}
                    <p class="mail-muted" role="status">{t(jobLabel(job.current))}</p>
                {/if}
                {#if job.rejected}<p class="mail-error" role="alert">
                        {t(job.rejected === "cancel" ? "cancelFailed" : "syncStartFailed")}
                    </p>{/if}
            </div>
        {/if}
    {/if}
    {#if folder}
        {#key folder.id}
            <Inbox {client} {locale} {folder} mobile memory={view.list} />
        {/key}
    {/if}
</div>
