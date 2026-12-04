<script lang="ts">
    import { Button } from "@milo-platform/ui/button";
    import type { EditorRendererProps } from "@milo-platform/workbench/editors/registry";
    import { t } from "$lib/i18n";
    import State from "@milo-platform/workbench/mobile/components/state.svelte";
    import { getMobileContext } from "../context";
    import { eventAction, probeAction } from "../diagnostics";

    const { tab }: EditorRendererProps = $props();
    const { diagnostics } = getMobileContext();
    const info = $derived($diagnostics.info);
    const unavailable = $derived($t("mobile.value.unavailable"));
</script>

<dl class="mobile-panel mobile-diagnostic-values" aria-label={$t(tab.title)} aria-live="polite">
    <div>
        <dt>{$t("mobile.diagnostics.version")}</dt>
        <dd>{info?.version ?? unavailable}</dd>
    </div>
    <div>
        <dt>{$t("mobile.diagnostics.platform")}</dt>
        <dd>{info?.os ?? unavailable}</dd>
    </div>
    <div>
        <dt>{$t("mobile.diagnostics.architecture")}</dt>
        <dd>{info?.arch ?? unavailable}</dd>
    </div>
    <div>
        <dt>{$t("mobile.diagnostics.runtime")}</dt>
        <dd>{$t("mobile.runtime." + $diagnostics.connection.status)}</dd>
    </div>
    <div>
        <dt>{$t("mobile.diagnostics.storage")}</dt>
        <dd>{$t("mobile.diagnostics.storage." + (info ? (info.storageOK ? "passed" : "failed") : "idle"))}</dd>
    </div>
    <div>
        <dt>{$t("mobile.diagnostics.events")}</dt>
        <dd>{$t("mobile.diagnostics.event." + $diagnostics.event.status)}</dd>
    </div>
</dl>

{#each [$diagnostics.connection.error, info?.storageError, $diagnostics.event.error] as error}
    {#if error}<State state="error" message={error} />{/if}
{/each}

<div class="mobile-diagnostic-actions">
    <Button
        onclick={() => void diagnostics.invoke(probeAction)}
        disabled={$diagnostics.connection.status === "testing"}
    >
        {$t("mobile.diagnostics.probe")}
    </Button>
    <Button
        variant="outline"
        onclick={() => void diagnostics.invoke(eventAction)}
        disabled={$diagnostics.event.status === "testing"}
    >
        {$t("mobile.diagnostics.testEvent")}
    </Button>
</div>
