<script lang="ts">
    import type { ComponentProps, Snippet } from "svelte";
    import DirectoryToolbar from "../../layout/directory-toolbar.svelte";
    import ColumnManager from "./column-manager.svelte";

    let { label, columns, filters, sort, view, actions: extra, bulk }: {
        label: string;
        columns?: ComponentProps<typeof ColumnManager>;
        filters?: Snippet;
        sort?: Snippet;
        view?: Snippet;
        actions?: Snippet;
        bulk?: Snippet;
    } = $props();
</script>

<DirectoryToolbar {label} {filters} {columns} {sort} {view} actions={extra} {bulk} compact />
