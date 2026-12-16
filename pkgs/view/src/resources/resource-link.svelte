<script lang="ts">
    import { untrack } from "svelte";
    import { resourceIcon } from "./icons";
    import EntityLink from "../presentation/entity-link.svelte";
    import ResourcePreview from "./resource-preview.svelte";
    import type { PreviewLoader } from "./preview-types";
    import ResourceMediaPreview from "./resource-media-preview.svelte";
    import type { MediaLoader } from "./media-preview.ts";
    type Presentation = { status: "available" | "missing" | "unavailable"; title?: string; icon?: string; typeTitle?: { en: string; ru: string }; revision?: string };
    let { label, address, icon, unavailable = false, unavailableLabel, disabled = false, open,
        subscribe, preview, media, locale = "en", inline = false }: {
        label: string; address?: string; icon?: string; unavailable?: boolean; unavailableLabel?: string;
        disabled?: boolean; open?: () => void;
        subscribe?: (uri: string, receive: (value: Presentation) => void) => () => void;
        preview?: PreviewLoader;
        media?: MediaLoader;
        locale?: "en" | "ru"; inline?: boolean;
    } = $props();
    let live = $state.raw<Presentation>();
    $effect(() => {
        const connect = subscribe, uri = address;
        live = undefined;
        if (connect && uri) return untrack(() => connect(uri, value => { live = value; }));
    });
    let status = $derived(unavailable ? "unavailable" : live?.status);
    let liveRevision = $derived(live?.revision);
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
<span class="resource-with-preview" class:inline class:with-media={!!media && !inline}>
{#if media && address && !inline}
    <ResourceMediaPreview {address} {status} revision={liveRevision} label={display} load={media} {locale} />
{/if}
<span class="resource-actions">
{#if inline}
    <span class="inline-resource" data-resource-status={status} title={unavailableNow ? reason : address}>{@render presentation()}</span>
{:else}
    <EntityLink disabled={disabled || unavailableNow} title={unavailableNow ? reason : address} onclick={open}>
        {@render presentation()}
    </EntityLink>
{/if}
{#if address && subscribe}
    <ResourcePreview {address} title={display} {status} typeTitle={live?.typeTitle?.[locale]} icon={live?.icon ?? icon}
        revision={live?.revision} {locale} load={preview} open={disabled ? undefined : open} />
{/if}
</span>
</span>
<style>
    .resource-with-preview { display: inline-flex; align-items: center; gap: .15rem; min-width: 0; max-width: 100%; }
    .resource-with-preview.inline { display: inline-flex; vertical-align: baseline; }
    .resource-with-preview.with-media { display: grid; width: 100%; gap: var(--milo-space-2); }
    .resource-actions { display: inline-flex; align-items: center; gap: .15rem; min-width: 0; max-width: 100%; }
    .label { display: grid; min-inline-size: 0; overflow-wrap: anywhere; }
    small { color: var(--muted-foreground); }
    .inline-resource { display: inline-flex; align-items: baseline; gap: .25em; vertical-align: baseline; }
    .inline-resource .label { display: inline; }
    .inline-resource small { margin-inline-start: .25em; }
    .inline-resource :global(svg) { width: 1em; height: 1em; align-self: center; }
</style>
