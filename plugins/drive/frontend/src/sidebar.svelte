<script lang="ts">
    import { onMount, tick, untrack } from "svelte";
    import { EmptyState } from "@milo-platform/ui/empty-state";
    import { ErrorState } from "@milo-platform/ui/error-state";
    import { Button } from "@milo-platform/ui/button";
    import { Progress } from "@milo-platform/ui/progress";
    import { NavigationItem, PrimarySidebar, type SidebarControl } from "@milo-platform/ui/sidebar/navigation";
    import { treeKeyboard } from "@milo-platform/view/tree";
    import Cloud from "@lucide/svelte/icons/cloud";
    import Clock from "@lucide/svelte/icons/clock";
    import Folder from "@lucide/svelte/icons/folder";
    import Link from "@lucide/svelte/icons/link";
    import Trash from "@lucide/svelte/icons/trash-2";
    import FolderTree from "../../shared/folder-tree.svelte";
    import FileOperation from "../../shared/file-operation.svelte";
    import { sizeLabel, type Entry } from "../../shared/client";
    import { cloudRecent, cloudRoot, cloudShared, cloudTrash, isCloud, rootFor,
        type Account, type Bridge, type DesktopClient, type Preferences, type SyncStatus } from "../../shared/desktop-client";
    import { errorLabel, entryActions, readState } from "../../shared/desktop-presentation";
    import { translator, type Locale } from "../../shared/i18n";

    let { bridge, client, locale, active }: { bridge: Bridge; client: DesktopClient; locale: Locale; active?: string } = $props();
    let t = $derived(translator(locale));
    const saved = untrack(() => readState(bridge.surfaceState));
    let scroller = $state<HTMLElement | null>(null);
    let account = $state.raw<Account>();
    let prefs = $state.raw<Preferences>();
    let syncStatus = $state.raw<SyncStatus>();
    let lastSyncCycle = 0;
    const syncLabels = { idle: "syncIdle", waiting: "syncWaiting", scanning: "syncScanning", paused: "syncPaused", complete: "syncComplete" } as const;
    let selected = $state<string>(typeof saved.selected === "string" ? saved.selected : cloudRoot);
    let expanded = $state.raw(new Set<string>(Array.isArray(saved.expanded)
        ? saved.expanded.filter((id): id is string => typeof id === "string") : [cloudRoot]));
    let scroll = $state(typeof saved.scroll === "number" && Number.isFinite(saved.scroll) ? Math.max(0, saved.scroll) : 0);
    let reveal = $state.raw<readonly string[]>([]);
    let version = $state(0);
    let failed = $state("");
    let operations: FileOperation;
    let pending: AbortController | undefined;
    let opened = false;
    let lastTransfer = "";
    const cloudBranch = $props.id();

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
                    : entry.kind === "folder" ? entry.id : entry.parent;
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
            if (status.status !== "connected") { syncStatus = undefined; lastSyncCycle = 0; }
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
        } catch (error) { failed = errorLabel(error, t); }
    }

    function actions(entry: Entry): SidebarControl[] {
        return entryActions(entry, t, (op) => operations.show(op, op === "mkdir" ? [] : [entry], op === "mkdir" ? entry.id : undefined),
            () => void browse(entry.id), undefined, true).map((action) => ({
            id: action.id, label: action.label, icon: action.glyph, destructive: action.destructive,
            run: () => { void action.run(); },
        }));
    }

    async function drop(source: string, target: string) {
        if (rootFor(source) !== rootFor(target) || source === target) return;
        try {
            const entry = await client.entry(source);
            if (!entry.trashed && entry.parent !== target) operations.show("move", [entry], target);
        } catch (error) { failed = errorLabel(error, t); }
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
                syncStatus = next;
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
    <NavigationItem label={t("yandex")} selected={selected === cloudRoot} onclick={() => browse(cloudRoot)}>
        {#snippet icon()}<Cloud aria-hidden="true" />{/snippet}
    </NavigationItem>
    {#if account?.status === "connected"}
        <NavigationItem label={t("recent")} selected={selected === cloudRecent} onclick={() => browse(cloudRecent)}>
            {#snippet icon()}<Clock aria-hidden="true" />{/snippet}
        </NavigationItem>
        <NavigationItem label={t("shared")} selected={selected === cloudShared} onclick={() => browse(cloudShared)}>
            {#snippet icon()}<Link aria-hidden="true" />{/snippet}
        </NavigationItem>
        <NavigationItem label={t("folders")} variant="section" expanded={expanded.has(cloudRoot)} controls={cloudBranch}
            onclick={() => toggle(cloudRoot)}>
            {#snippet children()}
                {#if expanded.has(cloudRoot)}
                    <div use:treeKeyboard>
                        <FolderTree {client} {t} parent={cloudRoot} active={selected} {expanded} {reveal}
                            refresh={version} {toggle} select={browse} {actions} {drop} />
                    </div>
                {/if}
            {/snippet}
        </NavigationItem>
        <NavigationItem label={t("trash")} selected={selected === cloudTrash} onclick={() => browse(cloudTrash)}>
            {#snippet icon()}<Trash aria-hidden="true" />{/snippet}
        </NavigationItem>
    {:else if account}
        <EmptyState class="sidebar-feedback" message={t(account.status)}>
            {#snippet action()}<Button size="xs" variant="outline" onclick={() => bridge.openSettings("pavlith.drive.settings")}>{t("connect")}</Button>{/snippet}
        </EmptyState>
    {/if}
    <NavigationItem label={t("localFiles")} selected={selected === "root"} onclick={() => browse("root")}
        actionItems={[{ id: "expand", label: t(expanded.has("root") ? "collapseFolder" : "expandFolder"),
            run: () => toggle("root") }]} actionPolicy="overflow">
        {#snippet icon()}<Folder aria-hidden="true" />{/snippet}
    </NavigationItem>
    {#if expanded.has("root")}
        <div use:treeKeyboard>
            <FolderTree {client} {t} parent="root" active={selected} {expanded} {reveal}
                refresh={version} {toggle} select={browse} {actions} {drop} />
        </div>
    {/if}
    <NavigationItem label={t("localTrash")} selected={selected === "trash"} onclick={() => browse("trash")}>
        {#snippet icon()}<Trash aria-hidden="true" />{/snippet}
    </NavigationItem>
    {#if failed}<ErrorState class="sidebar-feedback" message={failed} />{/if}
    {#if account?.status === "connected" && syncStatus}
        <div class="sync-status" role="status">
            <small>{t(syncLabels[syncStatus.state])}{#if syncStatus.pages} · {t("syncPages")}: {syncStatus.pages}{/if}</small>
            {#if syncStatus.capped}<small>{t("syncCapped")}</small>{/if}
            {#if syncStatus.lastComplete}<small>{t("syncLastComplete")}: {new Date(syncStatus.lastComplete).toLocaleString(locale)}</small>{/if}
        </div>
    {/if}
    {#if account?.status === "connected" && account.total && account.used !== undefined}
        <div class="space">
            <Progress max={account.total} value={Math.min(account.total, account.used)} aria-label={t("usedSpace")} />
            <small>{t("usedSpace")} {sizeLabel(account.used, locale)} · {t("freeSpace")} {sizeLabel(Math.max(0, account.total - account.used), locale)}</small>
        </div>
    {/if}
</PrimarySidebar>
<FileOperation bind:this={operations} {bridge} {client} {t} confirmTrash={prefs?.confirmTrash} />

<style>
    .sync-status { padding: var(--milo-space-3); display: grid; gap: var(--milo-space-1); color: var(--muted-foreground); }
    .space { margin-block-start: auto; padding: var(--milo-space-3); display: grid; gap: var(--milo-space-2); }
</style>
