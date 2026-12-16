<script lang="ts" generics="T extends string">
    import Select from "../../components/select/select.svelte";
    import type { Snippet } from "svelte";

    let { value = $bindable(), label, children, disabled }: {
        value: T;
        label: string;
        children: Snippet;
        disabled?: boolean;
    } = $props();
</script>

<Select bind:value aria-label={label} title={label} {disabled} class="milo-panel-field">
    {@render children()}
</Select>
