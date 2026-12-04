<script lang="ts">
    import type { Snippet } from "svelte";
    import ExtensionSurface from "$lib/workbench/mobile/extension-surface.svelte";
    import Button from "@milo-platform/extension-ui/ui/button.svelte";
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
    {#snippet loading(locale)}<p class="contact-page" role="status">{translator(locale)("loading")}</p>{/snippet}
    {#snippet failed(locale, retry)}
        <div class="contact-page" role="alert">{translator(locale)("failed")} <Button onclick={retry}>{translator(locale)("retry")}</Button></div>
    {/snippet}
</ExtensionSurface>
