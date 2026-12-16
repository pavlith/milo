<script lang="ts">
    import { onMount, tick, untrack } from "svelte";
    import { acceptDriveDrag, readDriveDrag, planDriveDrop } from "../../shared/drag";
    import { NavigationItem, PrimarySidebar, SidebarMenu, SidebarSection, SidebarFeedback, type SidebarControl } from "@milo-platform/ui/sidebar/navigation";
    import { treeKeyboard, SidebarTreeItem } from "@milo-platform/view/tree";
    import Cloud from "@lucide/svelte/icons/cloud";
    import Clock from "@lucide/svelte/icons/clock";
    import Folder from "@lucide/svelte/icons/folder";
    import HardDrive from "@lucide/svelte/icons/hard-drive";
    import FolderPlus from "@lucide/svelte/icons/folder-plus";
    import Upload from "@lucide/svelte/icons/upload";
    import Refresh from "@lucide/svelte/icons/refresh-cw";
    import ChevronsUp from "@lucide/svelte/icons/chevrons-up";
    import Link from "@lucide/svelte/icons/link";
    import Trash from "@lucide/svelte/icons/trash-2";
    import FolderTree from "../../shared/folder-tree.svelte";
    import FileOperation from "../../shared/file-operation.svelte";
    import { type Entry } from "../../shared/client";
    import { cloudRecent, cloudRoot, cloudShared, cloudTrash, isCloud, rootFor,
        type Account, type Bridge, type DesktopClient, type Preferences } from "../../shared/desktop-client";
    import { errorLabel, entryActions } from "../../shared/desktop-presentation";
    import { latestRequest } from "@milo-platform/view/pagination";
    import { createSidebarScroll, readSidebarState, sidebarStateJSON } from "@milo-platform/view/layout";
    import { translator, type Key, type Locale } from "../../shared/i18n";

    let { bridge, client, locale, active }: { bridge: Bridge; client: DesktopClient; locale: Locale; active?: string } = $props();
    let t = $derived(translator(locale));
    const storageSection = "sidebar:storages";
    const saved = untrack(() => readSidebarState(bridge.surfaceState, { selected: "root", expanded: ["root", storageSection] }, [storageSection]));
    let scroller = $state<HTMLElement | null>(null);
    let account = $state.raw<Account>();
    let prefs = $state.raw<Preferences>();
    let rootDrop = $state("");
    let lastSyncCycle = 0;
    let selected = $state<string>(saved.selected ?? "root");
    let expanded = $state.raw(new Set<string>(saved.expanded.filter(id => id !== storageSection)));
    // Keep storage-section disclosure independent of folder expansion and old saved IDs.
    let storagesOpen = $state(saved.expanded.includes(storageSection));
    let scroll = $state(saved.scrollTop);
    const sidebarScroll = createSidebarScroll(saved.scrollTop);
    let reveal = $state.raw<readonly string[]>([]);
    let version = $state(0);
    let failed = $state("");
    let operations: FileOperation;
    let pending: AbortController | undefined;
    let opened = false;
    let lastTransfer = "";
    const branchID = $props.id();
    const navigation = latestRequest();
    let activeLookup: AbortController | undefined;

    function toggle(id: string) {
        const next = new Set(expanded);
        if (!next.delete(id)) next.add(id);
        expanded = next;
    }

    $effect(() => {
        bridge.setSurfaceState(sidebarStateJSON({ selected, expanded: [...Array.from(expanded).slice(-35), ...(storagesOpen ? [storageSection] : [])], scrollTop: scroll }));
    });

    $effect(() => {
        const resource = active;
        if (!resource) return;
        navigation.invalidate();
        const signal = new AbortController();
        activeLookup = signal;
        // Keep the tree aligned to the active editor, including ancestors of files opened by Header search.
        void selectActive(resource, signal.signal);
        return () => signal.abort();
    });

    async function selectActive(resource: string, signal: AbortSignal) {
        try {
            const special = [cloudRoot, cloudRecent, cloudShared, cloudTrash, "root", "trash"].includes(resource);
            let folder = resource;
            let selectedID = resource;
            if (!special) {
                const entry = await client.entry(resource, signal);
                folder = entry.trashed ? (isCloud(resource) ? cloudTrash : "trash")
                    : entry.kind === "folder" ? entry.id : entry.parent || rootFor(entry.id);
                if (entry.trashed) selectedID = folder;
            }
            const root = rootFor(folder);
            const path = special || root === folder || folder === cloudTrash || folder === "trash" ? []
                : (await client.list({ resource: folder, folders: true }, signal)).path.map(({id}) => id);
            if (signal.aborted) return;

            selected = selectedID;
            if (![cloudRecent, cloudShared, cloudTrash, "trash"].includes(selectedID)) storagesOpen = true;
            if (!special && folder !== cloudTrash && folder !== "trash") {
                const ancestors = [...new Set([root, ...path, folder])];
                reveal = selectedID === folder ? ancestors : [...ancestors, selectedID];
                expanded = new Set([...expanded, ...reveal.slice(0, -1)]);
            } else {
                reveal = [];
                if (selectedID === root && !expanded.has(root)) expanded = new Set([...expanded, root]);
            }
            await tick();
            if (!signal.aborted) scroller?.querySelector('[aria-current="page"]')?.scrollIntoView({ block: "nearest", inline: "nearest" });
            if (folder === root || path.length) await client.remember(folder).catch(() => {});
        } catch { /* The directory surface shows unavailable resources. */ }
    }

    async function refresh() {
        pending?.abort();
        const request = new AbortController();
        pending = request;
        failed = "";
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
        activeLookup?.abort();
        const current = navigation.begin();
        failed = "";
        opened = true;
        try {
            await client.open(id);
            if (!current()) return;
            selected = id;
            if (![cloudRecent, cloudShared, cloudTrash, "trash"].includes(id)) storagesOpen = true;
            if (id === rootFor(id) && !expanded.has(id)) expanded = new Set([...expanded, id]);
        } catch (error) { if (current()) failed = errorLabel(error, t); }
    }

    function actions(entry: Entry): SidebarControl[] {
        const result: SidebarControl[] = entryActions(entry, t, (op) => operations.show(op, op === "mkdir" ? [] : [entry], op === "mkdir" ? entry.id : undefined),
            () => void browse(entry.id), () => void transfer("download", entry.id), true).map((action) => ({
            id: action.id, label: action.label, icon: action.glyph, destructive: action.destructive,
            run: () => { void action.run(); },
        }));
        if (entry.kind === "folder" && !entry.trashed) result.splice(2, 0,
            { id: "upload", label: t("uploadHere"), icon: Upload, run: () => void transfer("uploadFiles", entry.id) });
        return result;
    }

    async function transfer(direction: "uploadFiles" | "download", target: string) {
        failed = "";
        try { await client.beginTransfer(direction, target); }
        catch (error) { failed = errorLabel(error, t); }
    }

    // Commands in a storage header act on the selected folder in that
    // storage, or the containing folder of the selected file.
    async function targetFolder(root: string) {
        const id = selected;
        if (rootFor(id) !== root || ["root", "trash", cloudRoot, cloudTrash, cloudRecent, cloudShared].includes(id)) return root;
        const entry = await client.entry(id);
        if (entry.trashed) return root;
        return entry.kind === "folder" ? entry.id : entry.parent || root;
    }

    async function rootCommand(root: string, command: "mkdir" | "upload", origin: HTMLElement) {
        failed = "";
        try {
            const target = await targetFolder(root);
            if (command === "mkdir") operations.show("mkdir", [], target, origin);
            else await transfer("uploadFiles", target);
        } catch (error) { failed = errorLabel(error, t); }
    }

    function collapseStorage(root: string) {
        expanded = new Set([...expanded].filter(id => id === root || rootFor(id) !== root));
        reveal = [];
    }

    function storageActions(root: string): SidebarControl[] {
        return [
            { id: "mkdir", label: t("newFolder"), icon: FolderPlus, run: origin => void rootCommand(root, "mkdir", origin) },
            { id: "upload", label: t("uploadFiles"), icon: Upload, run: origin => void rootCommand(root, "upload", origin) },
            { id: "refresh", label: t("refresh"), icon: Refresh, run: () => void refresh() },
            { id: "collapse", label: t("collapseAll"), icon: ChevronsUp, run: () => collapseStorage(root) },
        ];
    }

    function explorerKeys(node: HTMLElement) {
        const keydown = (event: KeyboardEvent) => {
            if (event.altKey || event.ctrlKey || event.metaKey || event.shiftKey || event.repeat ||
                (event.key !== "F2" && event.key !== "Delete")) return;
            const origin = event.target;
            if (!(origin instanceof HTMLButtonElement) || !origin.dataset.driveEntry) return;
            const id = origin.dataset.driveEntry;
            const op = event.key === "F2" ? "rename" : "trash";
            event.preventDefault();
            void client.entry(id).then(entry => {
                if (!entry.trashed && origin.isConnected) operations.show(op, [entry], undefined, origin);
            }).catch(error => { failed = errorLabel(error, t); });
        };
        node.addEventListener("keydown", keydown);
        return { destroy: () => node.removeEventListener("keydown", keydown) };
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
        void refresh().then(async () => {
            await tick();
            sidebarScroll.restore(scroller);
        });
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
        return () => { navigation.invalidate(); activeLookup?.abort(); syncScope.abort(); clearInterval(syncTimer); pending?.abort(); release(); changed(); clearInterval(timer); };
    });
</script>

<PrimarySidebar standalone aria-label={t("title")} aria-busy={!account && !failed} bind:ref={scroller}
    onscroll={(event) => { scroll = sidebarScroll.capture(event.currentTarget) ?? scroll; }}>
    {#if account?.status === "connected"}
        <SidebarMenu>
            <li><NavigationItem label={t("recent")} selected={selected === cloudRecent} onclick={() => browse(cloudRecent)}>
                {#snippet icon()}<Clock aria-hidden="true" />{/snippet}
            </NavigationItem></li>
            <li><NavigationItem label={t("shared")} selected={selected === cloudShared} onclick={() => browse(cloudShared)}>
                {#snippet icon()}<Link aria-hidden="true" />{/snippet}
            </NavigationItem></li>
        </SidebarMenu>
    {/if}
    {#if !account && !failed}<SidebarFeedback state="loading" message={t("loading")} />{/if}
    <SidebarSection label={t("storages")} expanded={storagesOpen} toggle={() => { storagesOpen = !storagesOpen; }}>
        <div use:treeKeyboard={false} use:explorerKeys>
            <SidebarMenu>
                {@render storage("root", "localFiles", HardDrive)}
                {#if account?.status === "connected"}{@render storage(cloudRoot, "yandex", Cloud)}{/if}
            </SidebarMenu>
        </div>
    </SidebarSection>
    <SidebarMenu>
        <li><NavigationItem label={t(account?.status === "connected" ? "localTrash" : "trash")} selected={selected === "trash"} onclick={() => browse("trash")}>
            {#snippet icon()}<Trash aria-hidden="true" />{/snippet}
        </NavigationItem></li>
        {#if account?.status === "connected"}
            <li><NavigationItem label={t("cloudTrash")} selected={selected === cloudTrash} onclick={() => browse(cloudTrash)}>
                {#snippet icon()}<Trash aria-hidden="true" />{/snippet}
            </NavigationItem></li>
        {/if}
    </SidebarMenu>
    {#if failed}<SidebarFeedback state="error" message={failed} retry={refresh} retryLabel={t("retry")} />{/if}
</PrimarySidebar>
<FileOperation bind:this={operations} {bridge} {client} {t} confirmTrash={prefs?.confirmTrash} />

{#snippet storage(root: string, label: Key, Icon: typeof Folder)}
    {@const open = expanded.has(root)}
    {@const controls = branchID + "-" + root}
    <li>
        <SidebarTreeItem treeControls={controls} treeExpanded={open} toggleLabel={t(open ? "collapseFolder" : "expandFolder") + " · " + t(label)}
            toggle={() => toggle(root)} label={t(label)} selected={selected === root} onclick={() => browse(root)}
            actionItems={storageActions(root)} actionPolicy="overflow" overflowVisibility="hover-focus" contextMenu
            class={rootDrop === root ? "drive-drop-target" : undefined}
            ondragover={(event) => rootOver(event, root)} ondragleave={() => { rootDrop = ""; }}
            ondrop={(event) => rootDropped(event, root)}>
            {#snippet icon()}<Icon aria-hidden="true" />{/snippet}
        </SidebarTreeItem>
        <div class="storage-tree" id={controls} data-tree-branch hidden={!open}>
            {#if open}
                <FolderTree {client} {t} parent={root} active={selected} {expanded} {reveal}
                    refresh={version} {toggle} select={browse} {actions} {drop} files />
            {/if}
        </div>
    </li>
{/snippet}

<style>
    .storage-tree {
        min-inline-size: 0;
        padding-block-start: var(--milo-sidebar-row-gap);
        padding-inline-start: clamp(0px, calc(100% - var(--milo-sidebar-branch-min)), var(--milo-sidebar-indent));
    }
    :global(.drive-drop-target) { outline: var(--milo-focus-width) solid var(--ring); outline-offset: -2px; }
</style>
