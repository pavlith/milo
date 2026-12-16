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
    import { CollectionView } from "@milo-platform/plugin-ui/view";
    import { DirectoryToolbar } from "@milo-platform/view/layout";
    import { FilterPopover, FilterChips } from "@milo-platform/view/filters";
    import Ellipsis from "@lucide/svelte/icons/ellipsis";
    import CheckSquareIcon from "@lucide/svelte/icons/square-check";
    import RefreshIcon from "@lucide/svelte/icons/refresh-cw";
    import MailIcon from "@lucide/svelte/icons/mail";
    import MailOpenIcon from "@lucide/svelte/icons/mail-open";
    import type { HTMLButtonAttributes } from "svelte/elements";
    import { SelectionCheckbox, SelectionToolbar } from "@milo-platform/view/selection-toolbar";
    import { ActionMenu, EntityActionMenu, type LocalAction } from "@milo-platform/ui/action-menu";
    import { ErrorState } from "@milo-platform/ui/error-state";
    import { InlineStatus } from "@milo-platform/ui/inline-status";
    import { onMount, tick, untrack } from "svelte";
    import { unifiedInboxId, type Density, type Folder, type Locale, type MailClient, type Summary } from "./client";
    import { folderLabel, jobLabel, translator } from "./i18n";
    import { paged } from "@milo-platform/view/pagination";
    import { observeStatus } from "./status.svelte";
    import { Button } from "@milo-platform/ui/button";
    import { SearchInput } from "@milo-platform/ui/search-input";
    import { Segmented } from "@milo-platform/ui/segmented";
    import MessageRow from "./mail-list-item.svelte";
    import Star from "./star-icon.svelte";
    import { listDateFormatter } from "@milo-platform/view/dates";
    import { clearSelection as clearChecked, selectedCount, selectPage, toggleSelection } from "@milo-platform/view/selection";
    import { ListView, ListItem } from "@milo-platform/view/list";

    let {
        client,
        locale,
        folder,
        mobile = false,
        memory,
        selectedMessage,
        onDataChanged,
    }: {
        client: MailClient;
        locale: Locale;
        folder: Folder;
        mobile?: boolean;
        memory?: InboxView;
        onDataChanged?: () => void;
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
    let filterOpen = $state(false);
    let filterTrigger = $state<HTMLButtonElement | null>(null);
    let searchInput = $state<HTMLInputElement | null>(null);
    let selectionTrigger = $state<HTMLButtonElement | null>(null);
    const activeFilters = $derived([
        ...(filter !== "all" ? [{ id: "kind", label: t(filter === "unread" ? "unreadFilter" : "favoriteFilter"), clear: () => changeFilter("all") }] : []),
    ]);
    function resetFilters() {
        searchFor("");
        changeFilter("all");
        if (filterOpen) filterOpen = false;
        else searchInput?.focus();
    }
    function removeFilter(clear: () => void) { clear(); filterTrigger?.focus(); }
    let density = $state<Density>("compact");
    let openingFailed = $state(false);
    let actionFailed = $state<"seenFailed" | "favoriteFailed">();
    let selectionMode = $state(false);
    let checked = $state<number[]>([]);
    let menuItem = $state.raw<Summary>();
    let menu = $state<ActionMenu>();
    let surface: HTMLElement;
    function actionsFor(message: Summary, icons = true): LocalAction[] {
        return [
            { id: "read", label: t(message.Unread ? "markRead" : "markUnread"), disabled: job.busy,
                glyph: icons ? (message.Unread ? MailOpenIcon : MailIcon) : undefined,
                run: () => mark([message.ID], !message.Unread, message.FolderID) },
            { id: "open", label: t("openMessage"), glyph: icons ? MailOpenIcon : undefined, run: () => open(message) },
        ];
    }

    function showMenu(message: Summary, origin: HTMLElement) {
        menuItem = message;
        menu?.show(origin);
    }
    const maxSelection = 20;
    let selected = $state<number | undefined>(untrack(() => memory?.selectedId));
    let scroll = $state<HTMLDivElement>();
    let timer: ReturnType<typeof setTimeout> | undefined;
    let restorePending = !!untrack(() => memory);
    let disposed = false;

    const messages = paged(
        (before, signal) => client.messages(folder.id, query, before, filter === "unread", filter === "favorite", signal),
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

    let reported: string | undefined;
    $effect(() => {
        if (ownJob?.state === "done" && ownJob.id && ownJob.id !== reported) {
            reported = ownJob.id;
            onDataChanged?.();
        }
    });

    function clearSelection() {
        checked = clearChecked();
        selectionMode = false;
    }
    function finishSelection() {
        clearSelection();
        (messages.items.length ? selectionTrigger : searchInput)?.focus();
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
    }

    async function favorite(message: Summary) {
        actionFailed = undefined;
        const ok = await job.start("favorite", { folderId: message.FolderID, ids: JSON.stringify([message.ID]), favorite: String(!message.Flagged) });
        if (!disposed && !ok) actionFailed = "favoriteFailed";
    }

    $effect(() => {
        if (ownJob?.state === "done" && ownJob.kind === "seen") {
            checked = clearChecked();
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
    data-density={mobile ? "touch" : density === "comfortable" ? "comfortable" : undefined}
    class={["mail-ui milo-form mail-workspace", mobile && "mail-touch", density === "comfortable" && "mail-comfortable"]}
    aria-label={folderLabel(t, folder)} tabindex="-1" bind:this={surface}
>
    <header class="mail-toolbar">
        {#if mobile}
            <DirectoryToolbar label={t("messageActions")} primary={messageFilters} actions={commands} />
            {@render searchControl()}
        {:else}
            <DirectoryToolbar label={t("messageActions")} search={searchControl} filters={directoryFilters} actions={commands} />
            <FilterChips label={t("messageFilter")} filters={activeFilters}
                removeLabel={label => t("removeFilter") + " · " + label}
                resetLabel={t("resetFilters")} reset={resetFilters} onRemove={removeFilter} />
        {/if}
        {#if selectionMode}
            <SelectionToolbar label={t("selectMessages")} count={selectedCount(checked)} limit={maxSelection}
                selectedLabel={(count) => t("selectedMessages", count)}
                selectLabel={mobile ? t("selectPage") : t("selectFirst", Math.min(messages.items.length, maxSelection))}
                clearLabel={t("clearSelection")}
                variant="ghost" busy={job.busy} pageAvailable={!!messages.items.length}
                selectPage={() => { checked = selectPage(messages.items, (item) => item.ID, maxSelection); }}
                clear={() => { checked = clearChecked(); }}>
                {#snippet actions(disabled)}
                    {#if !mobile}<Button variant="ghost" disabled={job.busy} onclick={finishSelection}>{t("exitSelection")}</Button>{/if}
                    <Button variant="ghost" {disabled} onclick={() => mark([...checked], false)}>{t("markRead")}</Button>
                    <Button variant="ghost" {disabled} onclick={() => mark([...checked], true)}>{t("markUnread")}</Button>
                {/snippet}
            </SelectionToolbar>
        {/if}
        {#if actionFailed || ownJob?.state === "failed"}
            <ErrorState message={t(actionFailed ?? jobLabel(ownJob))} />
        {:else if job.pending === "seen" || job.pending === "favorite" || ownJob?.state === "running"}
            <InlineStatus message={t((job.pending ?? ownJob?.kind) === "favorite" ? "favoriteRunning" : "seenRunning")} />
        {/if}
        {#if job.rejected === "sync" || job.rejected === "cancel"}
            <ErrorState class="mail-error" message={t(job.rejected === "cancel" ? "cancelFailed" : "syncStartFailed")} />
        {:else if job.current?.kind === "sync" && job.current.accountId === folder.accountId}
            <InlineStatus tone={job.current.state === "failed" ? "error" : "muted"} message={t(jobLabel(job.current))} />
        {/if}
    </header>

    <div class={mobile ? "" : "mail-scroll"} bind:this={scroll}>
        {#if openingFailed}<ErrorState class="mail-chrome" message={t("openFailed")} />{/if}
        <CollectionView page={messages} class={messages.failed ? "mail-chrome mail-error" : "mail-chrome mail-muted"}
            loading={t("loading")} failed={t("messagesFailed")}
            empty={t(filter === "unread" ? "noUnread" : filter === "favorite" ? "noFavorites" : "noMessages")}
            searching={!!search.trim()} noResults={t("noMatches")}
            emptyAction={!mobile && (search.trim() || activeFilters.length) ? resetFilterAction : undefined}>
            {#snippet retryMore()}<Button variant="outline" onclick={messages.retry}>{t("retry")}</Button>{/snippet}
            {#snippet retry()}<div class="mail-chrome"><Button variant="outline" onclick={refresh}>{t("retry")}</Button></div>{/snippet}
            <ListView items={messages.items} keyOf={(message) => message.ID}>
                {#snippet row(message)}
                    {@const active = selectedMessage
                        ? selectedMessage === JSON.stringify([message.FolderID, message.ID])
                        : selected === message.ID}
                    <ListItem class="mail-message-item" interactive selected={active || checked.includes(message.ID)}>
                        <div class="mail-message-line">
                            {#if selectionMode}
                                <label class="mail-message-check">
                                    <SelectionCheckbox bind:value={checked} id={message.ID} limit={maxSelection} disabled={job.busy} label={t("selectMessage") + ": " + (message.Subject || t("noSubject"))} />
                                </label>
                            {/if}
                            {#if mobile}
                                <MessageRow {message} {locale} {active} comfortable={density === "comfortable"} time={listDate(message.ReceivedAt)} {t} onclick={() => selectionMode ? toggleChecked(message.ID) : open(message)} onkeydown={(event) => {
                                    if (event.key === "ContextMenu" || (event.shiftKey && event.key === "F10")) {
                                        event.preventDefault();
                                        showMenu(message, event.currentTarget);
                                    } else navigate(event);
                                }} oncontextmenu={(event) => { event.preventDefault(); showMenu(message, event.currentTarget); }} />
                            {:else}
                                {#snippet target(props: HTMLButtonAttributes)}
                                    <MessageRow button={props} {message} {locale} {active} comfortable={density === "comfortable"}
                                        pressed={selectionMode ? checked.includes(message.ID) : undefined}
                                        time={listDate(message.ReceivedAt)} {t} onclick={() => selectionMode ? toggleChecked(message.ID) : open(message)}
                                        onkeydown={(event) => {
                                            props.onkeydown?.(event);
                                            if (!event.defaultPrevented) navigate(event);
                                        }} />
                                {/snippet}
                                <EntityActionMenu label={t("messageActions")} actions={actionsFor(message)} {target} />
                            {/if}
                            <Button variant="ghost" size="icon" class={["mail-message-menu", message.Flagged && "mail-starred"].filter(Boolean).join(" ")} title={t(message.Flagged ? "favoriteRemove" : "favoriteAdd")} aria-label={t(message.Flagged ? "favoriteRemove" : "favoriteAdd") + ": " + (message.Subject || t("noSubject"))} aria-pressed={!!message.Flagged} disabled={job.busy} onclick={() => favorite(message)}>
                                <Star filled={!!message.Flagged} />
                            </Button>
                            {#if mobile}
                                <Button variant="ghost" size="icon" class="mail-message-menu" title={t("messageActions")} aria-label={t("messageActions") + ": " + (message.Subject || t("noSubject"))} aria-haspopup="dialog" onclick={(event: MouseEvent & { currentTarget: HTMLElement }) => showMenu(message, event.currentTarget)}>
                                    <Ellipsis aria-hidden="true" />
                                </Button>
                            {:else}
                                <EntityActionMenu class="mail-message-menu" label={t("messageActions") + " · " + (message.Subject || t("noSubject"))} actions={actionsFor(message)} />
                            {/if}
                        </div>
                    </ListItem>
                {/snippet}
            </ListView>
            {#snippet pagination()}
                {#if messages.next}
                    <div class="mail-chrome">
                        <Button variant="outline" disabled={messages.loading} onclick={messages.more}>{t("older")}</Button>
                    </div>
                {/if}
            {/snippet}
        </CollectionView>
    </div>
    {#if mobile}<ActionMenu bind:this={menu} label={t("messageActions")} context={menuItem?.Subject || t("noSubject")}
        closeLabel={t("closeActions")} groups={menuItem ? [{ id: "message", actions: actionsFor(menuItem, false) }] : []} sheet={mobile} fallback={() => surface} onError={(_error, action) => {
            if (action.id === "open") openingFailed = true;
            else actionFailed = "seenFailed";
        }} />{/if}
</section>

{#snippet searchControl()}
    <SearchInput bind:ref={searchInput} value={search} label={t(mobile ? "search" : "filterInFolder")} clearLabel={t("clearSearch")} change={searchFor} />
{/snippet}
{#snippet resetFilterAction()}
    <Button variant="outline" onclick={resetFilters}>{t("resetFilters")}</Button>
{/snippet}
{#snippet directoryFilters()}
    <FilterPopover bind:open={filterOpen} bind:ref={filterTrigger} label={t("messageFilter")} count={activeFilters.length}>
        {@render messageFilters()}
        {#if activeFilters.length || search.trim()}{@render resetFilterAction()}{/if}
    </FilterPopover>
{/snippet}
{#snippet messageFilters()}
    <Segmented options={filters} value={filter} label={t("messageFilter")} change={changeFilter} />
{/snippet}
{#snippet commands()}
    {#if !unified}
        {#if mobile}
            <Button variant="ghost" aria-pressed={selectionMode} disabled={job.busy} onclick={() => selectionMode ? clearSelection() : selectionMode = true}>{t(selectionMode ? "clearSelection" : "selectMessages")}</Button>
        {:else}
            <Button bind:ref={selectionTrigger} variant="ghost" size="icon" aria-label={t("selectMessages")} title={t("selectMessages")}
                aria-pressed={selectionMode} disabled={job.busy || (!messages.items.length && !selectionMode)}
                onclick={() => selectionMode ? clearSelection() : selectionMode = true}><CheckSquareIcon aria-hidden="true" /></Button>
        {/if}
    {/if}
    <Button variant="ghost" size="icon" title={t("refresh")} aria-label={t("refresh")} disabled={messages.loading} onclick={refresh}>
        <RefreshIcon aria-hidden="true" />
    </Button>
    {#if folder.remote}
        {#if job.current?.kind === "sync" && job.current.accountId === folder.accountId && job.current.state === "running"}
            <Button variant="outline" disabled={!!job.pending} onclick={job.cancel}>{t("cancelSync")}</Button>
        {:else}
            <Button variant="outline" disabled={job.busy} onclick={() => job.start("sync", { account: folder.accountId, folder: folder.id })}>
                {t("syncFolder")}
            </Button>
        {/if}
    {/if}
{/snippet}
