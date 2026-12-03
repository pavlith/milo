<script lang="ts">
    import { connect } from "@milo-platform/extension-ui";
    import { onMount } from "svelte";
    import { messageQuery, openMessageAction, type Message, type MessageSummary } from "../../message";
    import Accounts from "../../accounts.svelte";
    import Button from "./ui/button.svelte";

    type Bridge = Awaited<ReturnType<typeof connect>>;
    type Folder = { id: string; accountId: string; address: string; name: string };
    type FolderPage = { folders: Folder[]; next: string };
    type Page = { Messages: MessageSummary[]; NextBeforeID: number };

    let bridge = $state.raw<Bridge>();
    let folders = $state<Folder[]>([]);
    let folderCursor = $state("");
    let folder = $state("");
    let messages = $state<MessageSummary[]>([]);
    let cursor = $state(0);
    let selected = $state<Message>();
    let busy = $state(false);
    let error = $state("");
    let alive = true;

    async function run(work: () => Promise<void>) {
        if (busy || !alive) return;
        busy = true;
        error = "";
        try {
            await work();
        } catch (cause) {
            if (alive) error = cause instanceof Error ? cause.message : "Mail request failed";
        } finally {
            if (alive) busy = false;
        }
    }

    async function readFolders(append = false) {
        const page = await bridge!.query<FolderPage>("pavlith.mail.folders", { after: append ? folderCursor : "", limit: 30 });
        if (!alive) return;
        folders = append ? [...folders, ...page.folders] : page.folders;
        folderCursor = page.next;
        if (!folders.some((item) => item.id === folder)) {
            folder = folders[0]?.id ?? "";
            messages = [];
            cursor = 0;
            if (folder) await readMessages();
        }
    }

    async function readMessages(append = false) {
        if (!folder) return;
        const page = await bridge!.query<Page>("pavlith.mail.messages", { folderId: folder, beforeId: append ? cursor : 0, limit: 30 });
        if (!alive) return;
        messages = append ? [...messages, ...page.Messages] : page.Messages;
        cursor = page.NextBeforeID;
    }

    function chooseFolder(id: string) {
        void run(async () => {
            folder = id;
            messages = [];
            cursor = 0;
            await readMessages();
        });
    }

    function openMessage(message: MessageSummary) {
        void run(async () => {
            if (!(await bridge!.invoke(openMessageAction(message)))) throw new Error("Unable to open message");
        });
    }

    function loadDemo() {
        void run(async () => {
            if (!(await bridge!.invoke({ id: "pavlith.mail.demo" }))) throw new Error("Demo action failed");
            if (alive) await readFolders();
        });
    }

    onMount(() => {
        void connect().then((connected) => {
            if (!alive) { connected.close(); return; }
            bridge = connected;
            document.documentElement.classList.toggle("dark", connected.surface.theme === "dark");
            if (connected.surface.resource !== undefined) {
                void run(async () => {
                    const message = await connected.query<Message>("pavlith.mail.message", messageQuery(connected.surface.resource));
                    if (alive) selected = message;
                });
            } else if (connected.surface.kind === "editor") {
                void run(() => readFolders());
            }
        }).catch((cause) => { if (alive) error = String(cause); });
        return () => { alive = false; bridge?.close(); };
    });
</script>

{#if bridge?.surface.kind === "view"}
    <section class="grid justify-items-start gap-3 p-3 text-sm">
        <p>Browse local messages.</p>
        <Button onclick={() => void run(async () => { await bridge!.invoke({ id: "pavlith.mail.open" }); })}>Open Mail</Button>
        {#if error}<p role="alert">{error}</p>{/if}
    </section>
{:else if bridge?.surface.resource !== undefined}
    {#if selected}
        <article class="grid gap-2 p-3 text-sm">
            <h1 class="text-xl font-semibold break-words">{selected.Subject || "(No subject)"}</h1>
            <p class="break-words">{selected.From}</p>
            <p class="whitespace-pre-wrap break-words">{selected.TextBody}</p>
        </article>
    {:else if error}
        <p role="alert" class="p-3 text-sm">{error}</p>
    {:else}
        <p role="status" class="p-3 text-sm">Loading…</p>
    {/if}
{:else if bridge?.surface.kind === "editor"}
    <section class="grid gap-3 p-3 text-sm">
        <header class="flex flex-wrap items-center justify-between gap-2">
            <h1 class="text-xl font-semibold">Mail</h1>
            <Button disabled={busy} onclick={() => void run(async () => { await readFolders(); if (folder) await readMessages(); })}>Refresh</Button>
        </header>
        <Accounts query={bridge.query} invoke={bridge.invoke} onSynced={(id) => void run(async () => {
            folder = id;
            await readFolders();
            if (folder === id) await readMessages();
        })}>
            {#snippet button(label, options)}<Button {...options}>{label}</Button>{/snippet}
        </Accounts>
        {#if error}<p role="alert" class="rounded-md border p-2">{error}</p>{/if}
        {#if busy}<p role="status">Loading…</p>{/if}
        {#if !folders.length && !busy}
            <p>No mail accounts. Create a local demonstration mailbox to try the interface.</p>
            <div><Button onclick={loadDemo}>Create demo mailbox</Button></div>
        {:else if folders.length}
            <div class="grid gap-3 sm:grid-cols-[minmax(130px,1fr)_minmax(220px,2fr)]">
                <nav aria-label="Folders" class="grid content-start gap-1">
                    {#each folders as item (item.id)}
                        <button class="rounded-md border px-3 py-2 text-left hover:opacity-70" aria-pressed={folder === item.id} disabled={busy} onclick={() => chooseFolder(item.id)}>
                            <span class="block font-medium">{item.name}</span>
                            <span class="block truncate text-xs opacity-70">{item.address}</span>
                        </button>
                    {/each}
                    {#if folderCursor}<Button disabled={busy} onclick={() => void run(() => readFolders(true))}>More folders</Button>{/if}
                </nav>
                <div class="grid content-start gap-2">
                    {#each messages as message (message.ID)}
                        <button disabled={busy} class="grid gap-1 rounded-md border p-3 text-left hover:opacity-70" onclick={() => openMessage(message)}>
                            <span class:font-semibold={message.Unread}>{message.Subject || "(No subject)"}</span>
                            <span class="truncate text-xs opacity-70">{message.From}</span>
                        </button>
                    {:else}
                        {#if !busy}<p>No messages in this folder.</p>{/if}
                    {/each}
                    {#if cursor}<Button disabled={busy} onclick={() => void run(() => readMessages(true))}>More messages</Button>{/if}
                </div>
            </div>
        {/if}
    </section>
{:else if error}
    <p role="alert" class="p-3 text-sm">{error}</p>
{:else}
    <p role="status" class="p-3 text-sm">Connecting…</p>
{/if}
