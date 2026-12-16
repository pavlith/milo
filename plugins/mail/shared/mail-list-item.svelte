<script lang="ts">
    import type { HTMLButtonAttributes } from "svelte/elements";
    import type { Locale, Summary } from "./client";
    import { dateFormatter, type Translate } from "./i18n";
    import { senderParts } from "./presentation";

    let { message, locale, active, comfortable, time, t, onclick, onkeydown, oncontextmenu, button, pressed }: {
        message: Summary; locale: Locale; active: boolean; comfortable: boolean; time: string; t: Translate;
        onclick: () => void; onkeydown: (event: KeyboardEvent & { currentTarget: HTMLButtonElement }) => void;
        oncontextmenu?: HTMLButtonAttributes["oncontextmenu"];
        button?: HTMLButtonAttributes;
        pressed?: boolean;
    } = $props();
    let sender = $derived(senderParts(message.From));
</script>
<button type="button" {...button} class="mail-row" data-unread={message.Unread || undefined} data-selected={active || undefined}
    aria-current={active ? "true" : undefined} aria-pressed={pressed} {onclick} {onkeydown} oncontextmenu={oncontextmenu ?? button?.oncontextmenu}>
    <span class="mail-sender">
        <span class="mail-dot" aria-hidden="true"></span>
        {#if message.Unread}<span class="mail-sr-only">{t("unread")}</span>{/if}
        <span class="mail-clip" title={message.From}>{sender.name || sender.address || t("unknownSender")}</span>
    </span>
    {#if message.ReceivedAt}
        <time class="mail-muted" datetime={new Date(message.ReceivedAt * 1000).toISOString()} title={dateFormatter(locale)(message.ReceivedAt)}>{time}</time>
    {/if}
    {#if message.AccountAddress}<span class="mail-message-account mail-clip" title={message.AccountAddress}>{message.AccountAddress}</span>{/if}
    <span class="mail-subject mail-clip">{message.Subject || t("noSubject")}</span>
    {#if comfortable && message.Preview}<span class="mail-preview">{message.Preview}</span>{/if}
</button>
