<script lang="ts">
    import { LoadingState } from "@milo-platform/ui/loading-state";
    import { ErrorState } from "@milo-platform/ui/error-state";
    import type { Snippet } from "svelte";
    import ExtensionSurface from "$lib/workbench/mobile/extension-surface.svelte";
    import { Button } from "@milo-platform/ui/button";
    import { contactClient, owner, type ContactClient } from "../shared/client";
    import { translator, type Locale } from "../shared/i18n";
    import "../shared/contact.css";

    let { children: content }: { children: Snippet<[ContactClient, Locale]> } = $props();
</script>

<ExtensionSurface {owner}>
    {#snippet children(connection, locale)}
        {@const client = contactClient(connection)}
        {@render content(client, locale)}
    {/snippet}
    {#snippet loading(locale)}<LoadingState class="plugin-page" message={translator(locale)("loading")} />{/snippet}
    {#snippet failed(locale, retry)}
        <ErrorState class="plugin-page" message={translator(locale)("failed")}>
            {#snippet action()}<Button variant="outline" onclick={retry}>{translator(locale)("retry")}</Button>{/snippet}
        </ErrorState>
    {/snippet}
</ExtensionSurface>
