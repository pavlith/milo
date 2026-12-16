<script lang="ts">
    import { SectionHeader } from "@milo-platform/ui/section";
    import { onMount } from "svelte";
    import { ObjectPresenter } from "@milo-platform/view/presentation";
    import { ErrorState } from "@milo-platform/ui/error-state";
    import { LoadingState } from "@milo-platform/ui/loading-state";
    import { EmptyState } from "@milo-platform/ui/empty-state";
    import { Button } from "@milo-platform/ui/button";
    import { blank, contactTitle, resourceContact, type Contact, type ContactClient, type Group, type Summary } from "./client";
    import { latestRequest } from "@milo-platform/view/pagination";
    import { translator, type Locale } from "./i18n";
    import ContactForm from "./contact-form.svelte";
    import ContactCard from "./contact-card.svelte";
    import ContactPresenter from "./contact-presenter.svelte";
    import MergeComparer from "./merge-comparer.svelte";

    let { resource, client, locale, mobile = false, onDirty, onTitle, edit, onDataChanged }: {
        resource: string; client: ContactClient; locale: Locale; mobile?: boolean;
        edit?: (contact: Contact) => Promise<void>;
        onDataChanged?: (refresh: () => void) => () => void;
        onDirty: (dirty: boolean) => void; onTitle: (value: { en: string; ru: string }) => void;
    } = $props();
    let t = $derived(translator(locale));
    let contact = $state.raw<Contact>();
    let organization = $state("");
    let groups = $state.raw<Group[]>([]);
    let duplicates = $state.raw<Summary[]>([]);
    let mergeWith = $state.raw<Contact>();
    let duplicateOrganization = $state("");
    let editing = $state(false);
    let loading = $state(true);
    let busy = $state(false);
    let failed = $state(false);
    let message = $state<"actionFailed" | "mailUnavailable" | "mailDraftFailed">();
    let mailPending = $state(false);
    let alive = true;
    const comparison = latestRequest();
    const presenters = { person: ContactPresenter, organization: ContactPresenter };
    let detailsRequest: AbortController | undefined;
    $effect(() => { if (!editing) onDirty(busy); });

    async function readDetails(value: Contact, signal: AbortSignal) {
        const [collection, possible, parent] = await Promise.all([
            client.groups(signal), value.revision ? client.duplicates(value.id, signal) : Promise.resolve([]),
            value.organization ? client.get(value.organization, signal) : Promise.resolve(null),
        ]);
        if (signal.aborted) return;
        groups = collection;
        duplicates = possible;
        organization = parent?.name ?? "";
    }
    function assign(value: Contact) {
        contact = value;
        if (value.revision) onTitle(contactTitle(value.name));
    }
    async function load(background = false) {
        detailsRequest?.abort();
        const request = new AbortController();
        detailsRequest = request;
        if (!background) loading = true;
        failed = false;
        message = undefined;
        try {
            const ref = resourceContact(resource);
            if (!ref) return;
            const saved = await client.get(ref.id, request.signal);
            if (request.signal.aborted) return;
            const value = saved ?? (mobile && ref.fresh ? blank(ref.id, ref.fresh) : undefined);
            if (value) {
                await readDetails(value, request.signal);
                if (request.signal.aborted) return;
                assign(value);
                editing = !value.revision;
            } else contact = undefined;
        } catch { if (!request.signal.aborted) failed = true; }
        finally { if (!request.signal.aborted) loading = false; }
    }
    async function merge() {
        if (!contact || !mergeWith || busy) return;
        busy = true;
        message = undefined;
        try {
            await client.merge(contact, mergeWith);
            if (!alive) return;
            mergeWith = undefined;
            await load();
        } catch { if (alive) message = "actionFailed"; }
        finally { if (alive) busy = false; }
    }
    async function compare(item: Summary) {
        const current = comparison.begin();
        message = undefined;
        try {
            const result = await client.get(item.id);
            if (!result) throw new Error("Contact unavailable");
            const parent = result.organization ? await client.get(result.organization) : undefined;
            if (current()) {
                duplicateOrganization = parent?.name ?? "";
                mergeWith = result;
            }
        } catch { if (current()) message = "actionFailed"; }
    }
    async function write(email: string) {
        const mail = client.contactMail;
        if (!mail || mailPending) return;
        mailPending = true;
        message = undefined;
        try {
            const ready = await mail.available();
            if (!alive) return;
            if (!ready) {
                message = "mailUnavailable";
                return;
            }
            const opened = await mail.compose(email);
            if (alive && !opened) message = "mailDraftFailed";
        } catch { if (alive) message = "mailDraftFailed"; }
        finally { if (alive) mailPending = false; }
    }
    onMount(() => {
        void load();
        const release = onDataChanged?.(() => {
            comparison.invalidate();
            if (!busy) {
                mergeWith = undefined;
                void load(true);
            }
        });
        return () => { alive = false; comparison.invalidate(); detailsRequest?.abort(); release?.(); };
    });
</script>

<section class={["plugin-page contact-editor", mobile && "plugin-mobile"]} aria-label={t("details")}>
    {#if loading}<LoadingState message={t("loading")} />
    {:else if failed}
        <ErrorState message={t("failed")}>
            {#snippet retry()}<Button variant="outline" onclick={() => void load()}>{t("retry")}</Button>{/snippet}
        </ErrorState>
    {:else if !contact}<EmptyState message={t("missing")} />
    {:else}
        {@const current = contact}
        {#if message}<ErrorState message={t(message)} />{/if}
        {#if editing}
            <ContactForm initial={contact} initialOrganization={organization} {groups} {client} {t}
                onStatus={(dirty, saving) => onDirty(dirty || saving)} saved={() => { editing = false; onDirty(false); void load(); }} cancel={() => { editing = false; }} />
        {:else if mergeWith}
            <MergeComparer keep={contact} remove={mergeWith} {organization} {duplicateOrganization} {t} {busy}
                confirm={() => void merge()} cancel={() => { comparison.invalidate(); mergeWith = undefined; }} />
        {:else}
            <ContactCard {contact} {t} {mobile} {locale} {organization} groupNames={groups.filter((group) => current.groups.includes(group.id)).map((group) => group.name)}
                write={client.contactMail ? write : undefined} writing={mailPending} edit={() => {
                    if (edit) void edit(current).catch(() => { message = "actionFailed"; });
                    else if (mobile) editing = true;
                }} />
            {#if duplicates.length}
                <section class="plugin-stack" aria-label={t("duplicates")}>
                    <SectionHeader title={t("duplicates")} />
                    {#each duplicates as duplicate (duplicate.id)}
                        <Button variant="outline" onclick={() => compare(duplicate)}>
                            <ObjectPresenter value={duplicate} kind={duplicate.kind} {presenters} />
                        </Button>
                    {/each}
                </section>
            {/if}
        {/if}
    {/if}
</section>
