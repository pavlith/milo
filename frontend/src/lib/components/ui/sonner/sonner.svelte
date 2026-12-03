<script lang="ts">
    import { t } from "$lib/i18n";
    import { mode } from "mode-watcher";
    import { Toaster as Sonner, type ToasterProps as SonnerProps } from "svelte-sonner";
    import Loader2Icon from "@lucide/svelte/icons/loader-2";
    import CircleCheckIcon from "@lucide/svelte/icons/circle-check";
    import OctagonXIcon from "@lucide/svelte/icons/octagon-x";
    import InfoIcon from "@lucide/svelte/icons/info";
    import TriangleAlertIcon from "@lucide/svelte/icons/triangle-alert";

    let { theme, ...restProps }: SonnerProps = $props();
</script>

<Sonner
    theme={theme ?? mode.current}
    containerAriaLabel={$t("notify.title")}
    closeButtonAriaLabel={$t("notify.dismiss")}
    class="toaster group"
    style="--normal-bg: var(--color-popover); --normal-text: var(--color-popover-foreground); --normal-border: var(--color-border);"
    toastOptions={{
        classes: {
            toast: "cn-toast",
        },
    }}
    {...restProps}
>
    {#snippet loadingIcon()}
        <Loader2Icon class="size-toolbar-icon motion-safe:animate-spin" />
    {/snippet}
    {#snippet successIcon()}
        <CircleCheckIcon class="size-4" />
    {/snippet}
    {#snippet errorIcon()}
        <OctagonXIcon class="size-4" />
    {/snippet}
    {#snippet infoIcon()}
        <InfoIcon class="size-4" />
    {/snippet}
    {#snippet warningIcon()}
        <TriangleAlertIcon class="size-4" />
    {/snippet}
</Sonner>
