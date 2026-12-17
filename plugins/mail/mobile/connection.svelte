<script lang="ts">
    import type { Snippet } from "svelte";
    import { usePlatform } from "$lib/platform/context";
    import { getMobileContext } from "$lib/workbench/mobile/context";
    import Pluginsurface from "$lib/workbench/mobile/plugin-surface.svelte";
    import { LoadingState } from "@milo-platform/ui/loading-state";
    import { ErrorState } from "@milo-platform/ui/error-state";
    import { Button } from "@milo-platform/ui/button";
    import { mailClient, owner, type Locale, type MailClient } from "../shared/client";
    import { translator } from "../shared/i18n";
    import "../shared/mail.css";
    import { mailView, type MailView } from "./client";

    let { children: content }: { children: Snippet<[MailClient, Locale, MailView]> } = $props();
    const { runtime } = getMobileContext();
    const platform = usePlatform();
    const native = platform.kind === "android" ? platform.native : null;
    const save = native?.exportDocument;
    const share = native?.share;
</script>

<Pluginsurface {owner}>
    {#snippet children(connection, locale)}
        {@const client = mailClient(connection, undefined, save ?? (share ? (copy, signal) => share({file:copy}, signal) : undefined))}
        {@render content(client, locale, mailView(runtime, connection))}
    {/snippet}
    {#snippet loading(locale)}<LoadingState class="mail-ui milo-form mail-muted" message={translator(locale)("loading")} />{/snippet}
    {#snippet failed(locale, retry)}
        {@const t = translator(locale)}
        <div class="mail-ui milo-form mail-touch mail-stack">
            <ErrorState class="mail-error" message={t("connectFailed")}>
                {#snippet action()}<Button variant="outline" onclick={retry}>{t("retry")}</Button>{/snippet}
            </ErrorState>
        </div>
    {/snippet}
</Pluginsurface>
