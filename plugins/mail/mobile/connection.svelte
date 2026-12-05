<script lang="ts">
    import type { Snippet } from "svelte";
    import { getMobileContext } from "$lib/workbench/mobile/context";
    import ExtensionSurface from "$lib/workbench/mobile/extension-surface.svelte";
    import { Button } from "@milo-platform/ui/button";
    import { mailClient, owner, type Locale, type MailClient } from "../shared/client";
    import { translator } from "../shared/i18n";
    import "../shared/mail.css";
    import { mailView, type MailView } from "./client";

    let { children: content }: { children: Snippet<[MailClient, Locale, MailView]> } = $props();
    const { runtime } = getMobileContext();
</script>

<ExtensionSurface {owner}>
    {#snippet children(connection, locale)}
        {@const client = mailClient(connection)}
        {@render content(client, locale, mailView(runtime, connection))}
    {/snippet}
    {#snippet loading(locale)}<p class="mail-ui milo-form mail-muted" role="status">{translator(locale)("loading")}</p>{/snippet}
    {#snippet failed(locale, retry)}
        {@const t = translator(locale)}
        <div class="mail-ui milo-form mail-touch mail-stack">
            <p class="mail-error" role="alert">{t("connectFailed")}</p>
            <div><Button variant="outline" onclick={retry}>{t("retry")}</Button></div>
        </div>
    {/snippet}
</ExtensionSurface>
