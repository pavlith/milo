<script lang="ts">
    import { Button } from "@milo-platform/ui/button";
    import PencilIcon from "@lucide/svelte/icons/pencil";
    import StarIcon from "@lucide/svelte/icons/star";
    import { ContentHeader } from "@milo-platform/ui/section";
    import { AttributePresenter, DateValue, PropertyList, PropertySection } from "@milo-platform/view/presentation";
    import ContactAvatar from "./contact-avatar.svelte";
    import ContactChannelPresenter from "./contact-channel-presenter.svelte";
    import OrganizationPresenter from "./organization-presenter.svelte";
    import type { Contact } from "./client";
    import type { Locale, Translate } from "./i18n";
    let { contact, t, organization, groupNames = [], write, writing = false, edit, modal = false, mobile = false, stacked = false, inspector = false, locale }: {
        contact: Contact; t: Translate; organization?: string; groupNames?: string[]; write?: (email: string) => void; edit?: () => void;
        writing?: boolean; modal?: boolean; mobile?: boolean; stacked?: boolean; inspector?: boolean; locale?: Locale;
    } = $props();
    const dateFormat = $derived(new Intl.DateTimeFormat(locale, { dateStyle: "medium", timeZone: "UTC" }));
</script>

<section class="contact-card" class:contact-card-modal={modal} class:contact-card-inspector={inspector} aria-label={contact.name}>
    {#if mobile}
        <header class="contact-identity">
            <ContactAvatar name={contact.name} image={contact.avatar} kind={contact.kind} />
            <div class="contact-identity-name">
                <h2>{contact.name}</h2>
                <p>{contact.jobTitle || t(contact.kind)}</p>
            </div>
            {@render identityActions()}
        </header>
    {:else}
        <div class="contact-entity-heading">
            <ContentHeader variant={inspector ? "inspector" : "default"} label={inspector ? t(contact.kind) : contact.name} title={contact.name} actions={edit || contact.favorite ? identityActions : undefined}>
                {#snippet icon()}<ContactAvatar name={contact.name} image={contact.avatar} kind={contact.kind} />{/snippet}
                {#snippet summary()}{contact.jobTitle || t(contact.kind)}{/snippet}
            </ContentHeader>
        </div>
    {/if}
    {#if !mobile}
        <PropertySection title={t("channels")}>
            {#if contact.channels.length}
                <PropertyList {stacked}>
                    {#each contact.channels as channel (channel.kind + ":" + channel.value)}
                        <ContactChannelPresenter {channel} {t} {write} {writing} />
                    {/each}
                </PropertyList>
            {:else}
                <p class="contact-secondary">{t("noChannels")}</p>
            {/if}
        </PropertySection>
        {#if organization || contact.address || contact.birthday || contact.notes || groupNames.length}
            <PropertySection title={t("additionalDetails")}>
                <PropertyList {stacked}>{@render details()}</PropertyList>
            </PropertySection>
        {/if}
    {:else}
        <dl class="contact-attributes">
            {@render details(true)}
        </dl>
    {/if}
</section>

{#snippet identityActions()}
    {#if contact.favorite}<StarIcon class="contact-star" role="img" aria-label={t("favorites")} />{/if}
    {#if edit}
        <Button variant="ghost" size="icon" aria-label={t("edit")} title={t("edit")} onclick={edit}>
            <PencilIcon aria-hidden="true" />
        </Button>
    {/if}
{/snippet}

{#snippet details(withChannels = false)}
        {#if organization}
            <AttributePresenter label={t("organization")}>
                {#snippet value()}<OrganizationPresenter name={organization} />{/snippet}
            </AttributePresenter>
        {/if}
        {#if withChannels}
            {#each contact.channels as channel (channel.kind + ":" + channel.value)}
                <ContactChannelPresenter {channel} {t} {write} {writing} />
            {/each}
        {/if}
        {#if contact.address}
            <AttributePresenter label={t("address")}>
                {#snippet value()}{contact.address}{/snippet}
            </AttributePresenter>
        {/if}
        {#if contact.birthday}
            <AttributePresenter label={t("birthday")}>
                {#snippet value()}{#if mobile}{contact.birthday}{:else}<DateValue value={contact.birthday} formatter={dateFormat} />{/if}{/snippet}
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
{/snippet}
