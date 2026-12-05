<script lang="ts">
    import type { Snippet } from "svelte";
    import Toolbar from "../toolbar/toolbar.svelte";
    import "./settings.css";

    let { title, description, actions, children }: {
        title: string;
        description?: string;
        actions?: Snippet;
        children: Snippet;
    } = $props();
    const id = $props.id();
</script>

<section class="milo-settings-group" aria-labelledby={id}>
    <Toolbar class="milo-settings-heading">
        <h2 {id}>{title}</h2>
        {@render actions?.()}
    </Toolbar>
    {#if description}<p class="milo-settings-description">{description}</p>{/if}
    {@render children()}
</section>
