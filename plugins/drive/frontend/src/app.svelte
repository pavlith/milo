<script lang="ts">
    import Surface from "@milo-platform/extension-ui/ui/surface.svelte";
    import Button from "@milo-platform/extension-ui/ui/button.svelte";
    import Browser from "../../shared/browser.svelte";
    import { driveClient } from "../../shared/client";
    import { translator } from "../../shared/i18n";
</script>

<Surface>
    {#snippet children(bridge, locale)}
        {@const client = driveClient(bridge, bridge.exportDrive)}
        {@const t = translator(locale)}
        {#if bridge.surface.kind === "view"}
            <div class="plugin-page plugin-tabs">
                <Button variant="ghost" onclick={() => client.open("root")}>{t("home")}</Button>
                <Button variant="ghost" onclick={() => client.open("trash")}>{t("trash")}</Button>
            </div>
        {:else}
            <Browser {client} {locale} resource={bridge.surface.resource} onTitle={bridge.setResourceTitle} />
        {/if}
    {/snippet}
    {#snippet loading()}<p class="plugin-page" role="status">{translator("en")("loading")}</p>{/snippet}
    {#snippet failed()}<p class="plugin-page" role="alert">{translator("en")("failed")}</p>{/snippet}
</Surface>
