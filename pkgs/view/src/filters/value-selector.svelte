<script lang="ts" generics="T extends string">
    import { Select } from "@milo-platform/ui/select";
    let { label, value, options, change, disabled = false }: {
        label: string;
        value: T;
        options: readonly { value: T; label: string }[];
        change: (value: T) => void;
        disabled?: boolean;
    } = $props();
</script>

<label>
    <span>{label}</span>
    <Select {value} {disabled} onchange={(event) => {
        const option = options.find((item) => item.value === event.currentTarget.value);
        if (option) change(option.value);
    }}>
        {#each options as option (option.value)}
            <option value={option.value}>{option.label}</option>
        {/each}
    </Select>
</label>
