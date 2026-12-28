<script lang="ts" generics="T extends string">
    import type { Snippet } from "svelte";
    import SettingsRow from "./settings-row.svelte";
    import { Select } from "../../components/select/index.ts";
    let { label, description, value, options, disabled, change, feedback, after, fieldID, compact }: {
        label: string;
        description?: string;
        value: T;
        options: readonly { value: T; label: string; disabled?: boolean }[];
        disabled?: boolean;
        change: (value: T) => void;
        feedback?: Snippet;
        after?: Snippet;
        fieldID?: string;
        compact?: boolean;
    } = $props();
    const id = $props.id();
</script>

<SettingsRow {fieldID} {compact}>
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
                <option value={option.value} disabled={option.disabled}>{option.label}</option>
            {/each}
        </Select>
        {@render after?.()}
    {/snippet}
</SettingsRow>
