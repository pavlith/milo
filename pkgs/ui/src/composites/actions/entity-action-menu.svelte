<script lang="ts">
    import type { Snippet } from "svelte";
    import type { HTMLButtonAttributes } from "svelte/elements";
    import Ellipsis from "@lucide/svelte/icons/ellipsis";
    import { Button } from "../../components/button/index.ts";
    import { DropdownMenu, DropdownMenuTrigger, DropdownMenuContent, DropdownMenuItem } from "../../components/dropdown-menu/index.ts";
    import { ContextMenu, ContextMenuTrigger, ContextMenuContent, ContextMenuItem } from "../../components/context-menu/index.ts";
    import * as Tooltip from "../../components/tooltip/index.ts";
    import type { LocalAction } from "./action-menu.svelte";

    let { label, actions, target, onError, class: className }: {
        label: string;
        class?: string;
        actions: readonly LocalAction[];
        target?: Snippet<[HTMLButtonAttributes]>;
        onError?: (error: unknown) => void;
    } = $props();
    let trigger = $state<HTMLElement | null>(null);
    let button = $state<HTMLButtonElement | null>(null);
    let pending: LocalAction | undefined;

    function closed(event: Event) {
        const action = pending;
        pending = undefined;
        if (!action) return;
        event.preventDefault();
        const origin = trigger ?? button ?? undefined;
        origin?.focus();
        void Promise.resolve().then(() => action.run(origin)).catch(error => {
            if (onError) onError(error);
            else console.error("Entity action failed", action.id, error);
        });
    }

    function contextKey(event: KeyboardEvent) {
        if (!trigger || !(event.key === "ContextMenu" || (event.shiftKey && event.key === "F10"))) return;
        event.preventDefault();
        const bounds = trigger.getBoundingClientRect();
        trigger.dispatchEvent(new MouseEvent("contextmenu", {
            bubbles: true, cancelable: true, clientX: bounds.left, clientY: bounds.bottom,
        }));
    }
</script>

{#snippet entries(Item: typeof ContextMenuItem | typeof DropdownMenuItem)}
    {#each actions as action (action.id)}
        <Item disabled={action.disabled} variant={action.destructive ? "destructive" : "default"} onSelect={() => { pending = action; }}>
            {#if action.glyph}<action.glyph aria-hidden="true" />{:else}{@render action.icon?.()}{/if}
            <span class="action-label" title={action.label}>{action.label}</span>
        </Item>
    {/each}
{/snippet}

{#if target && actions.length}
    <ContextMenu>
        <ContextMenuTrigger bind:ref={trigger} tabindex={0} aria-haspopup="menu" onkeydown={contextKey}>
            {#snippet child({ props })}{@render target(props)}{/snippet}
        </ContextMenuTrigger>
        <ContextMenuContent onCloseAutoFocus={closed}>{@render entries(ContextMenuItem)}</ContextMenuContent>
    </ContextMenu>
{:else if target}
    {@render target({})}
{:else if actions.length}
    <DropdownMenu>
        <DropdownMenuTrigger>
            {#snippet child({ props: menu })}
                <Tooltip.Provider>
                    <Tooltip.Root>
                        <Tooltip.Trigger>
                            {#snippet child({ props: tip })}
                                <Button {...tip} {...menu} bind:ref={button} class={className} variant="ghost" size="icon" aria-label={label}>
                                    <Ellipsis aria-hidden="true" />
                                </Button>
                            {/snippet}
                        </Tooltip.Trigger>
                        <Tooltip.Content>{label}</Tooltip.Content>
                    </Tooltip.Root>
                </Tooltip.Provider>
            {/snippet}
        </DropdownMenuTrigger>
        <DropdownMenuContent align="end" onCloseAutoFocus={closed}>{@render entries(DropdownMenuItem)}</DropdownMenuContent>
    </DropdownMenu>
{/if}

<style>
    .action-label { min-inline-size: 0; overflow: hidden; white-space: nowrap; text-overflow: ellipsis; }
</style>
