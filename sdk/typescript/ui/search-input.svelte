<script lang="ts">
    import SearchInput from "@milo-platform/ui/portable/search-input.svelte";
    let props: { value: string; label: string; clearLabel: string; maxlength?: number; change: (value: string) => void } = $props();
</script>

<SearchInput {...props} />
