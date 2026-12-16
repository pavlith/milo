<script lang="ts">
    import ColumnsIcon from "@lucide/svelte/icons/columns-3";
    import { Button } from "@milo-platform/ui/button";
    import * as Popover from "@milo-platform/ui/popover";
    import * as Tooltip from "@milo-platform/ui/tooltip";
    import ColumnControls from "./column-controls.svelte";
    import type { TableColumns } from "./table-columns.svelte.ts";

    let { columns, title, resetLabel, moveLabel, hint }: {
        columns: TableColumns;
        title: string;
        resetLabel: string;
        moveLabel: (title: string) => string;
        hint: string;
    } = $props();
    let controls = $state<ColumnControls>();
</script>

<Popover.Root onOpenChange={() => controls?.end()}>
    <Popover.Trigger>
        {#snippet child({ props: trigger })}
            <Tooltip.Provider>
                <Tooltip.Root>
                    <Tooltip.Trigger>
                        {#snippet child({ props: tooltip })}
                            <Button {...tooltip} {...trigger} variant="ghost" size="icon" aria-label={title}>
                                <ColumnsIcon aria-hidden="true" />
                            </Button>
                        {/snippet}
                    </Tooltip.Trigger>
                    <Tooltip.Content>{title}</Tooltip.Content>
                </Tooltip.Root>
            </Tooltip.Provider>
        {/snippet}
    </Popover.Trigger>
    <Popover.Content align="end" aria-label={title} class="column-manager">
        <Popover.Title>{title}</Popover.Title>
        <ColumnControls bind:this={controls} {columns} {resetLabel} {moveLabel} {hint} />
    </Popover.Content>
</Popover.Root>

<style>
    :global(.column-manager) {
        max-inline-size: calc(100vw - var(--milo-space-8));
        max-block-size: min(90vh, var(--bits-popover-content-available-height, 90vh));
        overflow: auto;
    }
</style>
