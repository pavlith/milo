<script lang="ts">
    import type { Field, JSONValue } from "@milo-platform/data-contract/data";
    import { ResourceLink } from "../../resources/index";
    import { formatValue } from "./formatting";
    import type { FieldResources } from "./types";
    let { field, value, locale = "en", resources }: { field: Field; value?: JSONValue; locale?: "en" | "ru"; resources?: FieldResources } = $props();
    let refs = $derived((field.kind === "reference" || field.kind === "file") && typeof value === "string" ? [value] : (field.kind === "multifile" || field.kind === "multireference") && Array.isArray(value) ? value.filter((v): v is string => typeof v === "string") : []);
</script>
{#if refs.length}
    {#each refs as address (address)}
        <ResourceLink {...resources?.link?.(address) ?? { label: address, inline: true }} {address} {locale} />
    {/each}
{:else if field.kind === "color" && typeof value === "string" && /^#[0-9a-f]{6}$/i.test(value)}
    <span class="color" style:background={value} aria-hidden="true"></span> {value}
{:else}
    <span class="value">{formatValue(field, value, locale)}</span>
{/if}
<style>
    .value { white-space: pre-wrap; overflow-wrap: anywhere; }
    .color { display: inline-block; inline-size: 1em; block-size: 1em; border: 1px solid var(--border); border-radius: var(--radius-sm); vertical-align: middle; }
</style>
