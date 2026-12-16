<script lang="ts">
    import { useUILabels } from "../../internal/labels.js";
    import { Toaster as Sonner, type ToasterProps as SonnerProps } from "svelte-sonner";
    import Loader2Icon from "@lucide/svelte/icons/loader-2";
    import CircleCheckIcon from "@lucide/svelte/icons/circle-check";
    import CircleAlertIcon from "@lucide/svelte/icons/circle-alert";
    import InfoIcon from "@lucide/svelte/icons/info";
    import TriangleAlertIcon from "@lucide/svelte/icons/triangle-alert";

    const labels = useUILabels();
    let { theme, ...restProps }: SonnerProps = $props();
</script>

<Sonner
    theme={theme ?? "system"}
    containerAriaLabel={$labels.notificationTitle}
    closeButtonAriaLabel={$labels.notificationDismiss}
    class="toaster group"
    style="--normal-bg: var(--popover); --normal-text: var(--popover-foreground); --normal-border: var(--border);"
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
        <CircleCheckIcon class="size-toolbar-icon text-status-success" />
    {/snippet}
    {#snippet errorIcon()}
        <CircleAlertIcon class="size-toolbar-icon text-status-error" />
    {/snippet}
    {#snippet infoIcon()}
        <InfoIcon class="size-toolbar-icon text-status-info" />
    {/snippet}
    {#snippet warningIcon()}
        <TriangleAlertIcon class="size-toolbar-icon text-status-warning" />
    {/snippet}
</Sonner>
