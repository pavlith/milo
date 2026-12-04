<script lang="ts">
    import ContactAvatar from "./contact-avatar.svelte";
    import OrganizationPresenter from "./organization-presenter.svelte";
    import type { Summary } from "./client";

    let { value }: { value: Pick<Summary, "name" | "kind" | "organization" | "jobTitle"> } = $props();
</script>

<span class="contact-presenter">
    <ContactAvatar name={value.name} />
    <span class="contact-text">
        {#if value.kind === "organization"}<OrganizationPresenter name={value.name} />
        {:else}<span>{value.name}</span>{/if}
        {#if value.jobTitle || value.organization}
            <small>{[value.jobTitle, value.organization].filter(Boolean).join(" · ")}</small>
        {/if}
    </span>
</span>
