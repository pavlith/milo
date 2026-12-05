<script lang="ts">
    import { Select } from "@milo-platform/ui/select";
    import { Switch } from "@milo-platform/ui/switch";
    import { t } from "$lib/i18n";
    import { settingOptionLabel } from "./entries";

    let { id, kind, text, enabled, options = [], disabled, describedBy, labelledBy, class: className, change }: {
        id: string;
        kind: string;
        text?: string;
        enabled?: boolean | null;
        options?: readonly string[] | null;
        disabled?: boolean;
        describedBy?: string;
        labelledBy?: string;
        class?: string;
        change: (value: { text: string } | { enabled: boolean }) => void;
    } = $props();
</script>

{#if kind === "choice"}
    <Select {id} aria-describedby={describedBy} aria-labelledby={labelledBy} {disabled}
        class={className} value={text}
        onchange={(event) => {
            const next = event.currentTarget.value;
            event.currentTarget.value = text ?? "";
            if (!disabled && next !== text) change({ text: next });
        }}>
        {#each options ?? [] as option (option)}
            <option value={option}>{settingOptionLabel(option, $t)}</option>
        {/each}
    </Select>
{:else}
    <Switch {id} aria-describedby={describedBy} aria-labelledby={labelledBy} {disabled}
        bind:checked={() => enabled ?? false, (next) => {
            if (!disabled && next !== (enabled ?? false)) change({ enabled: next });
        }} />
{/if}
