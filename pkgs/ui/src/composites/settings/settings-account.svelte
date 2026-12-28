<script lang="ts">
    import { untrack, type Snippet } from "svelte";
    import Button from "../../components/button/button.svelte";
    import SettingsRow from "./settings-row.svelte";

    let { name, identity, status, summary, actions: accountActions, details, manageLabel, initiallyOpen = false }: {
        name: string;
        identity?: string;
        status?: string;
        summary?: Snippet;
        actions?: Snippet;
        details?: Snippet;
        manageLabel?: string;
        initiallyOpen?: boolean;
    } = $props();
    const detailsID = $props.id();
    let open = $state(untrack(() => initiallyOpen));
    let visited = $state(untrack(() => initiallyOpen));
    $effect(() => {
        if (initiallyOpen) open = visited = true;
    });
</script>

<SettingsRow>
    <strong>{name}</strong>
    {#if identity}<p class="milo-settings-description">{identity}</p>{/if}
    {#if status}<p class="milo-settings-description">{status}</p>{/if}
    {@render summary?.()}
    {#snippet actions()}
        {@render accountActions?.()}
        {#if details && manageLabel}
            <Button variant="outline" aria-label={manageLabel + " · " + name} aria-expanded={open} aria-controls={detailsID}
                onclick={() => { open = !open; visited = true; }}>{manageLabel}</Button>
        {/if}
    {/snippet}
</SettingsRow>
{#if details}
    <div id={detailsID} hidden={!open}>
        {#if visited}{@render details()}{/if}
    </div>
{/if}
