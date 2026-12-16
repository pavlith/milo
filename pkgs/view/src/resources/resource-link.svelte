<script lang="ts">
    import { untrack } from "svelte";
    import { resourceIcon } from "./icons";
    import EntityLink from "../presentation/entity-link.svelte";
    type Presentation = { status: "available" | "missing" | "unavailable"; title?: string; icon?: string };
    let { label, address, icon, unavailable = false, unavailableLabel, disabled = false, open,
        subscribe, locale = "en", inline = false }: {
        label: string; address?: string; icon?: string; unavailable?: boolean; unavailableLabel?: string;
        disabled?: boolean; open?: () => void;
        subscribe?: (uri: string, receive: (value: Presentation) => void) => () => void;
        locale?: "en" | "ru"; inline?: boolean;
    } = $props();
    let live = $state.raw<Presentation>();
    $effect(() => {
        const connect = subscribe, uri = address;
        live = undefined;
        if (connect && uri) return untrack(() => connect(uri, value => { live = value; }));
    });
    let status = $derived(unavailable ? "unavailable" : live?.status);
    let unavailableNow = $derived(status === "missing" || status === "unavailable");
    let display = $derived(!unavailableNow && live?.status === "available" ? live.title || label : label);
    let reason = $derived(status === "missing" ? (locale === "ru" ? "Ресурс отсутствует" : "Resource missing")
        : unavailableLabel ?? (locale === "ru" ? "Ресурс недоступен" : "Resource unavailable"));
    const Icon = $derived(resourceIcon(live?.icon ?? icon));
</script>
{#snippet presentation()}
    <Icon aria-hidden="true" />
    <span class="label">{display}{#if unavailableNow}<small>{reason}</small>{/if}</span>
{/snippet}
{#if inline}
    <span class="inline-resource" data-resource-status={status} title={unavailableNow ? reason : address}>{@render presentation()}</span>
{:else}
    <EntityLink disabled={disabled || unavailableNow} title={unavailableNow ? reason : address} onclick={open}>
        {@render presentation()}
    </EntityLink>
{/if}
<style>
    .label { display: grid; min-inline-size: 0; overflow-wrap: anywhere; }
    small { color: var(--muted-foreground); }
    .inline-resource { display: inline-flex; align-items: baseline; gap: .25em; vertical-align: baseline; }
    .inline-resource .label { display: inline; }
    .inline-resource small { margin-inline-start: .25em; }
    .inline-resource :global(svg) { width: 1em; height: 1em; align-self: center; }
</style>
