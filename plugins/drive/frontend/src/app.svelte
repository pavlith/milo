<script lang="ts">
    import { LoadingState } from "@milo-platform/ui/loading-state";
    import { ErrorState } from "@milo-platform/ui/error-state";
    import Surface from "@milo-platform/plugin-ui/ui/surface.svelte";
    import { Button } from "@milo-platform/ui/button";
    import Browser from "../../shared/browser.svelte";
    import { driveClient, owner } from "../../shared/client";
    import { translator } from "../../shared/i18n";
</script>

<Surface>
    {#snippet children(bridge, locale)}
        {@const client = driveClient(bridge, (id, version, signal) => bridge.saveFile(owner + ".version-file", id, { version }, signal))}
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
    {#snippet loading()}<LoadingState class="plugin-page" message={translator("en")("loading")} />{/snippet}
    {#snippet failed()}<ErrorState class="plugin-page" message={translator("en")("failed")} />{/snippet}
</Surface>
