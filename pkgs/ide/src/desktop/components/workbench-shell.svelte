<script lang="ts">
    import type { HTMLAttributes } from 'svelte/elements';
    import type { Snippet } from 'svelte';

    /** The instance boundary shared by native, browser and embedded hosts.
     * Hosts provide content, services and chrome through snippets, never a second shell.
     */
    let {
        header,
        activity,
        children,
        status,
        overlays,
        zen = false,
        element = $bindable(),
        class: classes,
        ...attributes
    }: HTMLAttributes<HTMLElement> & {
        header?: Snippet;
        activity?: Snippet;
        children: Snippet;
        status?: Snippet;
        overlays?: Snippet;
        zen?: boolean;
        element?: HTMLElement;
    } = $props();
</script>

<section
    bind:this={element}
    {...attributes}
    data-workbench-shell
    tabindex="-1"
    class={['flex h-full min-h-0 min-w-0 flex-1 flex-col overflow-hidden', classes]}
>
    <div hidden={zen} class="contents" data-shell-header>{@render header?.()}</div>
    <div class="flex min-h-0 min-w-0 flex-1" data-shell-body>
        <div hidden={zen} class="contents" data-shell-activity>{@render activity?.()}</div>
        {@render children()}
    </div>
    <div hidden={zen} class="contents" data-shell-status>{@render status?.()}</div>
    {@render overlays?.()}
</section>

<style>
    [hidden] {
        display: none;
    }
</style>
