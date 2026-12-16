<script lang="ts">
    import { Button } from "@milo-platform/ui/button";
    import PencilIcon from "@lucide/svelte/icons/pencil";
    import StarIcon from "@lucide/svelte/icons/star";
    import { AttributePresenter } from "@milo-platform/view/presentation";
    import ContactAvatar from "./contact-avatar.svelte";
    import ContactChannelPresenter from "./contact-channel-presenter.svelte";
    import OrganizationPresenter from "./organization-presenter.svelte";
    import type { Contact } from "./client";
    import type { Locale, Translate } from "./i18n";
    let { contact, t, organization, groupNames = [], write, writing = false, edit, modal = false, locale }: {
        contact: Contact; t: Translate; organization?: string; groupNames?: string[]; write?: (email: string) => void; edit?: () => void;
        writing?: boolean; modal?: boolean; locale?: Locale;
    } = $props();
    function birthdayLabel(value: string) {
        if (!modal || !locale) return value;
        const date = new Date(value + "T00:00:00Z");
        return Number.isNaN(date.getTime()) ? value : new Intl.DateTimeFormat(locale, { dateStyle: "medium", timeZone: "UTC" }).format(date);
    }
</script>

<section class="contact-card" class:contact-card-modal={modal} aria-label={contact.name}>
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
    {#if modal}
        <section class="contact-detail-section" aria-label={t("channels")}>
            <h3>{t("channels")}</h3>
            {#if contact.channels.length}
                <dl class="contact-attributes">
                    {#each contact.channels as channel (channel.kind + ":" + channel.value)}
                        <ContactChannelPresenter {channel} {t} {write} {writing} />
                    {/each}
                </dl>
            {:else}
                <p class="text-muted-foreground text-xs">{t("noChannels")}</p>
            {/if}
        </section>
        {#if organization || contact.address || contact.birthday || contact.notes || groupNames.length}
            <section class="contact-detail-section" aria-label={t("additionalDetails")}>
                <h3>{t("additionalDetails")}</h3>
                <dl class="contact-attributes">{@render details()}</dl>
            </section>
        {/if}
    {:else}
        <dl class="contact-attributes">
            {@render details(true)}
        </dl>
    {/if}
</section>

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
                {#snippet value()}{birthdayLabel(contact.birthday)}{/snippet}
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
