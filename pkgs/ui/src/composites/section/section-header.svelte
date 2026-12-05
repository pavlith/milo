<script lang="ts">
    import type { Snippet } from "svelte";
    import Toolbar from "../toolbar/toolbar.svelte";

    let { title, titleId, description, icon, count, actions, separator, collapse }: {
        title: string;
        titleId?: string;
        description?: string;
        icon?: Snippet;
        count?: number;
        actions?: Snippet;
        separator?: boolean;
        collapse?: { expanded: boolean; controls?: string; toggle: () => void };
    } = $props();
</script>

<header class:separator>
    <Toolbar>
        <div class="copy">
            <h3 id={titleId}>
                {#if collapse}
                    <button class="ui-focus" type="button" aria-expanded={collapse.expanded} aria-controls={collapse.controls} onclick={collapse.toggle}>
                        {@render icon?.()}{title}{#if count !== undefined} ({count}){/if}
                    </button>
                {:else}
                    {@render icon?.()}{title}{#if count !== undefined} ({count}){/if}
                {/if}
            </h3>
            {#if description}<p>{description}</p>{/if}
        </div>
        {@render actions?.()}
    </Toolbar>
</header>

<style>
    .copy { min-inline-size: 0; overflow-wrap: anywhere; }
    .separator { padding-block-end: var(--milo-space-3); border-block-end: var(--milo-border-width) solid var(--border); }
    h3, p { margin: 0; }
    h3 { font-size: var(--milo-font-size); font-weight: 600; }
    p { color: var(--muted-foreground); }
    button { min-block-size: var(--milo-control); text-align: start; }
</style>
