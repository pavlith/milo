<script lang="ts">
    import { SearchInput as SharedSearchInput } from '@milo-platform/ui/search-input';
    import { Input } from '@milo-platform/ui/input';
    let {
        value = $bindable(''),
        replacement = $bindable(''),
        showReplace = false,
        label,
        clearLabel,
        replaceLabel,
        onsearch,
        onreplace,
    }: {
        value?: string;
        replacement?: string;
        showReplace?: boolean;
        label: string;
        clearLabel: string;
        replaceLabel?: string;
        onsearch?: (query: string) => void;
        onreplace?: (query: string, replace: string) => void;
    } = $props();
    let input = $state<HTMLInputElement | null>(null);
    export function focus() {
        input?.focus();
    }
</script>

<SharedSearchInput
    bind:ref={input}
    {value}
    {label}
    {clearLabel}
    maxlength={undefined}
    change={(next) => (value = next)}
    onkeydown={(e) => {
        if (e.key === 'Enter' && !e.isComposing) onsearch?.(value);
    }}
/>
{#if showReplace}
    <Input
        bind:value={replacement}
        placeholder={replaceLabel}
        aria-label={replaceLabel}
        onkeydown={(e) => {
            if (e.key === 'Enter' && !e.isComposing) onreplace?.(value, replacement);
        }}
    />
{/if}
