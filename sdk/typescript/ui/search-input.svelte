<script lang="ts">
    import { SearchInput } from "@milo-platform/ui/search-input";
    import type { ComponentProps } from "svelte";
    let props: ComponentProps<typeof SearchInput> = $props();
</script>

<SearchInput {...props} />
