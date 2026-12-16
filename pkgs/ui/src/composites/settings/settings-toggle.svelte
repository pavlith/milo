<script lang="ts">
    import type { Snippet } from "svelte";
    import SettingsRow from "./settings-row.svelte";
    import { Switch } from "../../components/switch/index.ts";
    let { label, description, checked, disabled, change, feedback }: {
        label: string;
        description?: string;
        checked: boolean;
        disabled?: boolean;
        change: (value: boolean) => void;
        feedback?: Snippet;
    } = $props();
    const id = $props.id();
</script>

<SettingsRow>
    <label for={id}>{label}</label>
    {#if description}<p class="milo-settings-description" id={id + "-description"}>{description}</p>{/if}
    {@render feedback?.()}
    {#snippet actions()}
        <Switch {id} {disabled} aria-describedby={description ? id + "-description" : undefined}
            bind:checked={() => checked, next => { if (!disabled && next !== checked) change(next); }} />
    {/snippet}
</SettingsRow>
