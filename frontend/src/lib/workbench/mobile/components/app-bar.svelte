<script lang="ts">
    import ArrowLeft from "@lucide/svelte/icons/arrow-left";
    import Ellipsis from "@lucide/svelte/icons/ellipsis";
    import { Button } from "$lib/components/ui/button";
    import { t } from "$lib/i18n";

    let {
        title,
        home = false,
        onback,
        onoverflow,
        expanded = false,
        heading = $bindable(),
        overflowButton = $bindable(null),
    }: {
        title: string;
        home?: boolean;
        onback?: () => void;
        onoverflow?: () => void;
        expanded?: boolean;
        heading?: HTMLHeadingElement;
        overflowButton?: HTMLButtonElement | null;
    } = $props();
</script>

<header class="mobile-app-bar">
    {#if onback}
        <Button class="mobile-icon-button" size="icon" variant="ghost" aria-label={$t("mobile.back")} onclick={onback}>
            <ArrowLeft />
        </Button>
    {:else if home}
        <span class="mobile-mark" aria-hidden="true">m</span>
    {/if}
    <h1 class="mobile-title min-w-0 flex-1 truncate outline-none" tabindex="-1" bind:this={heading}>{title}</h1>
    {#if onoverflow}
        <Button
            class="mobile-icon-button"
            size="icon"
            variant="ghost"
            aria-label={$t("mobile.actions")}
            aria-haspopup="dialog"
            aria-expanded={expanded}
            bind:ref={overflowButton}
            onclick={onoverflow}
        >
            <Ellipsis />
        </Button>
    {/if}
</header>
