<script lang="ts">
    import { onMount } from "svelte";
    import type { Locale, MailClient, Message } from "./client";
    import { addressLabel, dateFormatter, translator } from "./i18n";
    import { latestRequest } from "./pagination";
    import Button from "./button.svelte";

    let {
        client,
        resource,
        locale,
        mobile = false,
    }: {
        client: MailClient;
        resource?: string;
        locale: Locale;
        mobile?: boolean;
    } = $props();

    let t = $derived(translator(locale));
    let date = $derived(dateFormatter(locale));
    let message = $state.raw<Message>();
    let failed = $state(false);
    const request = latestRequest();

    async function load() {
        const current = request.begin();
        failed = false;
        try {
            const result = await client.message(resource);
            if (current()) message = result;
        } catch {
            if (current()) failed = true;
        }
    }

    onMount(() => {
        void load();
        return request.invalidate;
    });
</script>

<div class={["mail-ui mail-reading", mobile && "mail-touch"]}>
    {#if message}
        <article>
            <header>
                <h1>{message.Subject || t("noSubject")}</h1>
                <p>{addressLabel(t, message.From)}</p>
                {#if message.ReceivedAt}
                    <time class="mail-muted" datetime={new Date(message.ReceivedAt * 1000).toISOString()}>
                        {date(message.ReceivedAt)}
                    </time>
                {/if}
            </header>
            <p class="mail-body">{message.TextBody || t("emptyBody")}</p>
        </article>
    {:else if failed}
        <div class="mail-chrome mail-stack">
            <p class="mail-error" role="alert">{t("messageFailed")}</p>
            <div><Button onclick={load}>{t("retry")}</Button></div>
        </div>
    {:else}
        <p class="mail-chrome mail-muted" role="status">{t("loading")}</p>
    {/if}
</div>
