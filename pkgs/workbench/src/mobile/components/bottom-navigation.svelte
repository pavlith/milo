<script lang="ts">
    import LayoutGrid from "@lucide/svelte/icons/layout-grid";
    import { Button } from "@milo-platform/ui/button";
    import type { DisplayText } from "@milo-platform/workbench/model/text";
    import { useWorkbenchPresentation } from "@milo-platform/workbench/components/context";
    const { translate: t } = useWorkbenchPresentation();
    import type { ActionIcon } from "@milo-platform/workbench/actions/registry";

    let {
        destinations,
        current,
        onselect,
    }: {
        destinations: readonly { id: string; title: DisplayText; icon?: ActionIcon }[];
        current: string;
        onselect: (id: string) => void;
    } = $props();
    let rail = $state<HTMLDivElement>();
    $effect(() => {
        current;
        destinations;
        rail?.querySelector('[aria-current="page"]')?.scrollIntoView({ block: "nearest", inline: "nearest", behavior: "instant" });
    });
</script>

<nav class="mobile-navigation" aria-label={$t("mobile.navigation")}>
    <div class="mobile-destinations" bind:this={rail}>
        {#each destinations as destination (destination.id)}
            {@const Icon = destination.icon ?? LayoutGrid}
            <Button
                class="mobile-destination"
                variant="ghost"
                title={$t(destination.title)}
                aria-current={current === destination.id ? "page" : undefined}
                onclick={() => onselect(destination.id)}
            >
                <span class="mobile-destination-icon"><Icon aria-hidden="true" /></span>
                <span class="max-w-full truncate">{$t(destination.title)}</span>
            </Button>
        {/each}
    </div>
</nav>
