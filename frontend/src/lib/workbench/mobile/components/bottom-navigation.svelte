<script lang="ts">
    import LayoutGrid from "@lucide/svelte/icons/layout-grid";
    import { Button } from "$lib/components/ui/button";
    import { t, type DisplayText } from "$lib/i18n";
    import type { ActionIcon } from "$lib/modules/action/registry";

    let {
        destinations,
        current,
        onselect,
    }: {
        destinations: readonly { id: string; title: DisplayText; icon?: ActionIcon }[];
        current: string;
        onselect: (id: string) => void;
    } = $props();
</script>

<nav class="mobile-navigation" aria-label={$t("mobile.navigation")}>
    <div class="mobile-destinations">
        {#each destinations as destination (destination.id)}
            {@const Icon = destination.icon ?? LayoutGrid}
            <Button
                class="mobile-destination"
                variant="ghost"
                aria-current={current === destination.id ? "page" : undefined}
                onclick={() => onselect(destination.id)}
            >
                <span class="mobile-destination-icon"><Icon aria-hidden="true" /></span>
                <span class="max-w-full truncate">{$t(destination.title)}</span>
            </Button>
        {/each}
    </div>
</nav>
