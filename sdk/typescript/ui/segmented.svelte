<script lang="ts" generics="T extends string">
    import Segmented from "@milo-platform/ui/portable/segmented.svelte";
    let props: { options: readonly { value: T; label: string }[]; value: T; label: string; change: (value: T) => void } = $props();
</script>

<Segmented {...props} />
