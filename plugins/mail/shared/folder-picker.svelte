<script lang="ts">
    import type { Folder, MailClient } from "./client";
    import { folderLabel, type Translate } from "./i18n";
    import { paged } from "@milo-platform/view/paged.svelte";
    import Button from "@milo-platform/extension-ui/ui/button.svelte";
    import Icon from "./sidebar-icon.svelte";
    import { folderIcon } from "./folder-icon";
    import ListView from "@milo-platform/view/list-view.svelte";
    import ListItem from "@milo-platform/view/list-item.svelte";

    let {
        client,
        account,
        revision,
        refreshVersion,
        selected,
        mobile = false,
        t,
        choose,
    }: {
        client: MailClient;
        account: string;
        revision?: number;
        refreshVersion?: number;
        selected?: Folder;
        mobile?: boolean;
        t: Translate;
        choose: (folder: Folder) => void;
    } = $props();

    const list = paged(
        async (after, signal) => {
            const { folders, next } = await client.folders(account, after, signal);
            return { items: folders, next };
        },
        "",
        (item: Folder) => item.id
    );
    let accountFolder = $derived(selected?.accountId === account ? selected : undefined);
    let options = $derived(
        accountFolder && !list.items.some(({ id }) => id === accountFolder?.id)
            ? [accountFolder, ...list.items]
            : list.items
    );

    $effect(() => {
        revision;
        refreshVersion;
        void list.refresh();
        return () => list.invalidate();
    });
    $effect(() => {
        const first = list.items[0];
        if (mobile && !accountFolder && first) choose(first);
    });
</script>

{#if list.loading && !list.loaded}
    <p class="mail-muted mail-chrome" role="status">{t("loading")}</p>
{:else if list.failed}
    <div class="mail-chrome mail-stack">
        <p class="mail-error" role="alert">{t("foldersFailed")}</p>
        <div><Button onclick={() => list.refresh()}>{t("retry")}</Button></div>
    </div>
{:else if list.loaded && !options.length}
    <p class="mail-muted mail-chrome">{t("noFolders")}</p>
{/if}

{#if mobile && options.length}
    <label class="mail-select-label">
        {t("folder")}
        <select
            value={accountFolder?.id ?? ""}
            onchange={(event) => {
                const folder = options.find(({ id }) => id === event.currentTarget.value);
                if (folder) choose(folder);
            }}
        >
            {#each options as folder (folder.id)}
                <option value={folder.id}>{folderLabel(t, folder)}{folder.unread ? ` (${folder.unread})` : ""}</option>
            {/each}
        </select>
    </label>
{:else if options.length}
    <ListView items={options} keyOf={(folder) => folder.id}>
        {#snippet row(folder)}
            <ListItem>
                <button
                    class="mail-folder"
                    data-selected={accountFolder?.id === folder.id || undefined}
                    aria-current={accountFolder?.id === folder.id ? "page" : undefined}
                    title={folder.unread ? `${folderLabel(t, folder)} · ${t("cachedUnread")}: ${folder.unread}` : folderLabel(t, folder)}
                    onclick={() => choose(folder)}
                >
                    <Icon name={folderIcon(folder)} />
                    <span class="mail-clip mail-folder-label">{folderLabel(t, folder)}</span>
                    {#if folder.unread}<span class="mail-unread-count" aria-label={`${t("cachedUnread")}: ${folder.unread}`}>{folder.unread}</span>{/if}
                </button>
            </ListItem>
        {/snippet}
    </ListView>
{/if}
{#if list.next}
    {#if mobile}
        <div><Button variant="ghost" disabled={list.loading} onclick={list.more}>{t("moreFolders")}</Button></div>
    {:else}
        <button class="mail-sidebar-link mail-sidebar-more-folders" type="button" disabled={list.loading} onclick={list.more}>{t("moreFolders")}</button>
    {/if}
{/if}
