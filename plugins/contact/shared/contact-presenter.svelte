<script lang="ts">
    import ContactAvatar from "./contact-avatar.svelte";
    import OrganizationPresenter from "./organization-presenter.svelte";
    import type { Summary } from "./client";

    let { value, secondary, showDetails = true }: { value: Pick<Summary, "name" | "kind" | "organization" | "jobTitle">; secondary?: string; showDetails?: boolean } = $props();
</script>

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
