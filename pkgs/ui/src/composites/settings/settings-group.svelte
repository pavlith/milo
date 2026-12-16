<script lang="ts">
    import { onMount, type Snippet } from "svelte";
    import Toolbar from "../toolbar/toolbar.svelte";
    import "./settings.css";

    let { title, description, actions, children, focusOnMount }: {
        title: string;
        description?: string;
        actions?: Snippet;
        children: Snippet;
        focusOnMount?: boolean;
    } = $props();
    const id = $props.id();
    let heading: HTMLHeadingElement;
    onMount(() => {
        if (!focusOnMount) return;
        heading.focus({ preventScroll: true });
        heading.scrollIntoView({ block: "start" });
    });
</script>

<section class="milo-settings-group" aria-labelledby={id}>
    <Toolbar class="milo-settings-heading">
        <h2 {id} bind:this={heading} tabindex="-1">{title}</h2>
        {@render actions?.()}
    </Toolbar>
    {#if description}<p class="milo-settings-description">{description}</p>{/if}
    {@render children()}
</section>
