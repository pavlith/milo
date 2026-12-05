<script lang="ts" module>
    import { type VariantProps, tv } from "tailwind-variants";
    import { cn, type WithElementRef } from "../../utils.js";
    import type { HTMLAnchorAttributes, HTMLButtonAttributes } from "svelte/elements";

    export const buttonVariants = tv({
        base: "ui-focus group/button inline-flex shrink-0 items-center justify-center whitespace-nowrap rounded-md border border-transparent text-(length:--milo-font-size) font-medium select-none transition-colors duration-(--milo-motion-fast) aria-invalid:border-destructive disabled:pointer-events-none disabled:opacity-(--milo-disabled-opacity) [&_svg:not([class*='size-'])]:size-toolbar-icon [&_svg]:pointer-events-none [&_svg]:shrink-0",
        variants: {
            variant: {
                default: "bg-primary text-primary-foreground hover:bg-primary-hover active:bg-primary-active",
                outline:
                    "border-input bg-background hover:bg-accent active:bg-pressed aria-expanded:bg-selection aria-expanded:text-selection-foreground aria-pressed:bg-selection aria-pressed:text-selection-foreground",
                secondary:
                    "bg-secondary text-secondary-foreground hover:bg-accent active:bg-pressed aria-expanded:bg-selection aria-expanded:text-selection-foreground aria-pressed:bg-selection aria-pressed:text-selection-foreground",
                ghost: "hover:bg-accent active:bg-pressed aria-expanded:bg-selection aria-expanded:text-selection-foreground aria-pressed:bg-selection aria-pressed:text-selection-foreground",
                destructive: "text-destructive hover:bg-destructive/10 active:bg-destructive/20",
                link: "text-primary underline-offset-4 hover:underline",
            },
            size: {
                default:
                    "h-[max(2rem,var(--milo-control))] gap-1.5 px-2.5 in-data-[slot=button-group]:rounded-md has-data-[icon=inline-end]:pr-2 has-data-[icon=inline-start]:pl-2",
                xs: "h-6 gap-1 px-2 text-xs in-data-[slot=button-group]:rounded-md has-data-[icon=inline-end]:pr-1.5 has-data-[icon=inline-start]:pl-1.5",
                sm: "h-(--milo-toolbar-control) gap-1 px-2.5 in-data-[slot=button-group]:rounded-md has-data-[icon=inline-end]:pr-1.5 has-data-[icon=inline-start]:pl-1.5",
                lg: "h-10 gap-1.5 px-2.5 has-data-[icon=inline-end]:pr-2 has-data-[icon=inline-start]:pl-2",
                icon: "size-9",
                "icon-xs": "size-6 in-data-[slot=button-group]:rounded-md",
                "icon-sm": "size-8 rounded-[min(var(--radius-md),10px)] in-data-[slot=button-group]:rounded-md",
                "icon-lg": "size-10",
            },
        },
        defaultVariants: {
            variant: "default",
            size: "default",
        },
    });

    export type ButtonVariant = VariantProps<typeof buttonVariants>["variant"];
    export type ButtonSize = VariantProps<typeof buttonVariants>["size"];

    type ButtonProps = WithElementRef<HTMLButtonAttributes> &
        WithElementRef<HTMLAnchorAttributes> & {
            variant?: ButtonVariant;
            size?: ButtonSize;
        };
</script>

<script lang="ts">
    let {
        class: className,
        variant = "default",
        size = "default",
        ref = $bindable(null),
        href = undefined,
        type = "button",
        disabled,
        children,
        ...restProps
    }: ButtonProps = $props();
</script>

{#if href}
    <a
        bind:this={ref}
        data-slot="button"
        class={cn(buttonVariants({ variant, size }), className)}
        href={disabled ? undefined : href}
        aria-disabled={disabled}
        role={disabled ? "link" : undefined}
        tabindex={disabled ? -1 : undefined}
        {...restProps}
    >
        {@render children?.()}
    </a>
{:else}
    <button
        bind:this={ref}
        data-slot="button"
        class={cn(buttonVariants({ variant, size }), className)}
        {type}
        {disabled}
        {...restProps}
    >
        {@render children?.()}
    </button>
{/if}
