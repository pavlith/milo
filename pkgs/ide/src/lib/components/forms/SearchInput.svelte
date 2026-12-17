<script lang="ts">
    import { Input } from '@milo-platform/ui/input';
    let {
        value = $bindable(''),
        replacement = $bindable(''),
        showReplace = false,
        label = 'Search',
        replaceLabel = 'Replace',
        onsearch,
        onreplace,
    }: {
        value?: string;
        replacement?: string;
        showReplace?: boolean;
        label?: string;
        replaceLabel?: string;
        onsearch?: (query: string) => void;
        onreplace?: (query: string, replace: string) => void;
    } = $props();
    let input = $state<HTMLInputElement>()!;
    export function focus() {
        input?.focus();
    }
</script>

<Input
    bind:ref={input}
    bind:value
    placeholder={label}
    aria-label={label}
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
