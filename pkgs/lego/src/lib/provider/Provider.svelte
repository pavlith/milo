<script lang="ts">
    import { onMount, untrack, type Snippet } from 'svelte';
    import { create, type Config, type Instance } from '../core/provider';
    import { provideMolecule } from '../core/context';

    let {
        config,
        instance,
        children,
    }: {
        config?: Config;
        instance?: Instance;
        children?: Snippet<[Instance]>;
    } = $props();

    const app = untrack(() => instance ?? create(config));
    provideMolecule(app.molecule);
    let target: HTMLDivElement;
    onMount(() => {
        app.render(target);
        return () => {
            void app.dispose();
        };
    });
</script>

<div class="h-full min-h-0" bind:this={target}></div>
{@render children?.(app)}
