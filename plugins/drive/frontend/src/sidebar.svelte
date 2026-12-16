<script lang="ts">
    import { onMount, tick, untrack } from "svelte";
    import { ErrorState } from "@milo-platform/ui/error-state";
    import { Button } from "@milo-platform/ui/button";
    import { acceptDriveDrag, readDriveDrag, planDriveDrop } from "../../shared/drag";
    import { NavigationItem, PrimarySidebar, SidebarMenu, type SidebarControl } from "@milo-platform/ui/sidebar/navigation";
    import { treeKeyboard } from "@milo-platform/view/tree";
    import Cloud from "@lucide/svelte/icons/cloud";
    import Chevron from "@lucide/svelte/icons/chevron-right";
    import Clock from "@lucide/svelte/icons/clock";
    import Folder from "@lucide/svelte/icons/folder";
    import Link from "@lucide/svelte/icons/link";
    import Trash from "@lucide/svelte/icons/trash-2";
    import FolderTree from "../../shared/folder-tree.svelte";
    import FileOperation from "../../shared/file-operation.svelte";
    import { type Entry } from "../../shared/client";
    import { cloudRecent, cloudRoot, cloudShared, cloudTrash, isCloud, rootFor,
        type Account, type Bridge, type DesktopClient, type Preferences } from "../../shared/desktop-client";
    import { errorLabel, entryActions, readState } from "../../shared/desktop-presentation";
    import { translator, type Key, type Locale } from "../../shared/i18n";

    let { bridge, client, locale, active }: { bridge: Bridge; client: DesktopClient; locale: Locale; active?: string } = $props();
    let t = $derived(translator(locale));
    const saved = untrack(() => readState(bridge.surfaceState));
    let scroller = $state<HTMLElement | null>(null);
    let account = $state.raw<Account>();
    let prefs = $state.raw<Preferences>();
    let rootDrop = $state("");
    let lastSyncCycle = 0;
    let selected = $state<string>(typeof saved.selected === "string" ? saved.selected : "root");
    let expanded = $state.raw(new Set<string>(Array.isArray(saved.expanded)
        ? saved.expanded.filter((id): id is string => typeof id === "string") : ["root"]));
    let scroll = $state(typeof saved.scroll === "number" && Number.isFinite(saved.scroll) ? Math.max(0, saved.scroll) : 0);
    let reveal = $state.raw<readonly string[]>([]);
    let version = $state(0);
    let failed = $state("");
    let operations: FileOperation;
    let pending: AbortController | undefined;
    let opened = false;
    let lastTransfer = "";
    const branchID = $props.id();

    function toggle(id: string) {
        const next = new Set(expanded);
        if (!next.delete(id)) next.add(id);
        expanded = next;
    }

    $effect(() => {
        bridge.setSurfaceState(JSON.stringify({ selected, expanded: Array.from(expanded).slice(-35), scroll }));
    });

    $effect(() => {
        const resource = active;
        if (!resource) return;
        const signal = new AbortController();
        // Keep the tree aligned to the active editor, including ancestors of files opened by Header search.
        void selectActive(resource, signal.signal);
        return () => signal.abort();
    });

    async function selectActive(resource: string, signal: AbortSignal) {
        try {
            const special = [cloudRoot, cloudRecent, cloudShared, cloudTrash, "root", "trash"].includes(resource);
            let folder = resource;
            if (!special) {
                const entry = await client.entry(resource, signal);
                folder = entry.trashed ? (isCloud(resource) ? cloudTrash : "trash")
                    : entry.kind === "folder" ? entry.id : entry.parent || rootFor(entry.id);
            }
            const root = rootFor(folder);
            const path = special || root === folder || folder === cloudTrash || folder === "trash" ? []
                : (await client.list({ resource: folder, folders: true }, signal)).path.map(({id}) => id);
            if (signal.aborted) return;

            selected = folder;
            if (path.length) {
                expanded = new Set([...expanded, root, ...path.slice(0, -1)]);
                reveal = [root, ...path];
            } else {
                reveal = [];
            }
            if (folder === root || path.length) await client.remember(folder).catch(() => {});
        } catch { /* The directory surface shows unavailable resources. */ }
    }

    async function refresh() {
        pending?.abort();
        const request = new AbortController();
        pending = request;
        try {
            const [status, settings] = await Promise.all([client.account(request.signal), client.preferences(request.signal)]);
            if (request.signal.aborted) return;
            account = status;
            prefs = settings;
            if (status.status !== "connected") {
                lastSyncCycle = 0;
                if (isCloud(selected)) selected = "root";
            }
            version++;
            if (!opened && !active && settings.restoreFolder && settings.lastFolder &&
                (!isCloud(settings.lastFolder) || status.status === "connected")) {
                opened = true;
                await browse(settings.lastFolder);
            }
        } catch (error) {
            if (!request.signal.aborted) failed = errorLabel(error, t);
        }
    }

    async function browse(id: string) {
        failed = "";
        opened = true;
        try {
            await client.open(id);
            selected = id;
            if (id === rootFor(id) && !expanded.has(id)) expanded = new Set([...expanded, id]);
        } catch (error) { failed = errorLabel(error, t); }
    }

    function actions(entry: Entry): SidebarControl[] {
        return entryActions(entry, t, (op) => operations.show(op, op === "mkdir" ? [] : [entry], op === "mkdir" ? entry.id : undefined),
            () => void browse(entry.id), undefined, true).map((action) => ({
            id: action.id, label: action.label, icon: action.glyph, destructive: action.destructive,
            run: () => { void action.run(); },
        }));
    }

    async function drop(sources: string[], target: string, copy = false) {
        failed = "";
        try {
            const plan = await planDriveDrop(client, sources, target, copy);
            if (plan.entries.length) operations.show(plan.operation, plan.entries, target);
        } catch (error) { failed = errorLabel(error, t); }
    }
    function rootOver(event: DragEvent, target: string) {
        if (acceptDriveDrag(event)) rootDrop = target;
    }
    function rootDropped(event: DragEvent, target: string) {
        rootDrop = "";
        if (!acceptDriveDrag(event)) return;
        event.stopPropagation();
        const ids = readDriveDrag(event.dataTransfer);
        if (ids.length) void drop(ids, target, event.ctrlKey);
    }

    onMount(() => {
        const syncScope = new AbortController();
        let syncPending = false;
        async function pollSync() {
            if (document.hidden || account?.status !== "connected" || syncPending) return;
            syncPending = true;
            try {
                const next = await client.syncStatus(syncScope.signal);
                if (syncScope.signal.aborted || account?.status !== "connected") return;
                if (next.lastComplete && next.lastComplete !== lastSyncCycle) {
                    if (lastSyncCycle) version++;
                    lastSyncCycle = next.lastComplete;
                }
            } catch { /* Account refresh handles connectivity errors. */ }
            finally { syncPending = false; }
        }
        const syncTimer = setInterval(() => { void pollSync(); }, 5000);
        const oldScroll = scroll;
        void refresh().then(async () => { await tick(); if (scroller) scroller.scrollTop = oldScroll; });
        const release = bridge.onRefresh(refresh);
        const changed = bridge.onDataChanged(refresh);
        const timer = setInterval(async () => {
            if (document.hidden) return;
            try {
                const list = await client.transfers();
                const mark = list.filter((job) => (job.direction === "uploadFiles" || job.direction === "copy" || job.direction === "move") && job.state === "completed").map(({ id }) => id).join(",");
                if (mark && mark !== lastTransfer) bridge.dataChanged();
                lastTransfer = mark;
            } catch { /* The Transfers panel provides transfer status. */ }
        }, 1900);
        return () => { syncScope.abort(); clearInterval(syncTimer); pending?.abort(); release(); changed(); clearInterval(timer); };
    });
</script>

<PrimarySidebar standalone aria-label={t("title")} bind:ref={scroller}
    onscroll={(event) => { if (account) scroll = event.currentTarget.scrollTop; }}>
    <SidebarMenu>
        {@render storage("root", "localFiles", Folder, "trash", "localTrash")}
    </SidebarMenu>
    {#if account?.status === "connected"}
        <SidebarMenu>
            {@render storage(cloudRoot, "yandex", Cloud, cloudTrash, "trash")}
        </SidebarMenu>
    {/if}
    {#if failed}<ErrorState class="sidebar-feedback" message={failed} />{/if}
</PrimarySidebar>
<FileOperation bind:this={operations} {bridge} {client} {t} confirmTrash={prefs?.confirmTrash} />

{#snippet storage(root: string, label: Key, Icon: typeof Folder, trash: string, trashLabel: Key)}
    {@const open = expanded.has(root)}
    {@const controls = branchID + "-" + root}
    <li>
        <NavigationItem label={t(label)} selected={selected === root} onclick={() => browse(root)}
            class={rootDrop === root ? "drive-drop-target" : undefined}
            ondragover={(event) => rootOver(event, root)} ondragleave={() => { rootDrop = ""; }}
            ondrop={(event) => rootDropped(event, root)}>
            {#snippet icon()}<Icon aria-hidden="true" />{/snippet}
            {#snippet actions()}
                <Button variant="ghost" size="icon-xs" aria-expanded={open} aria-controls={open ? controls : undefined}
                    aria-label={t(open ? "collapseFolder" : "expandFolder") + " · " + t(label)} onclick={() => toggle(root)}>
                    <Chevron class={open ? "rotate-90" : undefined} aria-hidden="true" />
                </Button>
            {/snippet}
        </NavigationItem>
        {#if open}
            <div class="storage-tree" id={controls} use:treeKeyboard>
                <FolderTree {client} {t} parent={root} active={selected} {expanded} {reveal}
                    refresh={version} {toggle} select={browse} {actions} {drop} />
            </div>
        {/if}
    </li>
    {#if root === cloudRoot}
        <li><NavigationItem label={t("recent")} selected={selected === cloudRecent} onclick={() => browse(cloudRecent)}>
            {#snippet icon()}<Clock aria-hidden="true" />{/snippet}
        </NavigationItem></li>
        <li><NavigationItem label={t("shared")} selected={selected === cloudShared} onclick={() => browse(cloudShared)}>
            {#snippet icon()}<Link aria-hidden="true" />{/snippet}
        </NavigationItem></li>
    {/if}
    <li><NavigationItem label={t(trashLabel)} selected={selected === trash} onclick={() => browse(trash)}>
        {#snippet icon()}<Trash aria-hidden="true" />{/snippet}
    </NavigationItem></li>
{/snippet}

<style>
    .storage-tree { padding-inline-start: var(--milo-space-6); padding-block-start: var(--milo-space-1); }
    :global(.drive-drop-target) { outline: var(--milo-focus-width) solid var(--ring); outline-offset: -2px; }
</style>
