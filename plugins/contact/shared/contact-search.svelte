<script lang="ts">
    import SearchInput from "../../../sdk/typescript/ui/search-input.svelte";
    let { value = $bindable(""), label, clearLabel }: { value?: string; label: string; clearLabel: string } = $props();
</script>

<SearchInput {value} {label} {clearLabel} maxlength={192} change={(next) => { value = next; }} />
