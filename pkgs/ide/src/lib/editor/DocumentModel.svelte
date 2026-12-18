<script lang="ts">
    import { onDestroy } from 'svelte';
    import type { Editors } from './monaco.svelte';
    import type { Document } from '../workspace/documents';
    let { editors, file }: { editors: Editors; file: Document } = $props();

    // Only reconcile the affected document on edits or external replacements.
    $effect.pre(() => editors.sync(file));
    onDestroy(() => editors.release(file));
</script>
