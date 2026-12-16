<script lang="ts" generics="T extends string | number">
    import { Checkbox } from "@milo-platform/ui/checkbox";
    import { toggleSelection } from "../../state/selection";
    let { value = $bindable<T[]>([]), id, label, limit, disabled }: {
        value?: T[];
        id: T;
        label: string;
        limit: number;
        disabled?: boolean;
    } = $props();
    const checked = $derived(value.includes(id));
</script>

<Checkbox {checked} disabled={disabled || (!checked && value.length >= limit)}
    aria-label={label} onchange={() => { value = toggleSelection(value, id, limit); }} />
