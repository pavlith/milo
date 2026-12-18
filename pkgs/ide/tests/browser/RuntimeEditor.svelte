<script lang="ts">
    import type { EditorTab } from '../../src/runtime/editors/model.ts';
    let { tab }: { tab: EditorTab } = $props();
</script>
<input aria-label={'Draft ' + tab.id} />
