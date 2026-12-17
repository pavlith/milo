<script lang="ts">
    import { ChevronRight } from '@lucide/svelte';
    let { path, onselect }: { path: string; onselect?: (path: string) => void } = $props();
    let parts = $derived(path.split('/'));
</script>

<nav
    aria-label="Breadcrumb"
    class="flex items-center gap-1 overflow-x-auto border-b border-border px-4 py-1 text-xs text-[color:var(--muted-foreground)]"
>
    {#each parts as part, index}
        {#if index}<ChevronRight size={12} />{/if}
        {#if index < parts.length - 1 && onselect}
            <button
                class="hover:text-white"
                onclick={() => onselect?.(parts.slice(0, index + 1).join('/'))}
            >
                {part}
            </button>
        {:else}
            <span>{part}</span>
        {/if}
    {/each}
</nav>
