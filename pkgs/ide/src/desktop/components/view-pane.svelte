<script lang="ts">
    import { untrack, type Snippet } from "svelte";
    import { ChevronDown, ChevronRight } from "@lucide/svelte";
    import { Button } from "@milo-platform/ui/button";
    import { SidebarHeader } from "@milo-platform/ui/sidebar";
    import { useWorkbenchPresentation, providePaneVisibility } from "../../shared/components/context.ts";
    import ContributionContent from "../../shared/components/contribution-content.svelte";
    import type { ComponentView } from "../../runtime/contributions.ts";

    let { view, hasHeader, expanded, open, hidden, order, toggle, actions }: {
        view: ComponentView;
        hasHeader: boolean;
        expanded: boolean;
        open: boolean;
        hidden?: boolean;
        order: number;
        toggle: () => void;
        actions: Snippet;
    } = $props();

    const { translate: t } = useWorkbenchPresentation();
    const bodyId = $props.id();
    const fill = $derived(!hasHeader || !!view.fill);
    const contentProps = {};
    providePaneVisibility(() => open && expanded && !hidden);
    let mounted = $state(untrack(() => expanded && open));
    $effect(() => {
        if (open && expanded) mounted = true;
    });
</script>

<section {hidden} style:order={order} inert={hidden || !open} aria-hidden={hidden || !open} aria-label={$t(view.title)} class={["min-w-0", fill && expanded && "flex min-h-0 flex-1 flex-col"]}>
    {#if hasHeader}
        <SidebarHeader nested divider="start" {actions}>
            {#snippet heading()}
                <h3 class="min-w-0">
                    <Button variant="ghost" size="sm" class="max-w-full justify-start" aria-expanded={expanded} aria-controls={bodyId} onclick={toggle}>
                        {#if expanded}<ChevronDown data-icon="inline-start" />{:else}<ChevronRight data-icon="inline-start" />{/if}
                        <span class="truncate" title={$t(view.title)}>{$t(view.title)}</span>
                    </Button>
                </h3>
            {/snippet}
        </SidebarHeader>
    {/if}
    <div id={bodyId} hidden={!expanded} inert={!expanded} aria-hidden={!expanded} class={expanded && fill ? "flex min-h-0 flex-1 flex-col" : undefined}>
        {#if mounted}<ContributionContent entry={view} props={contentProps} />{/if}
    </div>
</section>
