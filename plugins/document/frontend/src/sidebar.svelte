<script lang="ts">
    import { onMount, untrack } from "svelte";
    import { PrimarySidebar, SidebarMenu, NavigationItem, SidebarFeedback, SidebarSection, type SidebarControl } from "@milo-platform/ui/sidebar/navigation";
    import { Input } from "@milo-platform/ui/input";
    import { Button } from "@milo-platform/ui/button";
    import * as Dialog from "@milo-platform/ui/dialog";
    import ModalDialog from "@milo-platform/ui/modal-dialog";
    import { FormField, ModalForm } from "@milo-platform/ui/form-field";
    import { InlineStatus } from "@milo-platform/ui/inline-status";
    import { treeKeyboard } from "@milo-platform/view/tree";
    import { paged } from "@milo-platform/view/pagination";
    import FileText from "@lucide/svelte/icons/file-text";
    import FilePlus from "@lucide/svelte/icons/file-plus";
    import FolderPlus from "@lucide/svelte/icons/folder-plus";
    import Pencil from "@lucide/svelte/icons/pencil";
    import ArrowUp from "@lucide/svelte/icons/arrow-up";
    import Trash from "@lucide/svelte/icons/trash-2";
    import Refresh from "@lucide/svelte/icons/refresh-cw";
    import { translator, type Locale } from "./i18n";
    import type { DocumentClient, Summary, TreeEntry, TreeKind, Ref } from "./client";
    import type { CollectionClient } from "./collections";
    import CollectionNavigation from "./collection-navigation.svelte";
    import PageTree from "./page-tree.svelte";

    let { client, collections, locale, active, activeCollection, onDataChanged, onRefresh, onChanged }: {
        client: DocumentClient; collections: CollectionClient; locale: Locale; active?: string; activeCollection?: string;
        onDataChanged: (refresh: () => void) => () => void;
        onRefresh: (refresh: () => void | Promise<void>) => () => void;
        onChanged: () => void;
    } = $props();
    let t = $derived(translator(locale));
    let search = $state("");
    let applied = $state("");
    const results = paged((after, signal) => client.list(applied, after, signal), "", (item: Summary) => item.id);
    let version = $state(0);
    let expanded = $state.raw<ReadonlySet<string>>(new Set());
    let reveal = $state.raw<readonly string[]>([]);
    let selected = $state("");
    let treeOpen = $state(true);
    let failed = $state(false);
    let busy = $state(false);
    let formOpen = $state(false);
    let operation = $state<TreeKind | "rename" | "delete">("page");
    let parent = $state("");
    let target = $state.raw<TreeEntry>();
    let title = $state("");
    let formFailed = $state(false);
    const validTitle = $derived(!!title.trim() && new TextEncoder().encode(title.trim()).length <= 220 && !/[\x00-\x1f\x7f-\x9f]/.test(title));
    const formTitle = $derived(t(operation === "page" ? "new" : operation === "folder" ? "treeNewFolder" : operation === "rename" ? "rename" : "treeDeleteFolder"));

    function toggle(id: string) {
        const next = new Set(expanded);
        if (!next.delete(id)) next.add(id);
        expanded = next;
    }
    function refresh() {
        version++;
        if (applied) void results.refresh();
    }
    function find(event: SubmitEvent) {
        event.preventDefault();
        results.invalidate(true);
        applied = search.trim();
        if (applied) void results.refresh();
    }
    async function open(id: string) {
        failed = false;
        try { await client.open(id); } catch { failed = true; }
    }
    function select(entry: TreeEntry) {
        selected = entry.id;
        if (entry.kind === "folder") toggle(entry.id);
        else void open(entry.id);
    }
    async function revealEntry(id: string, signal?: AbortSignal) {
        const path = await client.treePath(id, signal);
        if (signal?.aborted || !path.length) return;
        reveal = path;
        expanded = new Set([...expanded, ...path.slice(0, -1)]);
        treeOpen = true;
    }
    $effect(() => {
        const id = active;
        if (!id || id.startsWith("new:")) return;
        const request = new AbortController();
        untrack(() => { void revealEntry(id, request.signal).catch(() => {}); });
        return () => request.abort();
    });
    function begin(kind: TreeKind | "rename" | "delete", container = "", entry?: TreeEntry) {
        if (busy) return;
        operation = kind;
        parent = container;
        target = entry;
        title = kind === "rename" ? entry?.title ?? "" : "";
        formFailed = false;
        formOpen = true;
    }
    async function submit(event: SubmitEvent) {
        event.preventDefault();
        if (busy || (operation !== "delete" && !validTitle)) return;
        busy = true;
        formFailed = false;
        let created: string | undefined;
        try {
            if (operation === "rename" && target) await client.renameFolder(target, title.trim());
            else if (operation === "delete" && target) {
                await client.deleteFolder(target);
                if (selected === target.id) selected = "";
            } else if (operation === "page" || operation === "folder") {
                created = await client.createTreeEntry(operation, parent, title.trim());
            }
            formOpen = false;
            if (created) {
                selected = created;
                if (parent) expanded = new Set([...expanded, parent]);
                treeOpen = true;
                applied = "";
                search = "";
            }
            refresh();
            try { onChanged(); } catch { failed = true; }
            if (created) {
                try { await revealEntry(created); } catch { failed = true; }
                if (operation === "page") await open(created);
            }
        } catch { formFailed = true; }
        finally { busy = false; }
    }
    async function move(entry: Ref, destination: string) {
        if (busy || entry.id === destination) return;
        busy = true;
        failed = false;
        try {
            await client.moveTreeEntry(entry, destination);
            onChanged();
            refresh();
            await revealEntry(entry.id);
        } catch { failed = true; refresh(); }
        finally { busy = false; }
    }
    function actions(entry: TreeEntry): SidebarControl[] {
        return [
            { id: "page", label: t("new"), icon: FilePlus, disabled: busy, run: () => begin("page", entry.id) },
            { id: "folder", label: t("treeNewFolder"), icon: FolderPlus, disabled: busy, run: () => begin("folder", entry.id) },
            ...(entry.parent ? [{ id: "root", label: t("treeMoveRoot"), icon: ArrowUp, disabled: busy, run: () => void move(entry, "") }] : []),
            ...(entry.kind === "folder" ? [
                { id: "rename", label: t("rename"), icon: Pencil, shortcut: "F2" as const, disabled: busy, run: () => begin("rename", "", entry) },
                { id: "delete", label: t("treeDeleteFolder"), icon: Trash, shortcut: "Delete" as const, destructive: true, disabled: busy || entry.hasChildren, run: () => begin("delete", "", entry) },
            ] : []),
        ];
    }
    const rootActions = $derived<SidebarControl[]>([
        { id: "page", label: t("new"), icon: FilePlus, disabled: busy, run: () => begin("page") },
        { id: "folder", label: t("treeNewFolder"), icon: FolderPlus, disabled: busy, run: () => begin("folder") },
        { id: "refresh", label: t("treeRefresh"), icon: Refresh, run: refresh },
    ]);
    onMount(() => {
        const release = onDataChanged(refresh);
        const stop = onRefresh(refresh);
        return () => { results.invalidate(); release(); stop(); };
    });
</script>

<PrimarySidebar standalone aria-label={t("title")} aria-busy={busy}>
    <form class="search" onsubmit={find}>
        <Input aria-label={t("search")} placeholder={t("search")} bind:value={search} maxlength={192} />
        <Button size="sm" type="submit">{t("find")}</Button>
        {#if applied}<Button size="sm" variant="ghost" onclick={() => { search = ""; applied = ""; results.invalidate(true); }}>{t("clear")}</Button>{/if}
    </form>
    {#if applied}
        <SidebarMenu>
            {#each results.items as item (item.id)}
                <li><NavigationItem label={item.title} selected={active === item.id} onclick={() => open(item.id)}>
                    {#snippet icon()}<FileText aria-hidden="true" />{/snippet}
                </NavigationItem></li>
            {/each}
        </SidebarMenu>
        {#if results.failed}<SidebarFeedback state="error" message={t("failed")} retry={results.retry} retryLabel={t("retry")} />
        {:else if results.loading}<SidebarFeedback state="loading" message={t("loading")} />
        {:else if results.next}<SidebarFeedback state="more" message={t("more")} more={results.more} />
        {:else if !results.items.length}<SidebarFeedback state="empty" message={t("empty")} />{/if}
    {:else}
        <SidebarSection label={t("title")} expanded={treeOpen} toggle={() => { treeOpen = !treeOpen; }}
            actionItems={rootActions} actionPolicy="always" contextMenu />
        {#if treeOpen}
            <div use:treeKeyboard={false}>
                <PageTree {client} {locale} parent="" {active} {selected} {expanded} {reveal} {version} {toggle} {select} {actions} {move} />
            </div>
        {/if}
    {/if}
    {#if failed}<SidebarFeedback state="error" message={t("treeFailed")} retry={() => { failed = false; refresh(); }} retryLabel={t("retry")} />{/if}
    <CollectionNavigation client={collections} {locale} active={activeCollection} {onDataChanged} {onRefresh} />
</PrimarySidebar>

<Dialog.Root bind:open={formOpen}>
    <ModalDialog title={formTitle} closeLabel={t("cancel")} requestClose={() => { if (!busy) formOpen = false; }}
        onEscapeKeydown={event => { if (busy) event.preventDefault(); }} onInteractOutside={event => { if (busy) event.preventDefault(); }}>
        {#snippet feedback()}
            {#if formFailed}<InlineStatus tone="error" message={t("treeFailed")} />{/if}
        {/snippet}
        <ModalForm feedback={formFailed ? feedback : undefined} submit={submit} cancel={() => { if (!busy) formOpen = false; }}
            saveLabel={formTitle} cancelLabel={t("cancel")} disabled={busy || (operation !== "delete" && !validTitle)} {busy}>
            <div class="p-3">
                {#if operation === "delete"}
                    <p class="text-sm">{t("treeDeleteConfirm", target?.title ?? "")}</p>
                {:else}
                    <FormField label={t(operation === "page" ? "documentTitle" : "treeFolderName")} required disabled={busy}>
                        {#snippet children(field)}<Input {...field} bind:value={title} maxlength={220} />{/snippet}
                    </FormField>
                {/if}
            </div>
        </ModalForm>
    </ModalDialog>
</Dialog.Root>

<style>
    .search { display: flex; gap: var(--milo-space-2); padding: var(--milo-space-2); min-width: 0; }
</style>
