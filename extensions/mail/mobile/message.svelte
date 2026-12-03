<script lang="ts">
    import type { EditorRendererProps } from "$lib/editors/registry";
    import { getMobileContext } from "$lib/workbench/mobile/context";
    import { onMount } from "svelte";
    import { messageQuery, type Message } from "../message";
    import { connectMail } from "./client";

    const { tab }: EditorRendererProps = $props();
    const { runtime: { lifetime } } = getMobileContext();
    let message = $state<Message>();
    let error = $state("");

    onMount(() => {
        const screen = new AbortController();
        const signal = AbortSignal.any([screen.signal, lifetime.signal]);
        const resource = tab.resource;
        void connectMail(signal).then(async (query) => {
            const result = await query<Message>("pavlith.mail.message", messageQuery(resource));
            if (!signal.aborted) message = result;
        }).catch((cause) => {
            if (!signal.aborted) error = cause instanceof Error ? cause.message : "Unable to read message";
        });
        return () => screen.abort();
    });
</script>

{#if message}
    <article class="grid gap-2 text-sm">
        <h1 class="text-xl font-semibold break-words">{message.Subject || "(No subject)"}</h1>
        <p class="break-words">{message.From}</p>
        <p class="whitespace-pre-wrap break-words">{message.TextBody}</p>
    </article>
{:else if error}
    <p role="alert" class="text-sm">{error}</p>
{:else}
    <p role="status" class="text-sm">Loading…</p>
{/if}
