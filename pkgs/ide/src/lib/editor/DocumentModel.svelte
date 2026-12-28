<script lang="ts">
    import { onDestroy } from 'svelte';
    import type { Editors } from './monaco.svelte';
    import type { Document } from '../workspace/documents';
    let { editors, file }: { editors: Editors; file: Document } = $props();

    // Only reconcile the affected document on edits or external replacements.
    $effect.pre(() => editors.sync(file));
    $effect(() => {
        const dirty = editors.bench.dirty(file);
        for (const group of editors.bench.editorState.state.groups)
            for (const tab of group.tabs)
                if (tab.resource === editors.bench.editorState.resource(file))
                    editors.bench.runtime.manager.setResourceDirty(tab, dirty);
    });
    onDestroy(() => editors.release(file));
</script>
