<script lang="ts" module>
    import { clsx } from "clsx";
    import type { HTMLAnchorAttributes, HTMLButtonAttributes } from "svelte/elements";
    import type { WithElementRef } from "../../internal/utils.js";

    export type ButtonVariant = "default" | "primary" | "secondary" | "outline" | "ghost" | "destructive" | "link";
    export type ButtonSize = "xs" | "sm" | "default" | "lg" | "icon" | "icon-xs" | "icon-sm" | "icon-lg";

    type ButtonAppearance = {
        variant?: ButtonVariant;
        size?: ButtonSize;
    };

    export function buttonVariants({
        variant = "default",
        size = "default",
        class: className,
    }: ButtonAppearance & { class?: HTMLButtonAttributes["class"] } = {}) {
        return clsx(
            "milo-ui-button",
            "milo-ui-button-" + (variant === "default" ? "primary" : variant),
            "milo-ui-button-size-" + size,
            size.startsWith("icon") && "milo-ui-icon-button",
            className
        );
    }

    type ButtonProps = ButtonAppearance & WithElementRef<
        | (HTMLButtonAttributes & { href?: null })
        | (HTMLAnchorAttributes & { href: string; disabled?: HTMLButtonAttributes["disabled"] })
    > & { loading?: boolean };
</script>

<script lang="ts">
    let {
        class: className,
        variant,
        size,
        ref = $bindable(null),
        disabled,
        loading,
        children,
        "aria-busy": busy,
        ...attributes
    }: ButtonProps = $props();

    const unavailable = $derived(disabled || loading);
    const classes = $derived(buttonVariants({ variant, size, class: className }));
</script>

{#if attributes.href != null}
    {@const { href, onclick, ...restProps } = attributes}
    <a
        bind:this={ref}
        data-slot="button"
        {...restProps}
        class={classes}
        href={unavailable ? undefined : href}
        aria-disabled={unavailable || restProps["aria-disabled"]}
        aria-busy={loading || busy}
        role={unavailable ? "link" : restProps.role}
        tabindex={unavailable ? -1 : restProps.tabindex}
        onclick={unavailable ? undefined : onclick}
    >
        {@render children?.()}
    </a>
{:else}
    {@const { type = "button", ...restProps } = attributes}
    <button
        bind:this={ref}
        data-slot="button"
        {...restProps}
        class={classes}
        {type}
        disabled={unavailable}
        aria-busy={loading || busy}
    >
        {@render children?.()}
    </button>
{/if}
