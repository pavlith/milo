<script lang="ts">
    import { getMolecule } from '../src/lib';
    const molecule = getMolecule();
    let file = $derived(molecule.editor.getState().current.active);
</script>

{#if file}
    <p class="mb-2 text-sky-300">{file.path}</p>
    <pre class="whitespace-pre-wrap">{file.value}</pre>
{:else}
    <p>No open editor</p>
{/if}
