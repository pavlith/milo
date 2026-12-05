<script lang="ts">
    import ValueSelector from "../filters/value-selector.svelte";
    let { label, value, list, table, change }: {
        label: string;
        value: "list" | "table";
        list: string;
        table: string;
        change: (value: "list" | "table") => void;
    } = $props();
</script>

<ValueSelector {label} {value} {change} options={[{ value: "list", label: list }, { value: "table", label: table }]} />
