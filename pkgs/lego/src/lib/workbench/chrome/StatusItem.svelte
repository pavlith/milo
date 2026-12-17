<script lang="ts">
    import type { View } from '../../extensions/contributions.svelte';
    import type { WorkbenchState } from '../state.svelte';
    let { bench, view }: { bench: WorkbenchState; view: View } = $props();
    function report(id: string) {
        return (node: HTMLElement) => {
            const click = () => bench.controllers.statusBar.onClick(id);
            node.addEventListener('click', click);
            return () => node.removeEventListener('click', click);
        };
    }
</script>

<span {@attach report(view.id)}><view.component {bench} /></span>
