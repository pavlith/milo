<script lang="ts">
    import { useWorkbench } from '../src/lib';
    const api = useWorkbench();
    let file = $derived(api.editor.getState().current.active);
</script>

{#if file}
    <p class="mb-2 text-sky-300">{file.path}</p>
    <pre class="whitespace-pre-wrap">{file.value}</pre>
{:else}
    <p>No open editor</p>
{/if}
