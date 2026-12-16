<script lang="ts">
    import { Switch as SwitchPrimitive } from "bits-ui";
    import { cn, type WithoutChildrenOrChild } from "../../internal/utils.js";

    let {
        ref = $bindable(null),
        class: className,
        checked = $bindable(false),
        size = "default",
        ...restProps
    }: WithoutChildrenOrChild<SwitchPrimitive.RootProps> & {
        size?: "sm" | "default";
    } = $props();
</script>

<SwitchPrimitive.Root
    bind:ref
    bind:checked
    data-slot="switch"
    data-size={size}
    class={cn("milo-ui-switch", className)}
    {...restProps}
>
    <SwitchPrimitive.Thumb
        data-slot="switch-thumb"
        class="milo-ui-switch-thumb"
    />
</SwitchPrimitive.Root>

<style>
    /* Self-contained geometry: standalone plugin bundles need not scan
       this package for Tailwind utilities to render the same switch. */
    :global(.milo-ui-switch) {
        --switch-width: 32px;
        --switch-height: 20px;
        --switch-thumb: 14px;
        --switch-travel: 12px;
        box-sizing: border-box;
        position: relative;
        display: inline-flex;
        flex-shrink: 0;
        align-items: center;
        justify-content: flex-start;
        inline-size: var(--switch-width);
        block-size: var(--switch-height);
        padding: 1px;
        border: var(--milo-border-width) solid var(--input);
        border-radius: var(--milo-radius-pill);
        background: var(--muted);
        cursor: pointer;
        transition: background-color var(--milo-motion-fast), border-color var(--milo-motion-fast);
    }
    :global(.milo-ui-switch[data-size="sm"]) {
        --switch-width: 24px;
        --switch-height: 14px;
        --switch-thumb: 10px;
        --switch-travel: 10px;
    }
    :global(.milo-ui-switch-thumb) {
        display: block;
        flex: none;
        inline-size: var(--switch-thumb);
        block-size: var(--switch-thumb);
        border-radius: var(--milo-radius-pill);
        background: var(--foreground);
        pointer-events: none;
        transform: translateX(0);
        transition: transform var(--milo-motion-fast), background-color var(--milo-motion-fast);
    }
    :global(.milo-ui-switch[aria-checked="true"]) {
        background: var(--primary);
        border-color: var(--primary);
    }
    :global(.milo-ui-switch[aria-checked="true"] .milo-ui-switch-thumb) {
        background: var(--primary-foreground);
        transform: translateX(var(--switch-travel));
    }
    :global(.milo-ui-switch[aria-checked="true"]:dir(rtl) .milo-ui-switch-thumb) {
        transform: translateX(calc(-1 * var(--switch-travel)));
    }
    :global(.milo-ui-switch:focus-visible) {
        outline: var(--milo-focus-width) solid var(--ring);
        outline-offset: var(--milo-focus-offset);
    }
    :global(.milo-ui-switch:disabled), :global(.milo-ui-switch[data-disabled]) {
        opacity: var(--milo-disabled-opacity);
        cursor: not-allowed;
    }
    :global(.milo-ui-switch[aria-invalid="true"]) { border-color: var(--destructive); }
    @media (prefers-reduced-motion: reduce) {
        :global(.milo-ui-switch), :global(.milo-ui-switch-thumb) { transition: none; }
    }
</style>
