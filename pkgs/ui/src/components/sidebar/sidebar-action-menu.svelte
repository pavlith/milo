<script lang="ts">
    import type { Component } from "svelte";
    import type { LucideProps } from "@lucide/svelte";
    import { Button } from "../button/index.ts";
    import * as Tooltip from "../tooltip/index.ts";
    import { DropdownMenu, DropdownMenuTrigger, DropdownMenuContent, DropdownMenuItem } from "../dropdown-menu/index.ts";
    import type { SidebarControl } from "./sidebar-actions.ts";

    let { label, icon: Icon, actions, visibility = "always", open = $bindable(false) }: {
        label: string; icon: Component<LucideProps>; actions: readonly SidebarControl[]; open?: boolean; visibility?: "always" | "hover-focus";
    } = $props();
    let trigger = $state<HTMLButtonElement | null>(null);
    let selected: SidebarControl | undefined;

    function select(event: Event) {
        if (!selected || !trigger) return;
        event.preventDefault();
        const action = selected;
        selected = undefined;
        trigger.focus();
        action.run(trigger);
    }
</script>

<DropdownMenu bind:open>
    <DropdownMenuTrigger>
        {#snippet child({ props: menuProps })}
            <Tooltip.Provider>
                <Tooltip.Root>
                    <Tooltip.Trigger>
                        {#snippet child({ props: tipProps })}
                            <Button {...tipProps} {...menuProps} variant="ghost" size="icon-xs" bind:ref={trigger} aria-label={label} class="sidebar-overflow" data-reveal={visibility === "hover-focus" || undefined}>
                                <Icon aria-hidden="true" />
                            </Button>
                        {/snippet}
                    </Tooltip.Trigger>
                    <Tooltip.Content>{label}</Tooltip.Content>
                </Tooltip.Root>
            </Tooltip.Provider>
        {/snippet}
    </DropdownMenuTrigger>
    <DropdownMenuContent align="end" onCloseAutoFocus={select}>
        {#each actions as action (action.id)}
            <DropdownMenuItem disabled={action.disabled || action.loading} variant={action.destructive ? "destructive" : "default"}
                onSelect={() => { selected = action; }}>
                {#if action.icon}<action.icon aria-hidden="true" />{/if}
                <span class="min-w-0 truncate" title={action.label}>{action.label}</span>
            </DropdownMenuItem>
        {/each}
    </DropdownMenuContent>
</DropdownMenu>

<style>
    :global(.sidebar-overflow[data-reveal]) { opacity: 0; transition: opacity var(--milo-motion-fast); }
    :global([data-sidebar-action-scope]:is(:hover, :focus-within, [data-menu-open="true"]) .sidebar-overflow[data-reveal]) { opacity: 1; }
    @media (hover: none) { :global(.sidebar-overflow[data-reveal]) { opacity: 1; } }
</style>
