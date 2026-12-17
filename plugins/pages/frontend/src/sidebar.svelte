<script lang="ts">
    import { onMount, tick, untrack } from "svelte";
    import { PrimarySidebar, NavigationItem, SidebarSection, SidebarMenu, SidebarIconAction, SidebarFeedback, type SidebarControl } from "@milo-platform/ui/sidebar/navigation";
    import { Input } from "@milo-platform/ui/input";
    import * as Dialog from "@milo-platform/ui/dialog";
    import ModalDialog from "@milo-platform/ui/modal-dialog";
    import { FormField, ModalForm } from "@milo-platform/ui/form-field";
    import { InlineStatus } from "@milo-platform/ui/inline-status";
    import { treeKeyboard } from "@milo-platform/view/tree";
    import { createSidebarScroll, readSidebarState, sidebarStateJSON } from "@milo-platform/view/layout";
    import FileText from "@lucide/svelte/icons/file-text";
    import Star from "@lucide/svelte/icons/star";
    import Plus from "@lucide/svelte/icons/plus";
    import FolderPlus from "@lucide/svelte/icons/folder-plus";
    import Pencil from "@lucide/svelte/icons/pencil";
    import ArrowUp from "@lucide/svelte/icons/arrow-up";
    import Trash from "@lucide/svelte/icons/trash-2";
    import { translator, type Locale } from "./i18n";
    import { validTreeTitle, type DocumentClient, type TreeEntry, type Ref, type PageShortcut } from "./client";
    import PageTree from "./page-tree.svelte";

    let { client, locale, active, onDataChanged, onRefresh, onChanged, presentation }: {
        client: DocumentClient; locale: Locale; active?: string;
        onDataChanged: (refresh: () => void) => () => void;
        onRefresh: (refresh: () => void | Promise<void>) => () => void;
        onChanged: () => void;
        presentation: { initial?: string; save: (state: string) => void };
    } = $props();
    let t = $derived(translator(locale));
    const saved = untrack(() => readSidebarState(presentation.initial, { expanded: ["section:favorite", "section:draft", "section:pages"] }));
    const sidebarScroll = createSidebarScroll(saved.scrollTop);
    let scroller = $state<HTMLElement | null>(null);
    let scroll = $state(saved.scrollTop);
    let treeReady = $state(false);
    let shortcutsReady = $state(false);
    let version = $state(0);
    let shortcuts = $state.raw<{ favorite: PageShortcut[]; recent: PageShortcut[]; draft: PageShortcut[] }>({favorite:[],recent:[],draft:[]});
    const shortcutKinds = ["favorite","recent","draft"] as const;
    $effect(() => {
        void version;
        const request = new AbortController();
        void Promise.all(shortcutKinds.map(kind => client.pageShortcuts(kind, request.signal))).then(([favorite,recent,draft]) => {
            if (!request.signal.aborted) shortcuts = {favorite,recent,draft};
        }).catch(() => { if (!request.signal.aborted) failed = true; }).finally(() => {
            if (!request.signal.aborted) shortcutsReady = true;
        });
        return () => request.abort();
    });
    let expanded = $state.raw<ReadonlySet<string>>(new Set(saved.expanded.filter(id => !id.startsWith("section:"))));
    let sections = $state.raw<ReadonlySet<string>>(new Set(saved.expanded.filter(id => id.startsWith("section:"))));
    let reveal = $state.raw<readonly string[]>([]);
    let selected = $state(saved.selected ?? "");
    let failed = $state(false);
    let busy = $state(false);
    let formOpen = $state(false);
    let operation = $state<"folder" | "rename" | "delete">("folder");
    let parent = $state("");
    let target = $state.raw<TreeEntry>();
    let title = $state("");
    let formFailed = $state(false);
    const validTitle = $derived(validTreeTitle(title));
    const formTitle = $derived(t(operation === "folder" ? "treeNewFolder" : operation === "rename" ? "rename" : "treeDeleteFolder"));

    $effect(() => {
        presentation.save(sidebarStateJSON({ selected: active ?? selected, expanded: [...expanded, ...sections], scrollTop: scroll }));
    });
    $effect(() => {
        if (shortcutsReady && (treeReady || !sections.has("section:pages"))) {
            void tick().then(() => sidebarScroll.restore(scroller));
        }
    });
    function toggleSection(id: string) {
        const next = new Set(sections);
        if (!next.delete(id)) next.add(id);
        sections = next;
    }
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
        if (!sections.has("section:pages")) sections = new Set([...sections, "section:pages"]);
        expanded = new Set([...expanded, ...path.slice(0, -1)]);
    }
    $effect(() => {
        const id = active;
        if (!id || id.startsWith("new:")) return;
        const request = new AbortController();
        untrack(() => { void revealEntry(id, request.signal).catch(() => {}); });
        return () => request.abort();
    });
    function begin(kind: "folder" | "rename" | "delete", container = "", entry?: TreeEntry) {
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
            } else if (operation === "folder") {
                created = await client.createTreeEntry("folder", parent, title.trim());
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
    async function createPage(container: string) {
        if (busy) return;
        busy = true;
        failed = false;
        try {
            const created = await client.createTreeEntry("page", container, t("untitled"));
            selected = created;
            if (container) expanded = new Set([...expanded, container]);
            sections = new Set([...sections, "section:pages"]);
            refresh();
            onChanged();
            await revealEntry(created);
            await open(created);
        } catch { failed = true; refresh(); }
        finally { busy = false; }
    }
    async function setFavorite(id: string, favorite: boolean) {
        if (busy) return;
        busy = true;
        failed = false;
        try {
            const context = await client.pageContext(id);
            if (!context) throw Error("Page unavailable");
            if (context.options.favorite !== favorite) {
                await client.setPageOptions(id, { ...context.options, favorite });
                refresh();
                onChanged();
            }
            if (favorite) sections = new Set([...sections, "section:favorite"]);
        } catch { failed = true; refresh(); }
        finally { busy = false; }
    }
    function favoriteAction(id: string, favorite: boolean): SidebarControl {
        return { id: "favorite", label: t(favorite ? "pageFavorite" : "pageUnfavorite"), icon: Star,
            disabled: busy, run: () => void setFavorite(id, favorite) };
    }
    function addChild(entry: TreeEntry): SidebarControl {
        return { id: "page", label: t("pageNewChild"), icon: Plus, visibility: "hover-focus", disabled: busy, run: () => void createPage(entry.id) };
    }
    function getActions(entry: TreeEntry): SidebarControl[] {
        return [
            addChild(entry),
            ...(entry.kind === "page" ? [favoriteAction(entry.id, !shortcuts.favorite.some(item => item.id === entry.id))] : []),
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

<PrimarySidebar standalone aria-label={t("title")} aria-busy={busy} bind:ref={scroller}
    onscroll={(event) => { scroll = sidebarScroll.capture(event.currentTarget) ?? scroll; }}>
    {#each shortcutKinds as kind (kind)}
        {@const section = "section:" + kind}
        {#if shortcuts[kind].length}
            <SidebarSection label={t(kind === "favorite" ? "pageFavorites" : kind === "recent" ? "pageRecent" : "pageDrafts")}
                expanded={sections.has(section)} toggle={() => toggleSection(section)}>
                {#snippet children()}
                    <SidebarMenu>
                        {#each shortcuts[kind] as item (item.id)}
                            {@const resource = kind === "draft" ? "new:" + item.id : item.id}
                            <li>
                                <NavigationItem label={item.title || t("untitled")} selected={active === resource}
                                    actionItems={kind === "favorite" ? [favoriteAction(item.id, false)] : []}
                                    actionPolicy="overflow" overflowVisibility="hover-focus" contextMenu={kind === "favorite"}
                                    onclick={() => void open(resource)}>
                                    {#snippet icon()}{#if item.icon}<span aria-hidden="true">{item.icon}</span>{:else}<FileText aria-hidden="true" />{/if}{/snippet}
                                </NavigationItem>
                            </li>
                        {/each}
                    </SidebarMenu>
                {/snippet}
            </SidebarSection>
        {/if}
    {/each}
    <SidebarSection label={t("treePages")} expanded={sections.has("section:pages")}
        toggle={() => toggleSection("section:pages")} contextMenu
        actionItems={[{ id: "folder", label: t("treeNewFolder"), icon: FolderPlus, disabled: busy, run: () => begin("folder") }]}
        actionPolicy="overflow" overflowVisibility="hover-focus">
        {#snippet actions()}
            <SidebarIconAction action={{ id: "new", label: t("new"), icon: Plus, visibility: "hover-focus", disabled: busy, run: () => void createPage("") }} />
        {/snippet}
        {#snippet children()}
            <div use:treeKeyboard={false}>
                <PageTree {client} {locale} parent="" {active} {selected} {expanded} {reveal} {version} {toggle} {select} {getActions} {addChild} {move}
                    onReady={() => { treeReady = true; }} />
            </div>
        {/snippet}
    </SidebarSection>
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
                    <FormField label={t("treeFolderName")} required disabled={busy}>
                        {#snippet children(field)}<Input {...field} bind:value={title} maxlength={220} />{/snippet}
                    </FormField>
                {/if}
            </div>
        </ModalForm>
    </ModalDialog>
</Dialog.Root>

