<script lang="ts">
    import ContributionContent from "$lib/components/contribution-content.svelte";
    import * as Tabs from "$lib/components/ui/tabs";
    import type { Panel } from "$lib/contributions";
    import { t } from "$lib/i18n";

    let { panels, view = $bindable(), open }: { panels: readonly Panel[]; view?: string; open: boolean } = $props();
    let selected = $derived(panels.find(({ id }) => id === view) ?? panels[0]);
    let toolbar = $state<HTMLDivElement>();
</script>

{#if selected}
    <Tabs.Root
        value={selected.id}
        onValueChange={(id) => (view = id)}
        class="@container/output-panel h-full min-h-0 min-w-0 gap-0 overflow-hidden"
        aria-label={$t("workbench.panel")}
    >
        <div class="bg-muted/50 flex shrink-0 flex-wrap items-center gap-x-2 border-b px-2">
            <Tabs.List variant="line" class="h-7 shrink-0" aria-label={$t("workbench.panel")}>
                {#each panels as entry (entry.id)}
                    <Tabs.Trigger value={entry.id} class="h-6 py-0 text-xs">
                        {#if entry.icon}<entry.icon class="hidden size-3.5 @lg/output-panel:inline" />{/if}{$t(
                            entry.title
                        )}
                    </Tabs.Trigger>
                {/each}
            </Tabs.List>
            <div bind:this={toolbar} hidden={!selected.toolbar} class="min-w-0 flex-[1_1_16rem] py-0.5"></div>
        </div>
        {#each panels as entry (entry.id)}
            <Tabs.Content value={entry.id} class="min-h-0 min-w-0 overflow-hidden">
                <ContributionContent
                    {entry}
                    props={{ visible: open && selected.id === entry.id, toolbar: entry.toolbar ? toolbar : undefined }}
                />
            </Tabs.Content>
        {/each}
    </Tabs.Root>
{/if}
