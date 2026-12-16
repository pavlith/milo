<script lang="ts">
    import LinkIcon from "@lucide/svelte/icons/link";
    import EntityLink from "../presentation/entity-link.svelte";

    let { label, address, unavailable = false, unavailableLabel, disabled = false, open }: {
        label: string;
        address?: string;
        unavailable?: boolean;
        unavailableLabel?: string;
        disabled?: boolean;
        open: () => void;
    } = $props();
</script>

<EntityLink disabled={disabled || unavailable} title={unavailable ? unavailableLabel : address} onclick={open}>
    <LinkIcon aria-hidden="true" />
    <span class="label">{label}{#if unavailable && unavailableLabel}<small>{unavailableLabel}</small>{/if}</span>
</EntityLink>

<style>
    .label { display: grid; min-inline-size: 0; overflow-wrap: anywhere; }
    small { color: var(--muted-foreground); }
</style>
