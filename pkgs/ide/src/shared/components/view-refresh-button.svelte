<script lang="ts">
    import { SidebarIconAction } from "@milo-platform/ui/sidebar";
    import type { DisplayText } from "@pavlith/ide/runtime/model/text";
    import { useWorkbenchPresentation } from "@pavlith/ide/presentation/context";
    import type { ViewRefresh } from "@pavlith/ide/runtime/shared/view-refresh";
    import RefreshCw from "@lucide/svelte/icons/refresh-cw";

    let { refresh, title }: { refresh: ViewRefresh; title: DisplayText } = $props();
    const { translate: t } = useWorkbenchPresentation();
    const enabled = $derived(refresh.enabled);
    const busy = $derived(refresh.busy);
    const label = $derived($t("workbench.view.refresh", $t(title)));
</script>

<div class="shrink-0" class:invisible={!$enabled}>
    <SidebarIconAction action={{ id: "refresh", label, icon: RefreshCw, visibility: "hover-focus",
        disabled: !$enabled, loading: $busy, run: refresh.run }} />
</div>
