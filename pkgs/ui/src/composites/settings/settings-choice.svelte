<script lang="ts" generics="T extends string">
    import type { Snippet } from "svelte";
    import SettingsRow from "./settings-row.svelte";
    import { Select } from "../../components/select/index.ts";
    let { label, description, value, options, disabled, change, feedback }: {
        label: string;
        description?: string;
        value: T;
        options: readonly { value: T; label: string }[];
        disabled?: boolean;
        change: (value: T) => void;
        feedback?: Snippet;
    } = $props();
    const id = $props.id();
</script>

<SettingsRow>
    <label for={id}>{label}</label>
    {#if description}<p class="milo-settings-description" id={id + "-description"}>{description}</p>{/if}
    {@render feedback?.()}
    {#snippet actions()}
        <Select {id} aria-describedby={description ? id + "-description" : undefined} class="milo-settings-select"
            {disabled} {value} onchange={(event) => {
                const next = options.find(option => option.value === event.currentTarget.value)?.value;
                event.currentTarget.value = value;
                if (!disabled && next !== undefined && next !== value) change(next);
            }}>
            {#each options as option (option.value)}
                <option value={option.value}>{option.label}</option>
            {/each}
        </Select>
    {/snippet}
</SettingsRow>
