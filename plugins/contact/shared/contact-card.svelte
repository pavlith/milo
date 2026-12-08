<script lang="ts">
    import { Button } from "@milo-platform/ui/button";
    import PencilIcon from "@lucide/svelte/icons/pencil";
    import StarIcon from "@lucide/svelte/icons/star";
    import { AttributePresenter } from "@milo-platform/view/presentation";
    import ContactAvatar from "./contact-avatar.svelte";
    import ContactChannelPresenter from "./contact-channel-presenter.svelte";
    import OrganizationPresenter from "./organization-presenter.svelte";
    import type { Contact } from "./client";
    import type { Translate } from "./i18n";
    let { contact, t, organization, groupNames = [], write, writing = false, edit }: {
        contact: Contact; t: Translate; organization?: string; groupNames?: string[]; write?: (email: string) => void; edit?: () => void;
        writing?: boolean;
    } = $props();
</script>

<section class="contact-card" aria-label={contact.name}>
    <header class="contact-identity">
        <ContactAvatar name={contact.name} image={contact.avatar} kind={contact.kind} />
        <div class="contact-identity-name">
            <h2>{contact.name}</h2>
            <p>{contact.jobTitle || t(contact.kind)}</p>
        </div>
        {#if contact.favorite}<StarIcon class="contact-star" role="img" aria-label={t("favorites")} />{/if}
        {#if edit}
            <Button variant="ghost" size="icon" aria-label={t("edit")} title={t("edit")} onclick={edit}>
                <PencilIcon aria-hidden="true" />
            </Button>
        {/if}
    </header>
    <dl class="contact-attributes">
        {#if organization}
            <AttributePresenter label={t("organization")}>
                {#snippet value()}<OrganizationPresenter name={organization} />{/snippet}
            </AttributePresenter>
        {/if}
        {#each contact.channels as channel (channel.kind + ":" + channel.value)}
            <ContactChannelPresenter {channel} {t} {write} {writing} />
        {/each}
        {#if contact.address}
            <AttributePresenter label={t("address")}>
                {#snippet value()}{contact.address}{/snippet}
            </AttributePresenter>
        {/if}
        {#if contact.birthday}
            <AttributePresenter label={t("birthday")}>
                {#snippet value()}{contact.birthday}{/snippet}
            </AttributePresenter>
        {/if}
        {#if contact.notes}
            <AttributePresenter label={t("notes")}>
                {#snippet value()}{contact.notes}{/snippet}
            </AttributePresenter>
        {/if}
        {#if groupNames.length}
            <AttributePresenter label={t("groups")}>
                {#snippet value()}{groupNames.join(", ")}{/snippet}
            </AttributePresenter>
        {/if}
    </dl>
</section>
