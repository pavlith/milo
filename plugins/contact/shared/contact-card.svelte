<script lang="ts">
    import Button from "@milo-platform/extension-ui/ui/button.svelte";
    import AttributePresenter from "@milo-platform/view/attribute-presenter.svelte";
    import ContactAvatar from "./contact-avatar.svelte";
    import ContactChannelPresenter from "./contact-channel-presenter.svelte";
    import OrganizationPresenter from "./organization-presenter.svelte";
    import type { Contact } from "./client";
    import type { Translate } from "./i18n";
    let { contact, t, organization, write, edit }: {
        contact: Contact; t: Translate; organization?: string; write?: (email: string) => void; edit?: () => void;
    } = $props();
</script>

<section class="contact-stack" aria-label={contact.name}>
    <div class="contact-row">
        <ContactAvatar name={contact.name} image={contact.avatar} />
        <strong>{contact.name}</strong>
        {#if edit}<Button variant="ghost" onclick={edit}>{t("edit")}</Button>{/if}
    </div>
    <dl class="contact-attributes">
        {#if organization}
            <AttributePresenter label={t("organization")}>
                {#snippet value()}<OrganizationPresenter name={organization} />{/snippet}
            </AttributePresenter>
        {/if}
        {#if contact.jobTitle}
            <AttributePresenter label={t("jobTitle")}>
                {#snippet value()}{contact.jobTitle}{/snippet}
            </AttributePresenter>
        {/if}
        {#each contact.channels as channel (channel.kind + ":" + channel.value)}
            <ContactChannelPresenter {channel} {t} />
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
    </dl>
    {#if write}
        {#each contact.channels.filter((channel) => channel.kind === "email") as channel (channel.value)}
            <Button onclick={() => write?.(channel.value)}>{t("sendMail")} · {channel.value}</Button>
        {/each}
    {/if}
</section>
