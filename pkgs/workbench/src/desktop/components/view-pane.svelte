<script lang="ts">
    import { untrack, type Snippet } from "svelte";
    import { ChevronDown, ChevronRight } from "@lucide/svelte";
    import { Button } from "@milo-platform/ui/button";
    import { Toolbar } from "@milo-platform/ui/toolbar";
    import { useWorkbenchPresentation } from "../../shared/components/context.ts";
    import ContributionContent from "../../shared/components/contribution-content.svelte";
    import type { ComponentView } from "../../runtime/contributions.ts";

    let { view, hasHeader, expanded, open, toggle, actions }: {
        view: ComponentView;
        hasHeader: boolean;
        expanded: boolean;
        open: boolean;
        toggle: () => void;
        actions: Snippet;
    } = $props();

    const { translate: t } = useWorkbenchPresentation();
    const bodyId = $props.id();
    let mounted = $state(untrack(() => expanded && open));
    $effect(() => {
        if (open && expanded) mounted = true;
    });
</script>

<section aria-label={$t(view.title)} class={["min-w-0", !hasHeader && "flex min-h-0 flex-1 flex-col"]}>
    {#if hasHeader}
        <Toolbar variant="chrome" data-sidebar-action-scope class="h-editor-tab shrink-0 justify-between border-t ps-1 pe-1">
            <h3 class="min-w-0">
                <Button variant="ghost" size="sm" class="max-w-full justify-start" aria-expanded={expanded} aria-controls={bodyId} onclick={toggle}>
                    {#if expanded}<ChevronDown data-icon="inline-start" />{:else}<ChevronRight data-icon="inline-start" />{/if}
                    <span class="truncate">{$t(view.title)}</span>
                </Button>
            </h3>
            {@render actions()}
        </Toolbar>
    {/if}
    <div id={bodyId} hidden={!expanded} class={!hasHeader ? "flex min-h-0 flex-1 flex-col" : undefined}>
        {#if mounted}<ContributionContent entry={view} props={{}} />{/if}
    </div>
</section>
