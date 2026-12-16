<script lang="ts">
    import { LoadingState } from "@milo-platform/ui/loading-state";
    import { ErrorState } from "@milo-platform/ui/error-state";
    import { NavigationItem } from "@milo-platform/ui/sidebar/navigation";
    import type { connect, ActiveResource } from "@milo-platform/plugin-ui";
    import Surface from "@milo-platform/plugin-ui/ui/surface.svelte";
    import Browser from "../../shared/browser.svelte";
    import { driveClient, owner } from "../../shared/client";
    import { translator } from "../../shared/i18n";

    let resources = $state.raw<readonly ActiveResource[]>([]);
    function onConnected(bridge: Awaited<ReturnType<typeof connect>>) {
        if (bridge.surface.kind === "view") bridge.onResources((items) => { resources = items; });
    }
</script>

<Surface {onConnected}>
    {#snippet children(bridge, locale)}
        {@const client = driveClient(bridge, (id, version, signal) => bridge.saveFile(owner + ".version-file", id, { version }, signal))}
        {@const t = translator(locale)}
        {#if bridge.surface.kind === "view"}
            {@const active = resources.find(({ id }) => id === owner + ".browser")?.resource}
            <nav class="plugin-page plugin-stack" aria-label={t("title")}>
                <NavigationItem label={t("home")} selected={active === "root"} onclick={() => client.open("root")} />
                <NavigationItem label={t("trash")} selected={active === "trash"} onclick={() => client.open("trash")} />
            </nav>
        {:else}
            <Browser {client} {locale} resource={bridge.surface.resource} onTitle={bridge.setResourceTitle} />
        {/if}
    {/snippet}
    {#snippet loading()}<LoadingState class="plugin-page" message={translator("en")("loading")} />{/snippet}
    {#snippet failed()}<ErrorState class="plugin-page" message={translator("en")("failed")} />{/snippet}
</Surface>
