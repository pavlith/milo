<script lang="ts">
    import type { Snippet } from "svelte";
    let { label, control }: { label: string; control: Snippet } = $props();
</script>

<label>
    <span>{label}</span>
    {@render control()}
</label>
