<script lang="ts">
    import { language } from "$lib/i18n";
    import { getMobileContext } from "$lib/workbench/mobile/context";
    import { onMount, type Snippet } from "svelte";
    import type { Locale, MailClient } from "../shared/client";
    import { translator } from "../shared/i18n";
    import Button from "../shared/button.svelte";
    import "../shared/mail.css";
    import { connectMail, type MailView } from "./client";

    let { children }: { children: Snippet<[MailClient, Locale, MailView]> } = $props();
    const context = getMobileContext();
    const screen = new AbortController();
    const signal = AbortSignal.any([screen.signal, context.runtime.lifetime.signal]);
    let connection = $state.raw<Awaited<ReturnType<typeof connectMail>>>();
    let failed = $state(false);
    let locale = $derived<Locale>($language === "ru" ? "ru" : "en");
    let t = $derived(translator(locale));

    async function load() {
        failed = false;
        try {
            const result = await connectMail(context, signal);
            if (!signal.aborted) connection = result;
        } catch {
            if (!signal.aborted) failed = true;
        }
    }

    onMount(() => {
        void load();
        return () => screen.abort();
    });
</script>

{#if connection}
    {@render children(connection.client, locale, connection.view)}
{:else if failed}
    <div class="mail-ui mail-touch mail-stack">
        <p class="mail-error" role="alert">{t("connectFailed")}</p>
        <div><Button onclick={load}>{t("retry")}</Button></div>
    </div>
{:else}
    <p class="mail-ui mail-muted" role="status">{t("loading")}</p>
{/if}
