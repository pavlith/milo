<script lang="ts">
    import type { Folder, MailClient } from "./client";
    import { folderLabel, type Translate } from "./i18n";
    import { paged } from "./pages.svelte";
    import Button from "./button.svelte";

    let {
        client,
        account,
        revision,
        selected,
        mobile = false,
        t,
        choose,
    }: {
        client: MailClient;
        account: string;
        revision?: number;
        selected?: Folder;
        mobile?: boolean;
        t: Translate;
        choose: (folder: Folder) => void;
    } = $props();

    const list = paged(
        async (after) => {
            const { folders, next } = await client.folders(account, after);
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
                <option value={folder.id}>{folderLabel(t, folder.name)}</option>
            {/each}
        </select>
    </label>
{:else if options.length}
    <ul>
        {#each options as folder (folder.id)}
            <li>
                <button
                    class="mail-folder mail-clip"
                    data-selected={accountFolder?.id === folder.id || undefined}
                    aria-current={accountFolder?.id === folder.id ? "page" : undefined}
                    title={folderLabel(t, folder.name)}
                    onclick={() => choose(folder)}
                >
                    {folderLabel(t, folder.name)}
                </button>
            </li>
        {/each}
    </ul>
{/if}
{#if list.next}
    <div><Button variant="ghost" disabled={list.loading} onclick={list.more}>{t("moreFolders")}</Button></div>
{/if}
