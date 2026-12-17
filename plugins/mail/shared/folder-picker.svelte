<script lang="ts">
    import { FormField } from "@milo-platform/ui/form-field";
    import { NavigationItem, SidebarMenu, SidebarFeedback } from "@milo-platform/ui/sidebar/navigation";
    import { PageStatus } from "@milo-platform/view/page-status";
    import { Select } from "@milo-platform/ui/select";
    import type { Folder, MailClient } from "./client";
    import { folderLabel, type Translate } from "./i18n";
    import { paged } from "@milo-platform/view/pagination";
    import { Button } from "@milo-platform/ui/button";
    import FolderIcon from "@lucide/svelte/icons/folder";
    import InboxIcon from "@lucide/svelte/icons/inbox";
    import SentIcon from "@lucide/svelte/icons/send";
    import TrashIcon from "@lucide/svelte/icons/trash-2";
    import { folderIcon } from "./folder-icon";
    import FolderManager from "./folder-manager.svelte";

    const icons = { folder: FolderIcon, inbox: InboxIcon, sent: SentIcon, trash: TrashIcon };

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
    let managing = $state(false);
    let accountFolder = $derived(selected?.accountId === account ? (list.items.find(item => item.id === selected?.id) ?? selected) : undefined);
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

<PageStatus page={{ loaded: list.loaded, failed: list.failed, loading: list.loading, operation: list.operation, items: options }}
    loading={t("loading")} failed={t("foldersFailed")} empty={t("noFolders")} class={mobile ? "mail-chrome" : "sidebar-feedback"}>
    {#snippet retry()}<Button variant="outline" size={mobile ? "default" : "xs"} onclick={list.retry}>{t("retry")}</Button>{/snippet}
</PageStatus>

{#if mobile && options.length}
    <FormField label={t("folder")}>
        {#snippet children(control)}<Select {...control}
            value={accountFolder?.id ?? ""}
            onchange={(event) => {
                const folder = options.find(({ id }) => id === event.currentTarget.value);
                if (folder) choose(folder);
            }}
        >
            {#each options as folder (folder.id)}
                <option value={folder.id}>{folderLabel(t, folder)}{folder.unread ? ` (${folder.unread})` : ""}</option>
            {/each}
        </Select>{/snippet}
    </FormField>
{:else if options.length}
    <SidebarMenu>
        {#each options as folder (folder.id)}
            {@const Icon = icons[folderIcon(folder)]}
            <li>
                <NavigationItem label={folderLabel(t, folder)} selected={accountFolder?.id === folder.id}
                    count={folder.unread || undefined} countLabel={t("cachedUnread") + ": " + folder.unread} onclick={() => choose(folder)}>
                    {#snippet icon()}<Icon aria-hidden="true" />{/snippet}
                </NavigationItem>
            </li>
        {/each}
    </SidebarMenu>
{/if}
{#if list.next}
    {#if mobile}
        <div><Button variant="ghost" disabled={list.loading} onclick={list.more}>{t("moreFolders")}</Button></div>
    {:else}
        <SidebarFeedback state="more" message={t("moreFolders")} disabled={list.loading} more={list.more} />
    {/if}
{/if}

{#if list.items.some(folder => folder.remote)}
    <div class={mobile ? "mail-chrome mail-stack" : "sidebar-feedback"}>
        <Button variant="ghost" size={mobile ? "default" : "xs"} aria-expanded={managing} onclick={() => managing = !managing}>{t("manageFolders")}</Button>
        {#if managing}
            <FolderManager {client} {account} {t} folders={list.items} onChanged={() => void list.refresh()} />
        {/if}
    </div>
{/if}
