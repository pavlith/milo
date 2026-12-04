<script lang="ts">
    import { Button } from "@milo-platform/ui/button";
    import type { DisplayText } from "@milo-platform/workbench/model/text";
    import { useWorkbenchPresentation } from "@milo-platform/workbench/components/context";
    const { translate: t } = useWorkbenchPresentation();
    import type { ViewRefresh } from "@milo-platform/workbench/shared/view-refresh";
    import { RefreshCw } from "@lucide/svelte";

    let { refresh, title }: { refresh: ViewRefresh; title: DisplayText } = $props();
    let enabled = $derived(refresh.enabled);
    let label = $derived($t("workbench.view.refresh", $t(title)));
</script>

{#if $enabled}
    <Button variant="ghost" size="icon-xs" aria-label={label} title={label} onclick={refresh.run}>
        <RefreshCw />
    </Button>
{/if}
