<script lang="ts">
    import { onMount, untrack, type Snippet } from 'svelte';
    import { createWorkbench, type Config, type WorkbenchRuntime } from '../core/provider';
    import { provideWorkbench } from '../core/context';

    let {
        config,
        instance,
        children,
    }: {
        config?: Config;
        instance?: WorkbenchRuntime;
        children?: Snippet<[WorkbenchRuntime]>;
    } = $props();

    const app = untrack(() => instance ?? createWorkbench(config));
    provideWorkbench(app.api);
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
