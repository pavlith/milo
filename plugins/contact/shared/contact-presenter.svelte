<script lang="ts">
    import { EntityLabel } from "@milo-platform/view/presentation";
    import ContactAvatar from "./contact-avatar.svelte";
    import OrganizationPresenter from "./organization-presenter.svelte";
    import type { Summary } from "./client";

    let { value, secondary, showDetails = true, desktop = false }: { value: Pick<Summary, "name" | "kind" | "organization" | "jobTitle">; secondary?: string; showDetails?: boolean; desktop?: boolean } = $props();
</script>

{#if desktop}
    <span class="contact-presenter">
        <EntityLabel name={value.name} secondary={showDetails ? [value.jobTitle, value.organization].filter(Boolean).join(" · ") || secondary : secondary}>
            {#snippet icon()}<ContactAvatar name={value.name} kind={value.kind} />{/snippet}
        </EntityLabel>
    </span>
{:else}
<span class="contact-presenter">
    <ContactAvatar name={value.name} kind={value.kind} />
    <span class="contact-text">
        {#if value.kind === "organization"}<OrganizationPresenter name={value.name} />
        {:else}<span>{value.name}</span>{/if}
        {#if showDetails && (value.jobTitle || value.organization)}
            <small>{[value.jobTitle, value.organization].filter(Boolean).join(" · ")}</small>
        {:else if secondary}
            <small>{secondary}</small>
        {/if}
    </span>
</span>
{/if}
