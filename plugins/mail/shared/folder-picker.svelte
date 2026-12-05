<script lang="ts">
    import { FormField } from "@milo-platform/ui/form-field";
    import { NavigationItem } from "@milo-platform/ui/sidebar/navigation";
    import { PageStatus } from "@milo-platform/view/page-status";
    import { Select } from "@milo-platform/ui/select";
    import type { Folder, MailClient } from "./client";
    import { folderLabel, type Translate } from "./i18n";
    import { paged } from "@milo-platform/view/pagination";
    import { Button } from "@milo-platform/ui/button";
    import Icon from "./sidebar-icon.svelte";
    import { folderIcon } from "./folder-icon";
    import { ListView, ListItem } from "@milo-platform/view/list";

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

<PageStatus page={{ loaded: list.loaded, failed: list.failed, loading: list.loading, operation: list.operation, items: options }}
    loading={t("loading")} failed={t("foldersFailed")} empty={t("noFolders")} class="mail-chrome">
    {#snippet retry()}<Button variant="outline" onclick={list.retry}>{t("retry")}</Button>{/snippet}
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
    <ListView items={options} keyOf={(folder) => folder.id}>
        {#snippet row(folder)}
            <ListItem>
                <NavigationItem label={folderLabel(t, folder)} selected={accountFolder?.id === folder.id}
                    count={folder.unread || undefined} countLabel={t("cachedUnread") + ": " + folder.unread} onclick={() => choose(folder)}>
                    {#snippet icon()}<Icon name={folderIcon(folder)} />{/snippet}
                </NavigationItem>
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
