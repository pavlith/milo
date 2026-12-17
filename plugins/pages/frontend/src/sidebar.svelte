<script lang="ts">
    import { onMount, untrack } from "svelte";
    import { PrimarySidebar, SidebarFeedback, type SidebarControl } from "@milo-platform/ui/sidebar/navigation";
    import { Input } from "@milo-platform/ui/input";
    import * as Dialog from "@milo-platform/ui/dialog";
    import ModalDialog from "@milo-platform/ui/modal-dialog";
    import { FormField, ModalForm } from "@milo-platform/ui/form-field";
    import { InlineStatus } from "@milo-platform/ui/inline-status";
    import { treeKeyboard } from "@milo-platform/view/tree";
    import FilePlus from "@lucide/svelte/icons/file-plus";
    import FolderPlus from "@lucide/svelte/icons/folder-plus";
    import Pencil from "@lucide/svelte/icons/pencil";
    import ArrowUp from "@lucide/svelte/icons/arrow-up";
    import Trash from "@lucide/svelte/icons/trash-2";
    import { translator, type Locale } from "./i18n";
    import { validTreeTitle, type DocumentClient, type TreeEntry, type TreeKind, type Ref, type PageShortcut } from "./client";
    import PageTree from "./page-tree.svelte";

    let { client, locale, active, onDataChanged, onRefresh, onChanged }: {
        client: DocumentClient; locale: Locale; active?: string;
        onDataChanged: (refresh: () => void) => () => void;
        onRefresh: (refresh: () => void | Promise<void>) => () => void;
        onChanged: () => void;
    } = $props();
    let t = $derived(translator(locale));
    let version = $state(0);
    let shortcuts = $state.raw<{ favorite: PageShortcut[]; recent: PageShortcut[]; draft: PageShortcut[] }>({favorite:[],recent:[],draft:[]});
    const shortcutKinds = ["favorite","recent","draft"] as const;
    $effect(() => {
        void version;
        const request = new AbortController();
        void Promise.all(shortcutKinds.map(kind => client.pageShortcuts(kind, request.signal))).then(([favorite,recent,draft]) => {
            if (!request.signal.aborted) shortcuts = {favorite,recent,draft};
        }).catch(() => { if (!request.signal.aborted) failed = true; });
        return () => request.abort();
    });
    let expanded = $state.raw<ReadonlySet<string>>(new Set());
    let reveal = $state.raw<readonly string[]>([]);
    let selected = $state("");
    let failed = $state(false);
    let busy = $state(false);
    let formOpen = $state(false);
    let operation = $state<TreeKind | "rename" | "delete">("page");
    let parent = $state("");
    let target = $state.raw<TreeEntry>();
    let title = $state("");
    let formFailed = $state(false);
    const validTitle = $derived(validTreeTitle(title));
    const formTitle = $derived(t(operation === "page" ? "new" : operation === "folder" ? "treeNewFolder" : operation === "rename" ? "rename" : "treeDeleteFolder"));

    function toggle(id: string) {
        const next = new Set(expanded);
        if (!next.delete(id)) next.add(id);
        expanded = next;
    }
    function refresh() {
        version++;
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
    onMount(() => {
        const release = onDataChanged(refresh);
        const stop = onRefresh(refresh);
        return () => { release(); stop(); };
    });
</script>

<PrimarySidebar standalone aria-label={t("title")} aria-busy={busy}>
    {#each shortcutKinds as kind}
        {#if shortcuts[kind].length}
            <details open={kind !== "recent"}>
                <summary class="shortcut-title">{t(kind === "favorite" ? "pageFavorites" : kind === "recent" ? "pageRecent" : "pageDrafts")}</summary>
                {#each shortcuts[kind] as item (item.id)}
                    <button class="shortcut-item" class:active={active === item.id} onclick={() => void open(kind === "draft" ? "new:" + item.id : item.id)}>{#if item.icon}<span aria-hidden="true">{item.icon} </span>{/if}{item.title || t("untitled")}</button>
                {/each}
            </details>
        {/if}
    {/each}
    <div use:treeKeyboard={false}>
        <PageTree {client} {locale} parent="" {active} {selected} {expanded} {reveal} {version} {toggle} {select} {actions} {move} />
    </div>
    {#if failed}<SidebarFeedback state="error" message={t("treeFailed")} retry={() => { failed = false; refresh(); }} retryLabel={t("retry")} />{/if}
</PrimarySidebar>

{#snippet feedback()}
    {#if formFailed}<InlineStatus tone="error" message={t("treeFailed")} />{/if}
{/snippet}

<Dialog.Root bind:open={formOpen}>
    <ModalDialog title={formTitle} closeLabel={t("cancel")} requestClose={() => { if (!busy) formOpen = false; }}
        onEscapeKeydown={event => { if (busy) event.preventDefault(); }} onInteractOutside={event => { if (busy) event.preventDefault(); }}>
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
    .shortcut-title { padding: var(--milo-space-2); color: var(--muted-foreground); font-size: .8rem; cursor: pointer; }
    .shortcut-item { display: block; width: 100%; padding: var(--milo-space-1) var(--milo-space-3); text-align: start; overflow-wrap: anywhere; border-radius: var(--radius); }
    .shortcut-item:hover, .shortcut-item.active { background: var(--accent); }
</style>
