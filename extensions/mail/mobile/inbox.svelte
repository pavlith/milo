<script lang="ts">
    import { getMobileContext } from "$lib/workbench/mobile/context";
    import type { EditorRendererProps } from "$lib/editors/registry";
    import { onMount } from "svelte";
    import { Button } from "$lib/components/ui/button";
    import Accounts from "../accounts.svelte";
    import { openMessageAction, type MessageSummary } from "../message";
    import { connectMail, owner } from "./client";

    const { tab }: EditorRendererProps = $props();
    const { runtime: { actions, lifetime } } = getMobileContext();
    const screen = new AbortController();
    const signal = AbortSignal.any([screen.signal, lifetime.signal]);
    let query = $state.raw<Awaited<ReturnType<typeof connectMail>>>();
    type Folder = { id: string; accountId: string; address: string; name: string };
    type FolderPage = { folders: Folder[]; next: string };
    type Page = { Messages: MessageSummary[]; NextBeforeID: number };

    let folders = $state<Folder[]>([]);
    let folderCursor = $state("");
    let folder = $state("");
    let messages = $state<MessageSummary[]>([]);
    let cursor = $state(0);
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
        const page = await query!<FolderPage>("pavlith.mail.folders", { after: append ? folderCursor : "", limit: 30 });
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
        const page = await query!<Page>("pavlith.mail.messages", { folderId: folder, beforeId: append ? cursor : 0, limit: 30 });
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
            if (!(await actions.invoke(openMessageAction(message), owner, { signal }))) throw new Error("Unable to open message");
        });
    }

    function loadDemo() {
        void run(async () => {
            if (!(await actions.invoke({ id: "pavlith.mail.demo" }, owner, { signal }))) throw new Error("Demo action failed");
            if (alive) await readFolders();
        });
    }

    onMount(() => {
        void run(async () => {
            query = await connectMail(signal);
            if (!alive || signal.aborted) return;
            await readFolders();
        });
        return () => { alive = false; screen.abort(); };
    });
</script>

{#if query}
    <section aria-label={tab.title} class="grid gap-3 text-sm">
        <header class="flex flex-wrap items-center justify-between gap-2">
            <h1 class="text-xl font-semibold">Mail</h1>
            <Button disabled={busy} onclick={() => void run(async () => { await readFolders(); if (folder) await readMessages(); })}>Refresh</Button>
        </header>
        <Accounts {query} invoke={(ref) => actions.invoke(ref, owner, { signal })} onSynced={(id) => void run(async () => {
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
                    {#each messages as message (message.ID)}
                        <button disabled={busy} class="grid min-h-14 gap-1 rounded-md border p-3 text-left" onclick={() => openMessage(message)}>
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
    <p role="alert">{error}</p>
{:else}
    <p role="status">Connecting…</p>
{/if}
