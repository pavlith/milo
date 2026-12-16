<script lang="ts">
    import { Input } from "@milo-platform/ui/input";
    import { Checkbox } from "@milo-platform/ui/checkbox";
    import { Textarea } from "@milo-platform/ui/textarea";
    import { FormField } from "@milo-platform/ui/form-field";
    import { Button, buttonVariants } from "@milo-platform/ui/button";
    import * as Popover from "@milo-platform/ui/popover";
    import XIcon from "@lucide/svelte/icons/x";
    import { onMount, untrack } from "svelte";
    import type { Contact, ContactClient, Group } from "./client";
    import type { Translate } from "./i18n";
    import ChannelsEditor from "./channels-editor.svelte";
    import ContactPicker from "./contact-picker.svelte";
    import EditableAvatar from "./editable-avatar.svelte";

    let { contact = $bindable(), initialOrganization, groups, client, t, busy, focusName, showChannelErrors = false, onImagePending }: {
        contact: Contact; initialOrganization: string; groups: readonly Group[]; client: ContactClient;
        t: Translate; busy: boolean; focusName: boolean; showChannelErrors?: boolean; onImagePending: (busy: boolean) => void;
    } = $props();
    let organization = $state(untrack(() => initialOrganization));
    let nameInput: HTMLInputElement | null = $state(null);
    let pickerOpen = $state(false);
    onMount(() => { if (focusName) nameInput?.focus(); });
</script>

<div class="contact-form-fields" class:contact-organization-fields={contact.kind === "organization"}>
    {#if focusName}<h3 class="contact-form-wide contact-form-heading">{t("identity")}</h3>{/if}
    <div class="contact-form-wide">
        <EditableAvatar name={contact.name} image={contact.avatar} kind={contact.kind} {t}
            disabled={focusName && busy} pending={onImagePending} change={(image) => { contact.avatar = image; }} />
    </div>
    <div class="contact-form-wide">
        <FormField label={t(contact.kind === "person" ? "name" : "orgName")} required disabled={busy}>
            {#snippet children(field)}<Input {...field} bind:ref={nameInput} bind:value={contact.name} maxlength={192} />{/snippet}
        </FormField>
    </div>
    {#if contact.kind === "person"}
        <FormField label={t("organization")} disabled={busy}>
            {#snippet children(field)}
            {#if focusName}
                <ContactPicker {client} {t} kind="organization"
                    trigger={{ id: field.id, text: organization || t("searchOrg"), disabled: busy,
                        clearLabel: t("remove") + " · " + t("organization"),
                        clear: contact.organization ? () => { contact.organization = ""; organization = ""; } : undefined }}
                    select={(item) => { contact.organization = item.id; organization = item.name; }} />
            {:else}
            <div class="contact-organization-control">
                <Popover.Root bind:open={pickerOpen}>
                    <Popover.Trigger id={field.id} disabled={focusName && busy} aria-haspopup="dialog" class={buttonVariants({ variant: "outline", class: "contact-org-trigger" })}>
                        <span>{organization || t("searchOrg")}</span>
                    </Popover.Trigger>
                    <Popover.Content align="start" class="contact-popover" aria-label={t("organization")}>
                        <ContactPicker {client} {t} kind="organization" select={(item) => {
                            contact.organization = item.id;
                            organization = item.name;
                            pickerOpen = false;
                        }} />
                    </Popover.Content>
                </Popover.Root>
                {#if contact.organization}
                    <Button variant="ghost" size="icon" disabled={focusName && busy} aria-label={t("remove") + " · " + t("organization")}
                        title={t("remove")} onclick={() => { contact.organization = ""; organization = ""; }}>
                        <XIcon aria-hidden="true" />
                    </Button>
                {/if}
            </div>
            {/if}
            {/snippet}
        </FormField>
        <FormField label={t("jobTitle")} disabled={busy}>
            {#snippet children(field)}<Input {...field} bind:value={contact.jobTitle} maxlength={192} />{/snippet}
        </FormField>
    {/if}
    <ChannelsEditor bind:channels={contact.channels} {t} {busy} manageFocus={focusName} showErrors={showChannelErrors} />
    {#if focusName}<h3 class="contact-form-wide contact-form-heading">{t("additionalDetails")}</h3>{/if}
    <FormField label={t("address")} disabled={busy}>
        {#snippet children(field)}<Textarea {...field} bind:value={contact.address} maxlength={480} rows={2}></Textarea>{/snippet}
    </FormField>
    {#if contact.kind === "person"}
        <FormField label={t("birthday")} disabled={busy}>
            {#snippet children(field)}<Input {...field} type="date" bind:value={contact.birthday} />{/snippet}
        </FormField>
    {/if}
    <div class="contact-form-wide">
        <FormField label={t("notes")} disabled={busy}>
            {#snippet children(field)}<Textarea {...field} bind:value={contact.notes} maxlength={1200} rows={3}></Textarea>{/snippet}
        </FormField>
    </div>
    {#if groups.length}
        <fieldset class="contact-form-wide contact-group-fields" disabled={busy}>
            <legend>{t("groups")}</legend>
            {#each groups as group (group.id)}
                <label class="contact-inline"><Checkbox checked={contact.groups.includes(group.id)} onchange={(event) => {
                    contact.groups = event.currentTarget.checked
                        ? [...contact.groups.filter((id) => id !== group.id), group.id]
                        : contact.groups.filter((id) => id !== group.id);
                }} /> {group.name}</label>
            {/each}
        </fieldset>
    {/if}
</div>
