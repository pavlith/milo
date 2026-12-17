<script lang="ts">
    import { onMount, tick, untrack } from "svelte";
    import {
        PrimarySidebar,
        NavigationItem,
        SidebarSection,
        SidebarMenu,
        SidebarIconAction,
        SidebarFeedback,
        SidebarTray,
        type SidebarControl,
    } from "@milo-platform/ui/sidebar/navigation";
    import { Input } from "@milo-platform/ui/input";
    import * as Dialog from "@milo-platform/ui/dialog";
    import ModalDialog from "@milo-platform/ui/modal-dialog";
    import { FormField, ModalForm } from "@milo-platform/ui/form-field";
    import { InlineStatus } from "@milo-platform/ui/inline-status";
    import { ConfirmDialog } from "@milo-platform/ui/confirm-dialog";
    import { ResourcePicker } from "@milo-platform/view/resources";
    import { paged } from "@milo-platform/view/pagination";
    import {
        treeKeyboard,
        TreeDropIndicator,
        treeDragType,
        readTreeDrag,
        writeTreeDrag,
    } from "@milo-platform/view/tree";
    import { createSidebarScroll, readSidebarState, sidebarStateJSON } from "@milo-platform/view/layout";
    import {
        FileText,
        Star,
        Plus,
        FolderPlus,
        Pencil,
        Trash2,
        Copy,
        Link,
        Network,
        Columns2,
        CornerUpRight,
        RotateCcw,
    } from "@lucide/svelte";
    import { translator, type Locale } from "./i18n";
    import {
        validTreeTitle,
        owner,
        type DocumentClient,
        type TreeEntry,
        type Ref,
        type PageShortcut,
        type TrashEntry,
    } from "./client";
    import { pageResourceAddress } from "./record-page-navigation";
    import { navigationReveal } from "./navigation-state";
    import { pageActions } from "./page-actions";
    import PageTree from "./page-tree.svelte";
    let {
        client,
        locale,
        active,
        onDataChanged,
        onRefresh,
        onChanged,
        presentation,
    }: {
        client: DocumentClient;
        locale: Locale;
        active?: string;
        onDataChanged: (refresh: () => void) => () => void;
        onRefresh: (refresh: () => void | Promise<void>) => () => void;
        onChanged: () => void;
        presentation: { initial?: string; save: (state: string) => void };
    } = $props();
    let t = $derived(translator(locale));
    const saved = untrack(() =>
        readSidebarState(presentation.initial, { expanded: ["section:favorite", "section:pages"] })
    );
    const sidebarScroll = createSidebarScroll(saved.scrollTop);
    const revealSelection = untrack(() => navigationReveal(saved.selected, presentation.initial !== undefined));
    let scroller = $state<HTMLElement | null>(null),
        scroll = $state(saved.scrollTop);
    let expanded = $state.raw<ReadonlySet<string>>(new Set(saved.expanded.filter((id) => /^[a-f0-9]{32}$/.test(id))));
    let sections = $state.raw<ReadonlySet<string>>(new Set(saved.expanded.filter((id) => id.startsWith("section:"))));
    let selected = $state(saved.selected ?? ""),
        version = $state(0),
        busy = $state(false),
        failed = $state(false);
    let reveal = $state.raw<readonly string[]>([]),
        restorePaths = $state.raw<readonly string[][]>([]);
    let counts = $state.raw<Record<string, number>>({ ...saved.pages }),
        loadingBranches = $state.raw<ReadonlySet<string>>(new Set(saved.expanded.includes("section:pages") ? [""] : []));
    let restoreReady = $state(false),
        treeReady = $state(false),
        shortcutsReady = $state(false);
    let recent = $state.raw<PageShortcut[]>([]),
        drafts = $state.raw<PageShortcut[]>([]);
    const favorites = paged(
        (after, signal) => client.favoriteList(after, signal),
        "",
        (item: PageShortcut) => item.id
    );
    const trash = paged(
        (after, signal) => client.trashList(after, signal),
        "",
        (item: TrashEntry) => item.id
    );
    let trashOpen = $state(saved.expanded.includes("section:trash")),
        favoriteDrop = $state<string>(),
        rootDrop = $state(false);
    let trashHeight = $state(saved.trayHeight ?? 240);
    let renaming = $state<string>(),
        target = $state.raw<TreeEntry>();
    let formOpen = $state(false),
        folderParent = $state(""),
        folderTitle = $state(""),
        formFailed = $state(false);
    let moveTarget = $state.raw<TreeEntry>(),
        trashTarget = $state.raw<TreeEntry>(),
        purgeTarget = $state.raw<TrashEntry>();
    let confirmTrash: ConfirmDialog, confirmPurge: ConfirmDialog;
    function refresh() {
        version++;
    }
    function changed() {
        refresh();
        onChanged();
    }
    const actions = untrack(() => pageActions(client, changed));
    $effect(() => {
        version;
        const scope = new AbortController();
        const showTrash = trashOpen;
        untrack(() => {
            favorites.invalidate(true);
            void favorites.refresh();
            if (showTrash) {
                trash.invalidate(true);
                void trash.refresh();
            }
        });
        void Promise.all([client.pageShortcuts("recent", scope.signal), client.pageShortcuts("draft", scope.signal)])
            .then(([r, d]) => {
                if (!scope.signal.aborted) {
                    recent = r;
                    drafts = d;
                }
            })
            .catch(() => {
                if (!scope.signal.aborted) failed = true;
            })
            .finally(() => {
                if (!scope.signal.aborted) shortcutsReady = true;
            });
        return () => scope.abort();
    });
    $effect(() => {
        if (
            sections.has("section:favorite") &&
            favorites.loaded &&
            !favorites.loading &&
            !favorites.failed &&
            favorites.next &&
            favorites.items.length < (counts.favorites ?? 0)
        )
            untrack(() => void favorites.more());
        if (favorites.loaded) untrack(() => onCount("favorites", favorites.items.length));
    });
    $effect(() =>
        presentation.save(
            sidebarStateJSON({
                selected: active ?? selected,
                expanded: [...expanded, ...sections],
                scrollTop: scroll,
                pages: counts,
                trayHeight: trashHeight,
            })
        )
    );
    function onProgress(id: string, loading: boolean) {
        const next = new Set(loadingBranches);
        if (loading) next.add(id);
        else next.delete(id);
        if (next.size !== loadingBranches.size || next.has(id) !== loadingBranches.has(id)) loadingBranches = next;
    }
    function onCount(id: string, count: number) {
        const desired = Math.min(768, Math.max(counts[id] ?? 0, count));
        if (counts[id] !== desired) counts = { ...counts, [id]: desired };
    }
    $effect(() => {
        if (
            restoreReady &&
            shortcutsReady &&
            (!sections.has("section:favorite") ||
                (favorites.loaded &&
                    !favorites.loading &&
                    (favorites.items.length >= (counts.favorites ?? 0) || !favorites.next))) &&
            !loadingBranches.size &&
            (treeReady || !sections.has("section:pages"))
        ) {
            void tick()
                .then(() => tick())
                .then(() => {
                    if (!loadingBranches.size) sidebarScroll.restore(scroller);
                });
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
    async function run(task: () => void | Promise<void>) {
        if (busy) return;
        busy = true;
        failed = false;
        try {
            await task();
        } catch {
            failed = true;
            refresh();
        } finally {
            busy = false;
        }
    }
    async function open(id: string) {
        await run(() => client.open(id));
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
        sections = new Set([...sections, "section:pages"]);
        expanded = new Set([...expanded, ...path.slice(0, -1)]);
    }
    $effect(() => {
        const id = active ?? selected;
        if (!id || id.startsWith("new:")) return;
        const scope = new AbortController();
        const openBranch = revealSelection(id);
        untrack(() => {
            void (openBranch ? revealEntry(id, scope.signal) : client.treePath(id,scope.signal).then(path => {
                if(!scope.signal.aborted)reveal=path;
            })).catch(() => {});
        });
        return () => scope.abort();
    });
    onMount(() => {
        const scope = new AbortController();
        void Promise.allSettled([...expanded].map((id) => client.treePath(id, scope.signal)))
            .then((results) => {
                if (!scope.signal.aborted)
                    restorePaths = results.flatMap((result) => (result.status === "fulfilled" ? [result.value] : []));
            })
            .catch(() => {})
            .finally(() => {
                if (!scope.signal.aborted) restoreReady = true;
            });
        const data = onDataChanged(refresh),
            stop = onRefresh(refresh);
        return () => {
            scope.abort();
            data();
            stop();
            favorites.invalidate();
            trash.invalidate();
        };
    });
    async function move(entry: Ref, parent: string, placement = {}) {
        await run(async () => {
            await client.moveTreeEntry(entry, parent, placement);
            changed();
            await revealEntry(entry.id);
        });
    }
    async function createPage(parent: string) {
        await run(async () => {
            const id = await actions.create(parent, t("untitled"));
            if (id) {
                selected = id;
                await revealEntry(id);
            }
        });
    }
    function folder(parent = "") {
        folderParent = parent;
        folderTitle = "";
        formFailed = false;
        formOpen = true;
    }
    async function submit(event: SubmitEvent) {
        event.preventDefault();
        if (busy || !validTreeTitle(folderTitle)) return;
        busy = true;
        formFailed = false;
        try {
            const id = await actions.folder(folderParent, folderTitle.trim());
            formOpen = false;
            selected = id;
            await revealEntry(id);
        } catch {
            formFailed = true;
        } finally {
            busy = false;
        }
    }
    function focusRow(id: string) {
        void tick().then(() => scroller?.querySelector<HTMLElement>(`[data-page-id="${id}"]`)?.focus());
    }
    function cancelRename() {
        const id = renaming;
        renaming = undefined;
        if (id) focusRow(id);
    }
    async function rename(entry: TreeEntry, title: string) {
        if (busy) throw Error("Busy");
        busy = true;
        try {
            await actions.rename(entry, title.trim());
            renaming = undefined;
            focusRow(entry.id);
        } finally {
            busy = false;
        }
    }
    async function startRename(entry: TreeEntry) {
        await revealEntry(entry.id);
        renaming = entry.id;
    }
    function addChild(entry: TreeEntry): SidebarControl {
        return {
            id: "page",
            label: t("pageNewChild"),
            icon: Plus,
            visibility: "hover-focus",
            disabled: busy,
            run: () => void createPage(entry.id),
        };
    }
    function getActions(entry: TreeEntry, resolve?: () => Promise<TreeEntry>): SidebarControl[] {
        const perform =
            (task: (value: TreeEntry, origin: HTMLElement) => void | Promise<void>) => (origin: HTMLElement) =>
                void run(async () => task(resolve ? await resolve() : entry, origin));
        const control = (
            id: string,
            label: string,
            icon: typeof Plus,
            task: (value: TreeEntry, origin: HTMLElement) => void | Promise<void>,
            extra: Partial<SidebarControl> = {}
        ): SidebarControl => ({ id, label, icon, disabled: busy, run: perform(task), ...extra });
        const all = [
            ...(entry.kind === "page"
                ? [
                      control("favorite", t(entry.favorite ? "pageUnfavorite" : "pageFavorite"), Star, (value) =>
                          actions.favorite(value.id, !value.favorite)
                      ),
                      control("copy", t("pageCopyLink"), Link, (value) =>
                          navigator.clipboard.writeText(
                              pageResourceAddress(owner,value.id,value.recordId)
                          )
                      ),
                  ]
                : []),
            control("rename", t("rename"), Pencil, (value) => startRename(value), {
                shortcut: "F2",
                disabled: busy || entry.locked,
            }),
            ...(entry.kind === "page"
                ? [
                      control(
                          "duplicate",
                          t("pageDuplicate"),
                          Copy,
                          (value) => actions.duplicate(value, t("recordDuplicateSuffix")),
                          { disabled: busy || entry.locked }
                      ),
                  ]
                : []),
            control("move", t("pageMoveTo"), CornerUpRight, (value) => {
                moveTarget = value;
            }),
            addChild(entry),
            control("folder", t("treeNewFolder"), FolderPlus, (value) => folder(value.id)),
            ...(entry.kind === "page"
                ? [
                      control("graph", t("sidebarGraph"), Network, (value) =>
                          client.openGraph(value.id, value.recordId)
                      ),
                      control("beside", t("recordPageBeside"), Columns2, (value) => client.openBeside(value.id)),
                  ]
                : []),
            control(
                "trash",
                t("sidebarTrashMove"),
                Trash2,
                (value, origin) => {
                    trashTarget = value;
                    confirmTrash.show(origin);
                },
                { shortcut: "Delete", destructive: true, disabled: busy || entry.locked }
            ),
        ];
        return entry.recordId
            ? all.filter((action) => ["favorite", "copy", "graph", "beside"].includes(action.id))
            : all;
    }
    function shortcutEntry(item: PageShortcut): TreeEntry {
        return {
            ...item,
            parent: "",
            kind: "page",
            hasChildren: false,
            documentRevision: 0,
            favorite: true,
            locked: false,
        };
    }
    async function dropFavorite(event: DragEvent, beforeId = "") {
        event.preventDefault();
        event.stopPropagation();
        favoriteDrop = undefined;
        const item = readTreeDrag(event.dataTransfer, owner);
        if (!item || item.kind === "folder" || item.id === beforeId) return;
        await run(async () => {
            if (item.kind !== "favorite") await actions.favorite(item.id, true);
            const context = await client.pageContext(item.id);
            if (!context) throw Error("Unavailable");
            await client.moveFavorite({ id: item.id, revision: context.options.revision }, beforeId);
            sections = new Set([...sections, "section:favorite"]);
            changed();
        });
    }
    async function parents(_provider: "page", term: string, after: string, signal: AbortSignal) {
        if (!moveTarget) return { items: [], next: "" };
        const page = await client.pageParents(moveTarget.id, term, after, signal);
        return { items: page.items.map((item) => ({ id: item.id, label: item.title })), next: page.next };
    }
</script>

<PrimarySidebar
    standalone
    compactRows
    aria-label={t("title")}
    aria-busy={busy}
    bind:ref={scroller}
    onscroll={(event) => {
        scroll = sidebarScroll.capture(event.currentTarget) ?? scroll;
    }}
>
        <div
            ondragover={(event) => {
                if (event.dataTransfer?.types.includes(treeDragType)) {
                    event.preventDefault();
                    favoriteDrop = "";
                }
            }}
            ondrop={(event) => void dropFavorite(event)}
            ondragleave={() => {
                favoriteDrop = undefined;
            }}
            role="group"
            aria-label={t("pageFavorites")}
        >
            <TreeDropIndicator zone={favoriteDrop === "" ? "inside" : undefined}>
                <SidebarSection
                    label={t("pageFavorites")}
                    expanded={sections.has("section:favorite")}
                    toggle={() => toggleSection("section:favorite")}
                >
                    {#snippet children()}
                        <SidebarMenu>
                            {#each favorites.items as item (item.id)}<li>
                                    <TreeDropIndicator zone={favoriteDrop === item.id ? "before" : undefined}>
                                        <NavigationItem
                                            label={item.title}
                                            selected={active === item.id}
                                            actionItems={getActions(shortcutEntry(item), () => actions.page(item.id))}
                                            actionPolicy="overflow"
                                            overflowVisibility="hover-focus"
                                            contextMenu
                                            onclick={() => void open(item.id)}
                                            draggable="true"
                                            ondragstart={(event) => {
                                                if (event.dataTransfer)
                                                    writeTreeDrag(event.dataTransfer, owner, {
                                                        id: item.id,
                                                        revision: item.revision,
                                                        kind: "favorite",
                                                    });
                                            }}
                                            ondragover={(event) => {
                                                if (event.dataTransfer?.types.includes(treeDragType)) {
                                                    event.preventDefault();
                                                    event.stopPropagation();
                                                    favoriteDrop = item.id;
                                                }
                                            }}
                                            ondrop={(event) => void dropFavorite(event, item.id)}
                                        >
                                            {#snippet icon()}{#if item.icon}<span aria-hidden="true">
                                                        {item.icon}
                                                    </span>{:else}<FileText aria-hidden="true" />{/if}{/snippet}
                                        </NavigationItem>
                                    </TreeDropIndicator>
                                </li>{/each}
                        </SidebarMenu>
                        {#if favorites.failed}<SidebarFeedback
                                state="error"
                                message={t("failed")}
                                retry={favorites.retry}
                                retryLabel={t("retry")}
                            />{:else if favorites.loading}<SidebarFeedback
                                state="loading"
                                message={t("loading")}
                            />{:else if favorites.next}<SidebarFeedback
                                state="more"
                                message={t("more")}
                                more={favorites.more}
                            />{:else if favorites.loaded && !favorites.items.length}<SidebarFeedback
                                state="empty"
                                message={t("empty")}
                            />{/if}
                    {/snippet}
                </SidebarSection>
            </TreeDropIndicator>
        </div>
        {#each [{ id: "recent", items: recent, label: t("pageRecent") }, { id: "draft", items: drafts, label: t("pageDrafts") }] as section (section.id)}
            <SidebarSection
                label={section.label}
                expanded={sections.has("section:" + section.id)}
                toggle={() => toggleSection("section:" + section.id)}
            >
                {#snippet children()}<SidebarMenu>
                        {#each section.items as item (item.id)}<li>
                                <NavigationItem
                                    label={item.title || t("untitled")}
                                    selected={active === item.id}
                                    onclick={() => void open(section.id === "draft" ? "new:" + item.id : item.id)}
                                >
                                    {#snippet icon()}<FileText aria-hidden="true" />{/snippet}
                                </NavigationItem>
                            </li>{/each}
                    </SidebarMenu>{/snippet}
            </SidebarSection>
        {/each}
        <SidebarSection
            label={t("treePages")}
            expanded={sections.has("section:pages")}
            toggle={() => toggleSection("section:pages")}
            contextMenu
            actionItems={[
                { id: "folder", label: t("treeNewFolder"), icon: FolderPlus, disabled: busy, run: () => folder() },
            ]}
            actionPolicy="overflow"
            overflowVisibility="hover-focus"
        >
            {#snippet actions()}<SidebarIconAction
                    action={{
                        id: "new",
                        label: t("new"),
                        icon: Plus,
                        visibility: "hover-focus",
                        disabled: busy,
                        run: () => void createPage(""),
                    }}
                />{/snippet}
            {#snippet children()}
                <TreeDropIndicator zone={rootDrop ? "inside" : undefined}>
                    <div
                        use:treeKeyboard={false}
                        ondragleave={() => {
                            rootDrop = false;
                        }}
                        ondragend={() => {
                            rootDrop = false;
                        }}
                        ondragover={(event) => {
                            if (event.dataTransfer?.types.includes(treeDragType)) {
                                event.preventDefault();
                                rootDrop = true;
                            }
                        }}
                        ondrop={(event) => {
                            rootDrop = false;
                            const item = readTreeDrag(event.dataTransfer, owner);
                            if (item && item.kind !== "favorite") {
                                event.preventDefault();
                                void move(item, "");
                            }
                        }}
                        role="group"
                        aria-label={t("treePages")}
                    >
                        <PageTree
                            {client}
                            {locale}
                            parent=""
                            {active}
                            {selected}
                            {expanded}
                            {reveal}
                            {restorePaths}
                            {version}
                            {toggle}
                            {select}
                            {getActions}
                            {addChild}
                            {move}
                            {renaming}
                            {rename}
                            {cancelRename}
                            {scroller}
                            {onProgress}
                            restoreCount={counts}
                            {onCount}
                            onDrag={() => {
                                rootDrop = false;
                            }}
                            onReady={() => {
                                treeReady = true;
                            }}
                        />
                        <NavigationItem label={t("new")} disabled={busy} onclick={() => void createPage("")}>
                            {#snippet icon()}<Plus aria-hidden="true" />{/snippet}
                        </NavigationItem>
                    </div>
                </TreeDropIndicator>
            {/snippet}
        </SidebarSection>

    {#if failed}<SidebarFeedback
            state="error"
            message={t("treeFailed")}
            retry={() => {
                failed = false;
                refresh();
            }}
            retryLabel={t("retry")}
        />{/if}
    {#snippet footer()}
        <SidebarTray label={t("sidebarTrash")} resizeLabel={t("sidebarTrashResize")} expanded={trashOpen} bind:height={trashHeight} disabled={busy}
            toggle={() => { trashOpen = !trashOpen; const next=new Set(sections);if(trashOpen)next.add("section:trash");else next.delete("section:trash");sections=next; }}>
            {#snippet icon()}<Trash2 aria-hidden="true" />{/snippet}
                <SidebarMenu>
                    {#each trash.items as item (item.id)}<li>
                            <NavigationItem
                                label={item.title}
                                actionPolicy="always"
                                actionItems={[
                                    {
                                        id: "restore",
                                        label: t("sidebarRestore"),
                                        icon: RotateCcw,
                                        disabled: busy,
                                        run: () =>
                                            void run(async () => {
                                                await client.restoreTrash(item);
                                                changed();
                                            }),
                                    },
                                    {
                                        id: "purge",
                                        label: t("sidebarPurge"),
                                        icon: Trash2,
                                        disabled: busy,
                                        destructive: true,
                                        run: (origin) => {
                                            purgeTarget = item;
                                            confirmPurge.show(origin);
                                        },
                                    },
                                ]}
                            />
                        </li>{/each}
                </SidebarMenu>
                {#if trash.failed}<SidebarFeedback
                        state="error"
                        message={t("failed")}
                        retry={trash.retry}
                        retryLabel={t("retry")}
                    />{:else if trash.loading}<SidebarFeedback
                        state="loading"
                        message={t("loading")}
                    />{:else if trash.next}<SidebarFeedback
                        state="more"
                        message={t("more")}
                        more={trash.more}
                    />{:else if !trash.items.length}<SidebarFeedback state="empty" message={t("empty")} />{/if}

        </SidebarTray>
    {/snippet}
</PrimarySidebar>
<Dialog.Root bind:open={formOpen}>
    <ModalDialog
        title={t("treeNewFolder")}
        closeLabel={t("cancel")}
        requestClose={() => {
            if (!busy) formOpen = false;
        }}
    >
        <ModalForm
            {submit}
            {busy}
            saveLabel={t("save")}
            cancelLabel={t("cancel")}
            cancel={() => {
                formOpen = false;
            }}
            disabled={!validTreeTitle(folderTitle)}
        >
            <FormField label={t("documentTitle")}>
                <Input bind:value={folderTitle} disabled={busy} />
            </FormField>{#if formFailed}<InlineStatus tone="error" message={t("treeFailed")} />{/if}
        </ModalForm>
    </ModalDialog>
</Dialog.Root>
{#if moveTarget}<Dialog.Root
        open
        onOpenChange={(open) => {
            if (!open) moveTarget = undefined;
        }}
    >
        <ModalDialog
            title={t("pageMoveTo")}
            closeLabel={t("cancel")}
            requestClose={() => {
                moveTarget = undefined;
            }}
        >
            <NavigationItem
                label={t("treeMoveRoot")}
                onclick={() => {
                    const target = moveTarget;
                    if (target) {
                        void move(target, "");
                        moveTarget = undefined;
                    }
                }}
            /><ResourcePicker
                local={["page"]}
                labelFor={() => t("treePages")}
                load={parents}
                onPick={({ item }) => {
                    const target = moveTarget;
                    if (target) {
                        void move(target, item.id);
                        moveTarget = undefined;
                    }
                }}
                labels={{
                    type: t("treePages"),
                    search: t("findDestinationPage"),
                    find: t("find"),
                    loading: t("loading"),
                    empty: t("empty"),
                    failed: t("failed"),
                    noProviders: t("empty"),
                    cancel: t("cancel"),
                    retry: t("retry"),
                    more: t("more"),
                }}
            />
        </ModalDialog>
    </Dialog.Root>{/if}
<ConfirmDialog
    bind:this={confirmTrash}
    title={t("sidebarTrashMove")}
    description={t("sidebarTrashConfirm")}
    confirmLabel={t("sidebarTrashMove")}
    cancelLabel={t("cancel")}
    errorMessage={t("treeFailed")}
    destructive
    confirm={async () => {
        busy = true;
        try {
            if (trashTarget) await actions.trash(trashTarget);
        } finally {
            busy = false;
        }
    }}
/>
<ConfirmDialog
    bind:this={confirmPurge}
    title={t("sidebarPurge")}
    description={t("sidebarPurgeConfirm")}
    confirmLabel={t("sidebarPurge")}
    cancelLabel={t("cancel")}
    errorMessage={t("treeFailed")}
    destructive
    confirm={async () => {
        busy = true;
        try {
            if (purgeTarget) {
                await client.purgeTrash(purgeTarget);
                changed();
            }
        } finally {
            busy = false;
        }
    }}
/>
