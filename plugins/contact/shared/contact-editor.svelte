<script lang="ts">
    import { Input } from "@milo-platform/ui/input";
    import { Toolbar } from "@milo-platform/ui/toolbar";
    import { SectionHeader } from "@milo-platform/ui/section";
    import { Textarea } from "@milo-platform/ui/textarea";
    import { onMount } from "svelte";
    import { FormField } from "@milo-platform/ui/form-field";
    import { ObjectPresenter } from "@milo-platform/view/presentation";
    import { ErrorState } from "@milo-platform/ui/error-state";
    import { LoadingState } from "@milo-platform/ui/loading-state";
    import { EmptyState } from "@milo-platform/ui/empty-state";
    import { Button } from "@milo-platform/ui/button";
    import { blank, contactTitle, resourceContact, type Contact, type ContactClient, type Group, type Summary } from "./client";
    import { latestRequest } from "@milo-platform/view/pagination";
    import { translator, type Locale } from "./i18n";
    import ChannelsEditor from "./channels-editor.svelte";
    import ContactCard from "./contact-card.svelte";
    import ContactPicker from "./contact-picker.svelte";
    import ContactPresenter from "./contact-presenter.svelte";
    import EditableAvatar from "./editable-avatar.svelte";
    import MergeComparer from "./merge-comparer.svelte";

    let { resource, client, locale, mobile = false, onDirty, onTitle }: {
        resource: string; client: ContactClient; locale: Locale; mobile?: boolean;
        onDirty: (dirty: boolean) => void; onTitle: (value: { en: string; ru: string }) => void;
    } = $props();
    let t = $derived(translator(locale));
    let contact = $state<Contact>();
    let organization = $state("");
    let groups = $state.raw<Group[]>([]);
    let duplicates = $state.raw<Summary[]>([]);
    let mergeWith = $state.raw<Contact>();
    let baseline = $state("");
    let baselineAvatar = $state("");
    let editing = $state(false);
    let pickerOpen = $state(false);
    let loading = $state(true);
    let busy = $state(false);
    let failed = $state(false);
    let message = $state<"saveFailed" | "actionFailed" | "mailUnavailable">();
    let mailReady = $state(false);
    let alive = true;
    const comparison = latestRequest();
    const presenters = { person: ContactPresenter, organization: ContactPresenter };
    const fingerprint = ({ avatar: _avatar, ...value }: Contact) => JSON.stringify(value);
    let dirty = $derived(!!contact && (fingerprint(contact) !== baseline || (contact.avatar ?? "") !== baselineAvatar));
    $effect(() => onDirty(dirty || busy));

    async function readDetails(value: Contact) {
        const [collection, possible, parent] = await Promise.all([
            client.groups(), value.revision ? client.duplicates(value.id) : Promise.resolve([]),
            value.organization ? client.get(value.organization) : Promise.resolve(null),
        ]);
        if (!alive) return;
        groups = collection;
        duplicates = possible;
        organization = parent?.name ?? "";
    }
    function assign(value: Contact) {
        contact = value;
        baseline = fingerprint(value);
        baselineAvatar = value.avatar ?? "";
        if (value.revision) onTitle(contactTitle(value.name));
    }
    async function load() {
        loading = true;
        failed = false;
        message = undefined;
        try {
            const ref = resourceContact(resource);
            if (!ref) return;
            const saved = await client.get(ref.id);
            if (!alive) return;
            const value = saved ?? (ref.fresh && blank(ref.id, ref.fresh));
            if (!value) return;
            assign(value);
            editing = !value.revision;
            await readDetails(value);
        } catch { if (alive) failed = true; }
        finally { if (alive) loading = false; }
    }
    async function save() {
        if (!contact || busy) return;
        const snapshot = $state.snapshot(contact);
        const image = snapshot.avatar ?? "";
        busy = true;
        message = undefined;
        try {
            if (!snapshot.revision || fingerprint(snapshot) !== baseline) {
                await client.save(snapshot);
                if (!alive) return;
                snapshot.revision++;
                baseline = fingerprint(snapshot);
                contact.revision = snapshot.revision;
            }
            if (image !== baselineAvatar) {
                await client.avatar(snapshot, image);
                if (!alive) return;
                snapshot.revision++;
                baselineAvatar = image;
                contact.revision = snapshot.revision;
            }
            const result = await client.get(snapshot.id);
            if (!result) throw new Error("Contact unavailable");
            if (!alive) return;
            assign(result);
            editing = false;
            await readDetails(result);
        } catch { if (alive) message = "saveFailed"; }
        finally { if (alive) busy = false; }
    }
    async function merge() {
        if (!contact || !mergeWith || dirty || busy) return;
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
            if (current()) mergeWith = result;
        } catch { if (current()) message = "actionFailed"; }
    }
    async function write(email: string) {
        message = undefined;
        try {
            if (!await client.contactMail?.compose(email)) message = "mailUnavailable";
        } catch { if (alive) message = "mailUnavailable"; }
    }
    onMount(() => {
        void load();
        void client.contactMail?.available().then((ready) => { if (alive) mailReady = ready; }).catch(() => {});
        return () => { alive = false; comparison.invalidate(); };
    });
</script>

<section class={["plugin-page plugin-stack", mobile && "plugin-mobile"]} aria-label={t("details")}>
    {#if loading}<LoadingState message={t("loading")} />
    {:else if failed}
        <ErrorState message={t("failed")}>
            {#snippet retry()}<Button variant="outline" onclick={load}>{t("retry")}</Button>{/snippet}
        </ErrorState>
    {:else if !contact}<EmptyState message={t("missing")} />
    {:else}
        {@const current = contact}
        {#if message}<ErrorState message={t(message)} />{/if}
        {#if editing}
            <form class="plugin-stack" onsubmit={(event) => { event.preventDefault(); void save(); }}>
                <fieldset class="plugin-stack" disabled={busy}>
                    <EditableAvatar name={current.name} image={contact.avatar} {t} change={(image) => { if (contact) contact.avatar = image; }} />
                    <FormField label={t(contact.kind === "person" ? "name" : "orgName")} required>
                        {#snippet children(field)}<Input {...field} bind:value={current.name} maxlength={192} />{/snippet}
                    </FormField>
                    {#if contact.kind === "person"}
                        <div class="plugin-stack">
                            <span>{t("organization")}</span>
                            <div class="plugin-row">
                                <Button variant="ghost" aria-expanded={pickerOpen} onclick={() => { pickerOpen = !pickerOpen; }}>{organization || t("searchOrg")}</Button>
                                {#if contact.organization}<Button variant="ghost" onclick={() => {
                                    if (contact) contact.organization = "";
                                    organization = "";
                                }}>{t("remove")}</Button>{/if}
                            </div>
                            {#if pickerOpen}
                                <ContactPicker {client} {t} kind="organization" select={(item) => {
                                    if (contact) contact.organization = item.id;
                                    organization = item.name;
                                    pickerOpen = false;
                                }} />
                            {/if}
                        </div>
                        <FormField label={t("jobTitle")}>
                        {#snippet children(field)}<Input {...field} bind:value={current.jobTitle} maxlength={192} />{/snippet}
                    </FormField>
                    {/if}
                    <ChannelsEditor bind:channels={contact.channels} {t} />
                    <FormField label={t("address")}>
                        {#snippet children(field)}<Textarea {...field} bind:value={current.address} maxlength={480} rows={2}></Textarea>{/snippet}
                    </FormField>
                    {#if contact.kind === "person"}
                        <FormField label={t("birthday")}>
                        {#snippet children(field)}<Input {...field} type="date" bind:value={current.birthday}/>{/snippet}
                    </FormField>
                    {/if}
                    <FormField label={t("notes")}>
                        {#snippet children(field)}<Textarea {...field} bind:value={current.notes} maxlength={1200} rows={4}></Textarea>{/snippet}
                    </FormField>
                    {#if groups.length}
                        <fieldset class="plugin-stack">
                            <legend>{t("groups")}</legend>
                            {#each groups as group (group.id)}
                                <label class="contact-inline"><input type="checkbox" value={group.id} bind:group={contact.groups} /> {group.name}</label>
                            {/each}
                        </fieldset>
                    {/if}
                </fieldset>
                <Toolbar aria-label={t("actions")}>
                    <Button type="submit" variant="primary" disabled={busy || (!dirty && !!contact.revision)}>{t("save")}</Button>
                    {#if contact.revision}
                        <Button variant="outline" disabled={busy} onclick={() => {
                            if (!dirty) editing = false;
                            else void load();
                        }}>{t(dirty ? "discard" : "cancel")}</Button>
                    {/if}
                </Toolbar>
            </form>
        {:else if mergeWith}
            <MergeComparer keep={contact} remove={mergeWith} {t} {busy}
                confirm={() => void merge()} cancel={() => { comparison.invalidate(); mergeWith = undefined; }} />
        {:else}
            <ContactCard {contact} {t} {organization} write={mailReady ? write : undefined} edit={() => { editing = true; }} />
            {#if contact.groups.length}
                <p>{t("groups")} · {groups.filter((group) => contact?.groups.includes(group.id)).map((group) => group.name).join(", ")}</p>
            {/if}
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
