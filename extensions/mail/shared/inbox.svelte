<script module lang="ts">
    export interface InboxView {
        search: string;
        unreadOnly?: boolean;
        pages: number;
        scroll: number;
        selectedId?: number;
    }
</script>

<script lang="ts">
    import { onMount, tick, untrack } from "svelte";
    import type { Density, Folder, Locale, MailClient, Summary } from "./client";
    import { folderLabel, jobLabel, translator } from "./i18n";
    import { paged } from "./pages.svelte";
    import { observeStatus } from "./status.svelte";
    import Button from "./button.svelte";
    import SearchInput from "../../../sdk/typescript/ui/search-input.svelte";
    import Segmented from "../../../sdk/typescript/ui/segmented.svelte";
    import MessageRow from "./mail-list-item.svelte";
    import { listDateFormatter } from "./presentation";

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
    let filter = $state<"all" | "unread">(untrack(() => memory?.unreadOnly ? "unread" : "all"));
    let now = $state(Date.now());
    let listDate = $derived(listDateFormatter(locale, now));
    let filters = $derived([{ value: "all" as const, label: t("allMail") }, { value: "unread" as const, label: t("unreadFilter") }]);
    let search = $state(untrack(() => memory?.search ?? ""));
    let query = $state(untrack(() => search));
    let density = $state<Density>("compact");
    let openingFailed = $state(false);
    let selected = $state<number | undefined>(untrack(() => memory?.selectedId));
    let scroll = $state<HTMLDivElement>();
    let timer: ReturnType<typeof setTimeout> | undefined;
    let restorePending = !!untrack(() => memory);
    let disposed = false;

    const messages = paged(
        (before) => client.messages(folder.id, query, before, filter === "unread"),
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

    function changeFilter(value: "all" | "unread") {
        if (filter === value) return;
        filter = value;
        clearTimeout(timer);
        timer = undefined;
        query = search.trim();
        restorePending = false;
        messages.invalidate(true);
        const element = scrollElement();
        if (element) element.scrollTop = 0;
        if (memory) memory.unreadOnly = value === "unread";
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
                <Button variant="ghost" size="icon" title={t("refresh")} aria-label={t("refresh")} disabled={messages.loading} onclick={refresh}>
                    <svg width="16" height="16" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.4" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true"><path d="M13.5 7A5.5 5.5 0 0 0 4 3.8L2 6m0 0V2m0 4h4m-3.5 3A5.5 5.5 0 0 0 12 12.2l2-2.2m0 0v4m0-4h-4"/></svg>
                </Button>
                {#if folder.remote}
                    {#if job.current?.kind === "sync" && job.current.accountId === folder.accountId && job.current.state === "running"}
                        <Button disabled={!!job.pending} onclick={job.cancel}>{t("cancelSync")}</Button>
                    {:else}
                        <Button disabled={job.busy} onclick={() => job.start("sync", { account: folder.accountId })}>
                            {t("sync")}
                        </Button>
                    {/if}
                {/if}
            </div>
        </div>
        <SearchInput value={search} label={t("search")} clearLabel={t("clearSearch")} change={searchFor} />
        {#if job.rejected}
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
            <p class="mail-chrome mail-muted" role="status">{t("loading")}</p>
        {:else if !messages.items.length}
            <p class="mail-chrome mail-muted">{t(query.trim() ? "noMatches" : filter === "unread" ? "noUnread" : "noMessages")}</p>
        {/if}
        <ul>
            {#each messages.items as message (message.ID)}
                {@const active = selectedMessage
                    ? selectedMessage === JSON.stringify([folder.id, message.ID])
                    : selected === message.ID}
                <li>
                    <MessageRow {message} {locale} {active} comfortable={density === "comfortable"} time={listDate(message.ReceivedAt)} {t} onclick={() => open(message)} onkeydown={navigate} />
                </li>
            {/each}
        </ul>
        {#if messages.next}
            <div class="mail-chrome">
                <Button disabled={messages.loading} onclick={messages.more}>{t("older")}</Button>
            </div>
        {/if}
    </div>
</section>
