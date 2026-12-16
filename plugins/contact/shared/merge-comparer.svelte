<script lang="ts">
    import { Toolbar } from "@milo-platform/ui/toolbar";
    import { Button } from "@milo-platform/ui/button";
    import ContactAvatar from "./contact-avatar.svelte";
    import type { Contact } from "./client";
    import type { Key, Translate } from "./i18n";

    let { keep, remove, organization, duplicateOrganization, t, busy, confirm, cancel, modal = false }: {
        keep: Contact; remove: Contact; organization: string; duplicateOrganization: string;
        t: Translate; busy: boolean; modal?: boolean; confirm: () => void; cancel: () => void;
    } = $props();

    let differences = $derived.by(() => {
        const fields: { key: Key; current: string; duplicate: string; fromDuplicate: boolean }[] = [];
        for (const key of ["name", "organization", "jobTitle", "address", "birthday", "notes"] as const) {
            if (keep[key] === remove[key]) continue;
            const current = key === "organization" && keep.organization ? organization || t("unavailableOrganization") : keep[key];
            const duplicate = key === "organization" && remove.organization
                ? duplicateOrganization || t("unavailableOrganization") : remove[key];
            fields.push({ key, current, duplicate, fromDuplicate: !keep[key] });
        }
        return fields;
    });
</script>

<section class="contact-merge plugin-stack" aria-label={t("compare")}>
    <h2>{t("compare")}</h2>
    <div class="contact-merge-records">
        {#snippet record(contact: Contact, label: string)}
            <div class="contact-merge-record">
                <ContactAvatar name={contact.name} image={contact.avatar} kind={contact.kind} />
                <div><small>{label}</small><strong>{contact.name}</strong></div>
            </div>
        {/snippet}
        {@render record(keep, t("mergeKeepRecord"))}
        {@render record(remove, t("mergeDuplicate"))}
    </div>
    <p>{t("mergeHint")}</p>
    {#if modal}<p class="contact-merge-warning">{t("mergeWarning")}</p>{/if}
    {#if differences.length}
        <dl class="contact-merge-fields">
            {#each differences as field (field.key)}
                <div>
                    <dt>{t(field.key)}</dt>
                    <dd>
                        {#if field.fromDuplicate}
                            <span>{field.duplicate}</span>
                            <small>{t("mergeCopied")}</small>
                        {:else}
                            <span>{field.current}</span>
                            {#if field.duplicate}
                                <small>{t("mergeDuplicateValue")} {field.duplicate}</small>
                            {/if}
                        {/if}
                    </dd>
                </div>
            {/each}
        </dl>
    {/if}
    {#if !modal}<Toolbar aria-label={t("compare")}>
        <Button variant="primary" disabled={busy} onclick={confirm}>{t("merge")}</Button>
        <Button variant="outline" disabled={busy} onclick={cancel}>{t("cancel")}</Button>
    </Toolbar>{/if}
</section>
