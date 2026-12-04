<script lang="ts">
    let { value, label, clearLabel, maxlength = 64, change }: {
        value: string; label: string; clearLabel: string; maxlength?: number; change: (value: string) => void;
    } = $props();
    let input = $state<HTMLInputElement>();
</script>
<div class="milo-ui-search">
    <svg width="16" height="16" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.4" aria-hidden="true"><circle cx="7" cy="7" r="4.5"/><path d="m10.5 10.5 3 3"/></svg>
    <input bind:this={input} type="search" {value} {maxlength} aria-label={label} placeholder={label} oninput={(event) => change(event.currentTarget.value)} />
    {#if value}
        <button type="button" aria-label={clearLabel} title={clearLabel} onclick={() => { change(""); input?.focus(); }}>
            <svg width="14" height="14" viewBox="0 0 16 16" stroke="currentColor" stroke-width="1.4" aria-hidden="true"><path d="m4 4 8 8m0-8-8 8"/></svg>
        </button>
    {/if}
</div>
