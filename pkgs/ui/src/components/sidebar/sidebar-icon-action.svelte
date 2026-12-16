<script lang="ts">
    import { Button } from "../button/index.ts";
    import * as Tooltip from "../tooltip/index.ts";
    import type { SidebarControl } from "./sidebar-actions.ts";

    let { action }: { action: SidebarControl } = $props();
</script>

<Tooltip.Provider>
    <Tooltip.Root>
        <Tooltip.Trigger>
            {#snippet child({ props })}
                <Button {...props} variant="ghost" size={action.icon ? "icon-xs" : "xs"}
                    class={["sidebar-icon-action", action.destructive && "text-destructive hover:text-destructive"]}
                    data-reveal={action.visibility === "hover-focus" || undefined}
                    aria-label={action.label} aria-busy={action.loading || undefined}
                    aria-disabled={action.loading || undefined} disabled={action.disabled}
                    onclick={(event: MouseEvent & { currentTarget: HTMLButtonElement }) => { if (!action.loading) action.run(event.currentTarget); }}>
                    {#if action.icon}<action.icon aria-hidden="true" />{:else}{action.label}{/if}
                </Button>
            {/snippet}
        </Tooltip.Trigger>
        <Tooltip.Content>{action.label}</Tooltip.Content>
    </Tooltip.Root>
</Tooltip.Provider>

<style>
    :global(.sidebar-icon-action[data-reveal]) {
        opacity: 0;
        transition: opacity var(--milo-motion-fast) ease-out;
    }
    :global([data-sidebar-action-scope]:is(:hover, :focus-within, [data-menu-open="true"]) > * .sidebar-icon-action[data-reveal]),
    :global(.sidebar-icon-action[data-reveal][aria-busy="true"]) {
        opacity: 1;
    }
    :global(.sidebar-icon-action[aria-busy="true"] svg) {
        animation: sidebar-action-spin var(--milo-motion-progress) linear infinite;
    }
    @media (hover: none) { :global(.sidebar-icon-action[data-reveal]) { opacity: 1; } }
    @keyframes sidebar-action-spin { to { transform: rotate(360deg); } }
    @media (prefers-reduced-motion: reduce) {
        :global(.sidebar-icon-action[aria-busy="true"] svg) { animation: none; }
    }
</style>
