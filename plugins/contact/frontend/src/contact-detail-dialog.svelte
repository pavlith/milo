<script lang="ts">
    import type { Notification } from "@milo-platform/plugin-ui";
    import { onMount, tick } from "svelte";
    import { Button } from "@milo-platform/ui/button";
    import { ConfirmDialog } from "@milo-platform/ui/confirm-dialog";
    import ModalBody from "@milo-platform/ui/modal-body";
    import ModalFooter from "@milo-platform/ui/modal-footer";
    import { LoadingState } from "@milo-platform/ui/loading-state";
    import { ErrorState } from "@milo-platform/ui/error-state";
    import { EmptyState } from "@milo-platform/ui/empty-state";
    import { InlineStatus } from "@milo-platform/ui/inline-status";
    import PencilIcon from "@lucide/svelte/icons/pencil";
    import ChevronRightIcon from "@lucide/svelte/icons/chevron-right";
    import type { Contact, ContactClient, Group, Summary } from "../../shared/client";
    import { validContactID } from "../../shared/client";
    import { translator, type Key, type Locale } from "../../shared/i18n";
    import ContactCard from "../../shared/contact-card.svelte";
    import ContactForm from "../../shared/contact-form.svelte";
    import ContactPresenter from "../../shared/contact-presenter.svelte";
    import MergeComparer from "../../shared/merge-comparer.svelte";

    let { resource, client, locale, onStatus, cancel, saved, onDataChanged, notify }: {
        resource: string; client: ContactClient; locale: Locale;
        onStatus: (dirty: boolean, busy: boolean) => void; cancel: () => void;
        saved: (id: string, name: string) => void;
        notify: (message: Notification) => Promise<string>;
        onDataChanged: (refresh: () => void) => () => void;
    } = $props();

    let t = $derived(translator(locale));
    let contact = $state.raw<Contact>();
    let organization = $state("");
    let groups = $state.raw<Group[]>([]);
    let duplicates = $state.raw<Summary[]>([]);
    let duplicate = $state.raw<Contact>();
    let duplicateOrganization = $state("");
    let editing = $state(false);
    let dirty = $state(false);
    let busy = $state(false);
    let loading = $state(true);
    let failed = $state(false);
    let comparing = $state<string>();
    let mailPending = $state(false);
    let message = $state<Key>();
    let alive = true;
    let request: AbortController | undefined;
    let comparison: AbortController | undefined;
    let editButton = $state<HTMLElement | null>(null);
    let mergeBackButton = $state<HTMLElement | null>(null);
    let discard: ConfirmDialog;

    function status(changed: boolean, pending: boolean) {
        dirty = changed;
        busy = pending;
        onStatus(changed, pending);
    }

    async function load(background = false) {
        request?.abort();
        const controller = new AbortController();
        request = controller;
        const signal = controller.signal;
        if (!background) {
            loading = true;
            message = undefined;
        }
        failed = false;
        try {
            const value = validContactID(resource) ? await client.get(resource, signal) : null;
            if (signal.aborted) return;
            if (!value) {
                contact = undefined;
                return;
            }
            const [collection, possible, parent] = await Promise.all([
                client.groups(signal), client.duplicates(value.id, signal),
                value.organization ? client.get(value.organization, signal) : Promise.resolve(null),
            ]);
            if (signal.aborted) return;
            contact = value;
            groups = collection;
            duplicates = possible;
            organization = parent?.name ?? "";
        } catch { if (!signal.aborted) failed = true; }
        finally { if (!signal.aborted) loading = false; }
    }

    function startEdit() {
        if (busy || loading || mailPending || comparing || !contact) return;
        request?.abort();
        message = undefined;
        editing = true;
    }

    async function backToContact() {
        editing = false;
        duplicate = undefined;
        message = undefined;
        status(false, false);
        await tick();
        editButton?.focus({ preventScroll: true });
    }

    function discardEdit() {
        if (dirty) discard.show();
        else void backToContact();
    }

    async function afterSave(value: Contact) {
        saved(value.id, value.name);
        editing = false;
        void notify({ severity: "success", title: t("savedChanges"), titleMessage: { key: "savedChanges" } }).catch(() => {});
        status(false, false);
        await load();
        await tick();
        editButton?.focus({ preventScroll: true });
    }

    async function compare(item: Summary) {
        if (busy || comparing || mailPending) return;
        request?.abort();
        comparison?.abort();
        const controller = new AbortController();
        comparison = controller;
        comparing = item.id;
        message = undefined;
        try {
            const result = await client.get(item.id, controller.signal);
            if (!result) throw new Error("Contact unavailable");
            const parent = result.organization ? await client.get(result.organization, controller.signal) : null;
            if (!controller.signal.aborted) {
                duplicateOrganization = parent?.name ?? "";
                duplicate = result;
                await tick();
                mergeBackButton?.focus({ preventScroll: true });
            }
        } catch { if (!controller.signal.aborted) message = "compareFailed"; }
        finally { if (!controller.signal.aborted) comparing = undefined; }
    }

    async function merge() {
        if (!contact || !duplicate || busy) return;
        status(false, true);
        message = undefined;
        try {
            await client.merge(contact, duplicate);
            if (!alive) return;
            duplicate = undefined;
            void notify({ severity: "success", title: t("savedChanges"), titleMessage: { key: "savedChanges" } }).catch(() => {});
            await load();
            await tick();
            editButton?.focus({ preventScroll: true });
        } catch { if (alive) message = "mergeFailed"; }
        finally { if (alive) status(false, false); }
    }

    async function write(email: string) {
        if (!client.contactMail || mailPending || busy || comparing) return;
        mailPending = true;
        message = undefined;
        try {
            if (!await client.contactMail.available()) { if (alive) message = "mailUnavailable"; return; }
            if (!alive) return;
            const opened = await client.contactMail.compose(email);
            if (alive && !opened) message = "mailDraftFailed";
        } catch { if (alive) message = "mailDraftFailed"; }
        finally { if (alive) mailPending = false; }
    }

    onMount(() => {
        void load();
        const release = onDataChanged(() => {
            if (!editing && !duplicate && !busy && !comparing) void load(true);
        });
        return () => { alive = false; request?.abort(); comparison?.abort(); release(); };
    });
</script>

{#if editing && contact}
    <ContactForm modal initial={contact} initialOrganization={organization} {groups} {client} {t}
        onStatus={status} saved={(value) => void afterSave(value)} cancel={discardEdit} />
{:else}
    <ModalBody>
        {#if loading}
            <LoadingState message={t("loading")} />
        {:else if failed}
            <ErrorState message={t("viewFailed")}>
                {#snippet retry()}<Button variant="outline" onclick={() => void load()}>{t("retry")}</Button>{/snippet}
            </ErrorState>
        {:else if !contact}
            <EmptyState message={t("missing")} />
        {:else if duplicate}
            <div class="contact-detail-content">
                <MergeComparer modal keep={contact} remove={duplicate} {organization} {duplicateOrganization} {t} {busy}
                    confirm={() => void merge()} cancel={() => void backToContact()} />
            </div>
        {:else}
            <div class="contact-detail-content">
                <ContactCard modal {contact} {t} {locale} {organization} groupNames={groups.filter((group) => contact?.groups.includes(group.id)).map((group) => group.name)}
                    write={client.contactMail ? write : undefined} writing={mailPending} />
                {#if duplicates.length}
                    <section class="contact-detail-section" aria-label={t("duplicates")}>
                        <h3>{t("duplicates")}</h3>
                        <ul class="contact-duplicate-list">
                            {#each duplicates as item (item.id)}
                                <li>
                                    <Button variant="ghost" class="contact-duplicate-button" disabled={!!comparing || mailPending}
                                        loading={comparing === item.id} onclick={() => void compare(item)}>
                                        <ContactPresenter value={item} />
                                        <ChevronRightIcon aria-hidden="true" />
                                    </Button>
                                </li>
                            {/each}
                        </ul>
                    </section>
                {/if}
            </div>
        {/if}
    </ModalBody>
    <ModalFooter>
        {#if message}<div class="min-w-0 basis-full"><InlineStatus tone="error" message={t(message)} /></div>{/if}
        {#if duplicate && !loading && !failed}
            <Button variant="outline" bind:ref={mergeBackButton} disabled={busy} onclick={() => void backToContact()}>{t("backToContact")}</Button>
            <Button variant="destructive" loading={busy} onclick={() => void merge()}>{t("merge")}</Button>
        {:else}
            <Button variant="outline" disabled={busy} onclick={cancel}>{t("close")}</Button>
            {#if contact && !loading && !failed}
                <Button variant="primary" bind:ref={editButton} disabled={busy || !!comparing || mailPending} onclick={startEdit}>
                    <PencilIcon aria-hidden="true" />{t("editDetails")}
                </Button>
            {/if}
        {/if}
    </ModalFooter>
{/if}
<ConfirmDialog bind:this={discard} title={t("discard")} description={t("discardConfirm")} confirmLabel={t("discard")}
    cancelLabel={t("cancel")} errorMessage={t("actionFailed")} confirm={backToContact} destructive fallback={() => editButton ?? undefined} />
