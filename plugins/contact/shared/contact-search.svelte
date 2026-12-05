<script lang="ts">
    import { SearchInput } from "@milo-platform/ui/search-input";
    let { value = $bindable(""), label, clearLabel }: { value?: string; label: string; clearLabel: string } = $props();
</script>

<SearchInput {value} {label} {clearLabel} maxlength={192} change={(next) => { value = next; }} />
