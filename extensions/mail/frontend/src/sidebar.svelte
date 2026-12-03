<script lang="ts">
    import type { Account, Folder, Locale, MailClient } from "../../shared/client";
    import { jobLabel, translator } from "../../shared/i18n";
    import { paged } from "../../shared/pages.svelte";
    import { observeStatus } from "../../shared/status.svelte";
    import Button from "../../shared/button.svelte";
    import FolderPicker from "../../shared/folder-picker.svelte";
    import { onMount, untrack } from "svelte";

    let { client, locale, activeFolder }: { client: MailClient; locale: Locale; activeFolder?: string } = $props();
    let t = $derived(translator(locale));
    let selected = $state.raw<Folder>();
    let error = $state(false);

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
        () => void list.refresh()
    );

    $effect(() => {
        const id = activeFolder;
        let current = true;
        if (id) {
            void client
                .folder(id)
                .then((folder) => {
                    if (current) selected = folder ?? undefined;
                })
                .catch(() => {});
        } else {
            selected = undefined;
        }
        return () => {
            current = false;
        };
    });

    async function open(folder?: Folder, section?: string) {
        error = false;
        try {
            if (folder) await client.openFolder(folder.id);
            else await client.settings(section);
        } catch {
            error = true;
        }
    }

    onMount(() => {
        void list.refresh();
        return () => list.invalidate();
    });
</script>

<nav class="mail-ui mail-sidebar mail-stack" aria-label={t("mail")}>
    {#if error}<p class="mail-error" role="alert">{t("openFailed")}</p>{/if}
    {#if list.failed}
        <p class="mail-error" role="alert">{t("accountsFailed")}</p>
        <div><Button onclick={() => list.refresh()}>{t("retry")}</Button></div>
    {:else if !list.loaded}
        <p class="mail-muted" role="status">{t("loading")}</p>
    {:else if !list.items.length}
        <p class="mail-muted">{t("noAccounts")}</p>
    {/if}

    {#each list.items as account (account.id)}
        <details open>
            <summary>{account.address}</summary>
            <FolderPicker
                {client}
                account={account.id}
                revision={job.current?.revision}
                {selected}
                {t}
                choose={(folder) => void open(folder)}
            />
            {#if account.host}
                <Button variant="ghost" disabled={job.busy} onclick={() => job.start("sync", { account: account.id })}>
                    {t("sync")}
                </Button>
                {#if job.current?.kind === "sync" && job.current.accountId === account.id}
                    <p class="mail-muted" role="status">{t(jobLabel(job.current))}</p>
                {/if}
            {/if}
        </details>
    {/each}
    {#if job.rejected}<p class="mail-error" role="alert">{t("syncStartFailed")}</p>{/if}
    {#if list.next}<div>
            <Button variant="ghost" disabled={list.loading} onclick={list.more}>{t("moreAccounts")}</Button>
        </div>{/if}
    <div class="mail-flex">
        <Button variant="ghost" onclick={() => open(undefined, "add")}>+ {t("add")}</Button>
        <Button variant="ghost" onclick={() => open()}>{t("settings")}</Button>
    </div>
</nav>
