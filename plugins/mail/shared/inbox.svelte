<script module lang="ts">
    export interface InboxView {
        search: string;
        unreadOnly?: boolean;
        favoriteOnly?: boolean;
        pages: number;
        scroll: number;
        selectedId?: number;
    }
</script>

<script lang="ts">
    import { onMount, tick, untrack } from "svelte";
    import { unifiedInboxId, type Density, type Folder, type Locale, type MailClient, type Summary } from "./client";
    import { folderLabel, jobLabel, translator } from "./i18n";
    import { paged } from "@milo-platform/view/paged.svelte";
    import { observeStatus } from "./status.svelte";
    import Button from "@milo-platform/extension-ui/ui/button.svelte";
    import SearchInput from "@milo-platform/extension-ui/ui/search-input.svelte";
    import Segmented from "@milo-platform/extension-ui/ui/segmented.svelte";
    import MessageRow from "./mail-list-item.svelte";
    import Star from "./star-icon.svelte";
    import { listDateFormatter } from "@milo-platform/view/dates";
    import { toggleSelection } from "@milo-platform/view/selection";
    import ListView from "@milo-platform/view/list-view.svelte";
    import ListItem from "@milo-platform/view/list-item.svelte";
    import EmptyState from "@milo-platform/view/empty-state.svelte";

    let {
        client,
        locale,
        folder,
        mobile = false,
        memory,
        selectedMessage,
    }: {
        client: MailClient;
        locale: Locale;
        folder: Folder;
        mobile?: boolean;
        memory?: InboxView;
        selectedMessage?: string;
    } = $props();

    let t = $derived(translator(locale));
    let unified = $derived(folder.id === unifiedInboxId);
    let filter = $state<"all" | "unread" | "favorite">(untrack(() => memory?.favoriteOnly ? "favorite" : memory?.unreadOnly ? "unread" : "all"));
    let now = $state(Date.now());
    let listDate = $derived(listDateFormatter(locale, now));
    let filters = $derived([{ value: "all" as const, label: t("allMail") }, { value: "unread" as const, label: t("unreadFilter") }, { value: "favorite" as const, label: t("favoriteFilter") }]);
    let search = $state(untrack(() => memory?.search ?? ""));
    let query = $state(untrack(() => search));
    let density = $state<Density>("compact");
    let openingFailed = $state(false);
    let actionFailed = $state<"seenFailed" | "favoriteFailed">();
    let selectionMode = $state(false);
    let checked = $state<number[]>([]);
    let contextId = $state<number>();
    const maxSelection = 20;
    let selected = $state<number | undefined>(untrack(() => memory?.selectedId));
    let scroll = $state<HTMLDivElement>();
    let timer: ReturnType<typeof setTimeout> | undefined;
    let restorePending = !!untrack(() => memory);
    let disposed = false;

    const messages = paged(
        (before) => client.messages(folder.id, query, before, filter === "unread", filter === "favorite"),
        0,
        (item) => item.ID
    );
    const job = observeStatus(
        untrack(() => client),
        () => {
            void refresh();
            void client
                .density()
                .then((value) => {
                    if (!disposed) density = value;
                })
                .catch(() => {});
        }
    );

    let ownJob = $derived(job.lastStarted && job.current?.id === job.lastStarted && (job.current.kind === "seen" || job.current.kind === "favorite") ? job.current : undefined);

    function clearSelection() {
        checked = [];
        selectionMode = false;
        contextId = undefined;
    }

    function toggleChecked(id: number) {
        if (job.busy) return;
        checked = toggleSelection(checked, id, maxSelection);
    }

    async function mark(ids: number[], unread: boolean, source = folder.id) {
        if (!ids.length || ids.length > maxSelection) return;
        actionFailed = undefined;
        const ok = await job.start("seen", { folderId: source, ids: JSON.stringify(ids), unread: String(unread) });
        if (disposed) return;
        if (!ok) actionFailed = "seenFailed";
        else contextId = undefined;
    }

    async function favorite(message: Summary) {
        actionFailed = undefined;
        const ok = await job.start("favorite", { folderId: message.FolderID, ids: JSON.stringify([message.ID]), favorite: String(!message.Flagged) });
        if (!disposed && !ok) actionFailed = "favoriteFailed";
    }

    $effect(() => {
        if (ownJob?.state === "done" && ownJob.kind === "seen") {
            checked = [];
            selectionMode = false;
        }
    });

    function scrollElement() {
        return mobile ? scroll?.closest("main") : scroll;
    }

    async function refresh() {
        // A pending debounce owns the next query.
        if (timer !== undefined) return;
        await messages.refresh(restorePending ? memory?.pages : undefined);
        if (!disposed && restorePending && messages.loaded) {
            await tick();
            if (disposed || !restorePending) return;
            const element = scrollElement();
            if (element && memory) element.scrollTop = memory.scroll;
            restorePending = false;
        }
    }

    function searchFor(value: string) {
        clearSelection();
        search = value;
        restorePending = false;
        messages.invalidate(true);
        clearTimeout(timer);
        timer = setTimeout(() => {
            timer = undefined;
            query = value.trim();
            const element = scrollElement();
            if (element) element.scrollTop = 0;
            void refresh();
        }, 240);
    }

    function changeFilter(value: "all" | "unread" | "favorite") {
        if (filter === value) return;
        clearSelection();
        filter = value;
        clearTimeout(timer);
        timer = undefined;
        query = search.trim();
        restorePending = false;
        messages.invalidate(true);
        const element = scrollElement();
        if (element) element.scrollTop = 0;
        if (memory) {
            memory.unreadOnly = value === "unread";
            memory.favoriteOnly = value === "favorite";
        }
        void refresh();
    }

    function navigate(event: KeyboardEvent) {
        if (mobile || !["ArrowDown", "ArrowUp", "Home", "End"].includes(event.key)) return;
        const target = event.currentTarget as HTMLButtonElement;
        const rows = Array.from(scroll?.querySelectorAll<HTMLButtonElement>(".mail-row") ?? []);
        const index = rows.indexOf(target);
        const next = event.key === "Home" ? 0 : event.key === "End" ? rows.length - 1 : index + (event.key === "ArrowDown" ? 1 : -1);
        if (rows[next]) { event.preventDefault(); rows[next].focus(); }
    }

    async function open(message: Summary) {
        contextId = undefined;
        openingFailed = false;
        if (memory) {
            memory.search = search;
            memory.unreadOnly = filter === "unread";
            memory.favoriteOnly = filter === "favorite";
            memory.pages = messages.count;
            memory.selectedId = message.ID;
            memory.scroll = scrollElement()?.scrollTop ?? 0;
        }
        try {
            await client.openMessage(message);
            if (!disposed) selected = message.ID;
        } catch {
            if (!disposed) openingFailed = true;
        }
    }

    onMount(() => {
        void refresh();
        const clock = setInterval(() => {
            // Relative labels change at the calendar-day boundary, not every minute.
            const current = new Date();
            if (current.toDateString() !== new Date(now).toDateString()) now = current.getTime();
        }, 60_000);
        return () => {
            clearInterval(clock);
            disposed = true;
            clearTimeout(timer);
            messages.invalidate();
        };
    });
</script>

<section
    class={["mail-ui mail-workspace", mobile && "mail-touch", density === "comfortable" && "mail-comfortable"]}
    aria-label={folderLabel(t, folder)}
>
    <header class="mail-toolbar">
        <div class="mail-flex">
            <Segmented options={filters} value={filter} label={t("messageFilter")} change={changeFilter} />
            <div class="mail-flex">
                {#if !unified}<Button variant="ghost" aria-pressed={selectionMode} disabled={job.busy} onclick={() => selectionMode ? clearSelection() : selectionMode = true}>{t(selectionMode ? "clearSelection" : "selectMessages")}</Button>{/if}
                <Button variant="ghost" size="icon" title={t("refresh")} aria-label={t("refresh")} disabled={messages.loading} onclick={refresh}>
                    <svg width="16" height="16" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.4" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M13.5 7A5.5 5.5 0 0 0 4 3.8L2 6m0 0V2m0 4h4m-3.5 3A5.5 5.5 0 0 0 12 12.2l2-2.2m0 0v4m0-4h-4"/></svg>
                </Button>
                {#if folder.remote}
                    {#if job.current?.kind === "sync" && job.current.accountId === folder.accountId && job.current.state === "running"}
                        <Button disabled={!!job.pending} onclick={job.cancel}>{t("cancelSync")}</Button>
                    {:else}
                        <Button disabled={job.busy} onclick={() => job.start("sync", { account: folder.accountId, folder: folder.id })}>
                            {t("syncFolder")}
                        </Button>
                    {/if}
                {/if}
            </div>
        </div>
        <SearchInput value={search} label={t("search")} clearLabel={t("clearSearch")} change={searchFor} />
        {#if selectionMode}
            <div class="mail-bulk-toolbar">
                <span class="mail-muted" role="status">{t("selectedMessages", checked.length)} / {maxSelection}</span>
                <Button variant="ghost" disabled={job.busy || !checked.length} onclick={() => mark([...checked], false)}>{t("markRead")}</Button>
                <Button variant="ghost" disabled={job.busy || !checked.length} onclick={() => mark([...checked], true)}>{t("markUnread")}</Button>
                <Button variant="ghost" disabled={job.busy} onclick={() => { checked = messages.items.slice(0, maxSelection).map((item) => item.ID); }}>{t("selectPage")}</Button>
            </div>
        {/if}
        {#if actionFailed || ownJob?.state === "failed"}
            <p class="mail-error" role="alert">{t(actionFailed ?? jobLabel(ownJob))}</p>
        {:else if job.pending === "seen" || job.pending === "favorite" || ownJob?.state === "running"}
            <p class="mail-muted" role="status">{t((job.pending ?? ownJob?.kind) === "favorite" ? "favoriteRunning" : "seenRunning")}</p>
        {/if}
        {#if job.rejected === "sync" || job.rejected === "cancel"}
            <p class="mail-error" role="alert">{t(job.rejected === "cancel" ? "cancelFailed" : "syncStartFailed")}</p>
        {:else if job.current?.kind === "sync" && job.current.accountId === folder.accountId}
            <p class={job.current.state === "failed" ? "mail-error" : "mail-muted"} role="status">
                {t(jobLabel(job.current))}
            </p>
        {/if}
    </header>

    <div class={mobile ? "" : "mail-scroll"} bind:this={scroll}>
        {#if openingFailed}<p class="mail-chrome mail-error" role="alert">{t("openFailed")}</p>{/if}
        {#if messages.failed}
            <div class="mail-chrome mail-stack">
                <p class="mail-error" role="alert">{t("messagesFailed")}</p>
                <div><Button onclick={refresh}>{t("retry")}</Button></div>
            </div>
        {:else if !messages.loaded}
            <EmptyState class="mail-chrome mail-muted" role="status" message={t("loading")} />
        {:else if !messages.items.length}
            <EmptyState class="mail-chrome mail-muted" message={t(query.trim() ? "noMatches" : filter === "unread" ? "noUnread" : filter === "favorite" ? "noFavorites" : "noMessages")} />
        {/if}
        <ListView items={messages.items} keyOf={(message) => message.ID}>
            {#snippet row(message)}
                {@const active = selectedMessage
                    ? selectedMessage === JSON.stringify([message.FolderID, message.ID])
                    : selected === message.ID}
                <ListItem class="mail-message-item">
                    <div class="mail-message-line">
                        {#if selectionMode}
                            <label class="mail-message-check">
                                <input type="checkbox" checked={checked.includes(message.ID)} disabled={job.busy || (!checked.includes(message.ID) && checked.length >= maxSelection)} aria-label={t("selectMessage") + ": " + (message.Subject || t("noSubject"))} onchange={() => toggleChecked(message.ID)} />
                            </label>
                        {/if}
                        <MessageRow {message} {locale} {active} comfortable={density === "comfortable"} time={listDate(message.ReceivedAt)} {t} onclick={() => selectionMode ? toggleChecked(message.ID) : open(message)} onkeydown={(event) => {
                            if (event.key === "Escape" && contextId !== undefined) {
                                event.preventDefault();
                                contextId = undefined;
                            } else if (event.key === "ContextMenu" || (event.shiftKey && event.key === "F10")) {
                                event.preventDefault();
                                contextId = message.ID;
                            } else navigate(event);
                        }} oncontextmenu={(event) => { event.preventDefault(); contextId = message.ID; }} />
                        <Button variant="ghost" size="icon" class={["mail-message-menu", message.Flagged && "mail-starred"].filter(Boolean).join(" ")} title={t(message.Flagged ? "favoriteRemove" : "favoriteAdd")} aria-label={t(message.Flagged ? "favoriteRemove" : "favoriteAdd") + ": " + (message.Subject || t("noSubject"))} aria-pressed={!!message.Flagged} disabled={job.busy} onclick={() => favorite(message)}>
                            <Star filled={!!message.Flagged} />
                        </Button>
                        <Button variant="ghost" size="icon" class="mail-message-menu" title={t("messageActions")} aria-label={t("messageActions") + ": " + (message.Subject || t("noSubject"))} aria-expanded={contextId === message.ID} onclick={() => contextId = contextId === message.ID ? undefined : message.ID}>
                            <svg width="16" height="16" viewBox="0 0 16 16" fill="currentColor" aria-hidden="true"><circle cx="3" cy="8" r="1"/><circle cx="8" cy="8" r="1"/><circle cx="13" cy="8" r="1"/></svg>
                        </Button>
                    </div>
                    {#if contextId === message.ID}
                        <div class="mail-message-actions" role="group" aria-label={t("messageActions")}>
                            <Button variant="ghost" disabled={job.busy} onclick={() => mark([message.ID], !message.Unread, message.FolderID)}>{t(message.Unread ? "markRead" : "markUnread")}</Button>
                            <Button variant="ghost" onclick={() => open(message)}>{t("openMessage")}</Button>
                            <Button variant="ghost" onclick={() => contextId = undefined}>{t("closeActions")}</Button>
                        </div>
                    {/if}
                </ListItem>
            {/snippet}
        </ListView>
        {#if messages.next}
            <div class="mail-chrome">
                <Button disabled={messages.loading} onclick={messages.more}>{t("older")}</Button>
            </div>
        {/if}
    </div>
</section>
