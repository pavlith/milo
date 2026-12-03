<script lang="ts">
    import { nativeExtensions } from "$lib/platform/extensions";
    import { withSignal } from "$lib/modules/backend-catalog";
    import { getMobileContext } from "$lib/workbench/mobile/context";
    import type { EditorRendererProps } from "$lib/editors/registry";
    import { onMount } from "svelte";
    import { Button } from "$lib/components/ui/button";

    const { tab }: EditorRendererProps = $props();
    const { runtime: { actions, lifetime } } = getMobileContext();
    const screen = new AbortController();
    const signal = AbortSignal.any([screen.signal, lifetime.signal]);
    const owner = "pavlith.mail";
    let session = "";
    type Folder = { id: string; accountId: string; address: string; name: string };
    type FolderPage = { folders: Folder[]; next: string };
    type Summary = { ID: number; FolderID: string; UID: number; Subject: string; From: string; ReceivedAt: number; Unread: boolean };
    type Message = Summary & { TextBody: string };
    type Page = { Messages: Summary[]; NextBeforeID: number };

    let connected = $state(false);
    let folders = $state<Folder[]>([]);
    let folderCursor = $state("");
    let folder = $state("");
    let messages = $state<Summary[]>([]);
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
        const page = await query<FolderPage>("pavlith.mail.folders", { after: append ? folderCursor : "", limit: 30 });
        if (!alive) return;
        folders = append ? [...folders, ...page.folders] : page.folders;
        folderCursor = page.next;
        if (!folders.some((item) => item.id === folder)) {
            folder = folders[0]?.id ?? "";
            messages = [];
            cursor = 0;
            selected = undefined;
            if (folder) await readMessages();
        }
    }

    async function readMessages(append = false) {
        if (!folder) return;
        const page = await query<Page>("pavlith.mail.messages", { folderId: folder, beforeId: append ? cursor : 0, limit: 30 });
        if (!alive) return;
        messages = append ? [...messages, ...page.Messages] : page.Messages;
        cursor = page.NextBeforeID;
    }

    function chooseFolder(id: string) {
        void run(async () => {
            folder = id;
            selected = undefined;
            messages = [];
            cursor = 0;
            await readMessages();
        });
    }

    function openMessage(id: number) {
        void run(async () => {
            const message = await query<Message>("pavlith.mail.message", { folderId: folder, id });
            if (alive) selected = message;
        });
    }

    function loadDemo() {
        void run(async () => {
            if (!(await actions.invoke({ id: "pavlith.mail.demo" }, owner, { signal }))) throw new Error("Demo action failed");
            if (alive) await readFolders();
        });
    }

    async function query<T>(id: string, input: Record<string, unknown>): Promise<T> {
        const server = await nativeExtensions.connect();
        const reply = await withSignal(signal, () =>
            server.Call(owner, session, "data.query", JSON.stringify({ id, input }))
        );
        if (reply.error) throw new Error(reply.error.message);
        return JSON.parse(reply.json) as T;
    }

    onMount(() => {
        void run(async () => {
            const server = await nativeExtensions.connect();
            const lease = await withSignal(signal, () => server.Active(owner));
            if (!alive || signal.aborted) return;
            session = lease.session;
            connected = true;
            await readFolders();
        });
        return () => { alive = false; screen.abort(); };
    });
</script>

{#if connected}
    <section aria-label={tab.title} class="grid gap-3 text-sm">
        <header class="flex flex-wrap items-center justify-between gap-2">
            <h1 class="text-xl font-semibold">Mail</h1>
            <Button disabled={busy} onclick={() => void run(async () => { await readFolders(); if (folder) await readMessages(); })}>Refresh</Button>
        </header>
        {#if error}<p role="alert" class="rounded-md border p-2">{error}</p>{/if}
        {#if busy}<p role="status">Loading…</p>{/if}
        {#if !folders.length && !busy}
            <p>No mail accounts. Create a local demonstration mailbox to try the interface.</p>
            <div><Button onclick={loadDemo}>Create demo mailbox</Button></div>
        {:else if folders.length}
            <div class="grid gap-3">
                <nav aria-label="Folders" class="flex flex-wrap gap-2">
                    {#each folders as item (item.id)}
                        <button class="min-h-11 rounded-md border px-3 py-2 text-left" aria-pressed={folder === item.id} disabled={busy} onclick={() => chooseFolder(item.id)}>
                            <span class="block font-medium">{item.name}</span>
                            <span class="block truncate text-xs opacity-70">{item.address}</span>
                        </button>
                    {/each}
                    {#if folderCursor}<Button disabled={busy} onclick={() => void run(() => readFolders(true))}>More folders</Button>{/if}
                </nav>
                <div class="grid content-start gap-2">
                    {#if selected}
                        <div><Button disabled={busy} onclick={() => selected = undefined}>Back to messages</Button></div>
                        <article class="grid gap-2 rounded-md border p-3">
                            <h2 class="text-lg font-semibold">{selected.Subject || "(No subject)"}</h2>
                            <p>{selected.From}</p>
                            <p class="whitespace-pre-wrap break-words">{selected.TextBody}</p>
                        </article>
                    {:else}
                        {#each messages as message (message.ID)}
                            <button disabled={busy} class="grid min-h-14 gap-1 rounded-md border p-3 text-left" onclick={() => openMessage(message.ID)}>
                                <span class:font-semibold={message.Unread}>{message.Subject || "(No subject)"}</span>
                                <span class="truncate text-xs opacity-70">{message.From}</span>
                            </button>
                        {:else}
                            {#if !busy}<p>No messages in this folder.</p>{/if}
                        {/each}
                        {#if cursor}<Button disabled={busy} onclick={() => void run(() => readMessages(true))}>More messages</Button>{/if}
                    {/if}
                </div>
            </div>
        {/if}
    </section>
{:else if error}
    <p role="alert">{error}</p>
{:else}
    <p role="status">Connecting…</p>
{/if}
