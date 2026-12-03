<script module lang="ts">
    export interface InboxView {
        search: string;
        pages: number;
        scroll: number;
        selectedId?: number;
    }
</script>

<script lang="ts">
    import { onMount, tick, untrack } from "svelte";
    import type { Density, Folder, Locale, MailClient, Summary } from "./client";
    import { addressLabel, dateFormatter, folderLabel, jobLabel, translator } from "./i18n";
    import { paged } from "./pages.svelte";
    import { observeStatus } from "./status.svelte";
    import Button from "./button.svelte";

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
    let date = $derived(dateFormatter(locale, true));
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
        (before) => client.messages(folder.id, query, before),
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

    async function open(message: Summary) {
        openingFailed = false;
        if (memory) {
            memory.search = search;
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
        return () => {
            disposed = true;
            clearTimeout(timer);
            messages.invalidate();
        };
    });
</script>

<section
    class={["mail-ui mail-workspace", mobile && "mail-touch", density === "comfortable" && "mail-comfortable"]}
    aria-label={folderLabel(t, folder.name)}
>
    <header class="mail-toolbar">
        <div class="mail-flex">
            {#if !mobile}<h1 class="mail-clip" title={folder.address}>{folderLabel(t, folder.name)}</h1>{/if}
            <div class="mail-flex">
                <Button variant="ghost" disabled={messages.loading} onclick={refresh}>{t("refresh")}</Button>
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
        <input
            type="search"
            value={search}
            maxlength="64"
            aria-label={t("search")}
            placeholder={t("search")}
            oninput={(event) => searchFor(event.currentTarget.value)}
        />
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
            <p class="mail-chrome mail-muted">{t(query.trim() ? "noMatches" : "noMessages")}</p>
        {/if}
        <ul>
            {#each messages.items as message (message.ID)}
                {@const active = selectedMessage
                    ? selectedMessage === JSON.stringify([folder.id, message.ID])
                    : selected === message.ID}
                <li>
                    <button
                        class="mail-row"
                        data-unread={message.Unread || undefined}
                        data-selected={active || undefined}
                        aria-current={active ? "true" : undefined}
                        onclick={() => open(message)}
                    >
                        <span class="mail-sender">
                            <span class="mail-dot" aria-label={message.Unread ? t("unread") : undefined}></span>
                            <span class="mail-clip">{addressLabel(t, message.From)}</span>
                        </span>
                        <time class="mail-muted">{date(message.ReceivedAt)}</time>
                        <span class="mail-subject mail-clip">{message.Subject || t("noSubject")}</span>
                    </button>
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
