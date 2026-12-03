<script lang="ts">
    import { Button } from "$lib/components/ui/button";
    import { t, type DisplayText } from "$lib/i18n";
    import type { ViewRefresh } from "$lib/modules/extensions/view-refresh";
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
