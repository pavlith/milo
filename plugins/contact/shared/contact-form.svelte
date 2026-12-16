<script lang="ts">
    import { untrack } from "svelte";
    import { InlineStatus } from "@milo-platform/ui/inline-status";
    import { ErrorState } from "@milo-platform/ui/error-state";
    import { ModalForm } from "@milo-platform/ui/form-field";
    import { Button } from "@milo-platform/ui/button";
    import { Toolbar } from "@milo-platform/ui/toolbar";
    import ContactFields from "./contact-fields.svelte";
    import { validChannels as channelsValid } from "./channel-validation";
    import type { Translate } from "./i18n";
    import type { Contact, ContactClient, Group } from "./client";

    let { initial, initialOrganization, groups, client, t, modal = false, onStatus, saved, cancel }: {
        initial: Contact; initialOrganization: string; groups: readonly Group[]; client: ContactClient; t: Translate;
        modal?: boolean; onStatus: (dirty: boolean, busy: boolean) => void; saved: (contact: Contact) => void; cancel: () => void;
    } = $props();

    const fingerprint = ({ avatar: _avatar, ...value }: Contact) => JSON.stringify(value);
    const encoder = new TextEncoder();
    const textOK = (value: string, limit: number) => encoder.encode(value).length <= limit && !/[\x00-\x08\x0b-\x1f\x7f-\x9f]/.test(value);
    const creating = untrack(() => !initial.revision);

    let draft = $state(untrack(() => structuredClone(initial)));
    let baseline = $state(untrack(() => fingerprint(initial)));
    let baselineAvatar = $state(untrack(() => initial.avatar ?? ""));
    let busy = $state(false);
    let readingImage = $state(false);
    let failed = $state(false);
    let dirty = $derived(fingerprint(draft) !== baseline || (draft.avatar ?? "") !== baselineAvatar);
    let validText = $derived(textOK(draft.name.trim(), 192) && textOK(draft.jobTitle, 192) &&
        textOK(draft.address, 480) && textOK(draft.notes, 1200));
    let validChannels = $derived(channelsValid(draft.channels));
    let showChannelErrors = $derived(!validChannels);
    let disabled = $derived(busy || readingImage || !draft.name.trim() || !validText || !validChannels || (!dirty && !!draft.revision));
    $effect(() => onStatus(dirty || readingImage, busy));

    async function save(event: SubmitEvent) {
        event.preventDefault();
        if (disabled) return;
        const snapshot = $state.snapshot(draft);
        snapshot.channels = snapshot.channels.filter(({ value }) => value.trim().length > 0);
        const image = snapshot.avatar ?? "";
        busy = true;
        onStatus(dirty, true);
        failed = false;
        let stage = "save contact";
        try {
            if (modal) {
                await client.saveDraft(snapshot, image !== baselineAvatar ? image : undefined);
            } else {
                if (!snapshot.revision || fingerprint(snapshot) !== baseline) {
                    await client.save(snapshot);
                    snapshot.revision++;
                    draft.revision = snapshot.revision;
                    baseline = fingerprint(snapshot);
                }
                if (image !== baselineAvatar) {
                    stage = "save avatar";
                    await client.avatar(snapshot, image);
                    draft.revision++;
                    baselineAvatar = image;
                }
            }
            stage = "complete contact save";
            saved(snapshot);
        } catch (error) {
            console.error("Contacts: " + stage + " failed", error);
            failed = true;
        }
        finally { busy = false; }
    }
</script>

{#snippet fields()}
    <ContactFields bind:contact={draft} {initialOrganization} {groups} {client} {t} {busy}
        focusName={modal} {showChannelErrors} onImagePending={(value) => { readingImage = value; }} />
    {#if !modal && !validText}<ErrorState message={t("invalidFields")} />{/if}
    {#if !modal && failed}<ErrorState message={t("saveFailed")} />{/if}
{/snippet}

{#if modal}
    {#snippet feedback()}
        {#if !validText}<InlineStatus tone="error" message={t("invalidFields")} />{/if}
        {#if !validChannels}<InlineStatus tone="error" message={t("invalidChannel")} />{/if}
        {#if failed}<InlineStatus tone="error" message={t("saveFailed")} />{/if}
    {/snippet}
    <ModalForm feedback={!validText || !validChannels || failed ? feedback : undefined} submit={save} {cancel} saveLabel={t(creating ? "createEntry" : "saveChanges")} cancelLabel={t("cancel")} {disabled} {busy}>
        <div class="contact-form">
            {@render fields()}
        </div>
    </ModalForm>
{:else}
    <form class="contact-form" onsubmit={save}>
        {@render fields()}
        <Toolbar class="contact-editor-actions" aria-label={t("actions")}>
            <Button type="submit" variant="primary" {disabled} loading={busy}>{t("save")}</Button>
            {#if draft.revision}
                <Button variant="outline" disabled={busy} onclick={cancel}>{t(dirty ? "discard" : "cancel")}</Button>
            {/if}
        </Toolbar>
    </form>
{/if}
