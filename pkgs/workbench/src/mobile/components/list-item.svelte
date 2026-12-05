<script lang="ts">
    import ChevronRight from "@lucide/svelte/icons/chevron-right";
    import { Button } from "@milo-platform/ui/button";
    import type { ActionIcon } from "@milo-platform/workbench/actions/registry";

    let {
        title,
        description,
        icon: Icon,
        onclick,
        disabled,
        navigates,
    }: {
        title: string;
        description?: string;
        icon?: ActionIcon;
        onclick: () => void;
        disabled?: boolean;
        navigates?: boolean;
    } = $props();
</script>

<li>
    <Button class="mobile-row" variant="ghost" {disabled} {onclick}>
        {#if Icon}<Icon class="mobile-row-icon" aria-hidden="true" />{/if}
        <span class="flex min-w-0 flex-1 flex-col items-start gap-0.5">
            <span>{title}</span>
            {#if description}<span class="text-muted-foreground text-xs font-normal">{description}</span>{/if}
        </span>
        {#if navigates}<ChevronRight class="mobile-row-icon" aria-hidden="true" />{/if}
    </Button>
</li>
