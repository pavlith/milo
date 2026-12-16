<script lang="ts">
    import { resourceIcon } from "./icons";
    import EntityLink from "../presentation/entity-link.svelte";

    let { label, address, icon, unavailable = false, unavailableLabel, disabled = false, open }: {
        label: string;
        address?: string;
        icon?: string;
        unavailable?: boolean;
        unavailableLabel?: string;
        disabled?: boolean;
        open: () => void;
    } = $props();
    const Icon = $derived(resourceIcon(icon));
</script>

<EntityLink disabled={disabled || unavailable} title={unavailable ? unavailableLabel : address} onclick={open}>
    <Icon aria-hidden="true" />
    <span class="label">{label}{#if unavailable && unavailableLabel}<small>{unavailableLabel}</small>{/if}</span>
</EntityLink>

<style>
    .label { display: grid; min-inline-size: 0; overflow-wrap: anywhere; }
    small { color: var(--muted-foreground); }
</style>
