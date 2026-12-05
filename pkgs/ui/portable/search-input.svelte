<script lang="ts">
    import SearchIcon from "@lucide/svelte/icons/search";
    import XIcon from "@lucide/svelte/icons/x";

    let { value, label, clearLabel, maxlength = 64, change }: {
        value: string; label: string; clearLabel: string; maxlength?: number; change: (value: string) => void;
    } = $props();
    let input = $state<HTMLInputElement>();
</script>
<div class="milo-ui-search">
    <SearchIcon aria-hidden="true" />
    <input bind:this={input} type="search" {value} {maxlength} aria-label={label} placeholder={label} oninput={(event) => change(event.currentTarget.value)} />
    {#if value}
        <button type="button" aria-label={clearLabel} title={clearLabel} onclick={() => { change(""); input?.focus(); }}>
            <XIcon aria-hidden="true" />
        </button>
    {/if}
</div>
