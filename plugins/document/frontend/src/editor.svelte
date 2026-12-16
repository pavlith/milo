<script lang="ts">
    import { onMount, untrack, mount, unmount, getAllContexts } from "svelte";
    import EmbeddedCollection from "./embedded-collection.svelte";
    import CollectionPicker from "./collection-picker.svelte";
    import type { CollectionClient } from "./collections";
    import { Button } from "@milo-platform/ui/button";
    import { Input } from "@milo-platform/ui/input";
    import { Toolbar } from "@milo-platform/ui/toolbar";
    import { ConfirmDialog } from "@milo-platform/ui/confirm-dialog";
    import { TextEditor } from "@milo-platform/editor/rich-text";
    import { checkedContent } from "@milo-platform/editor/schema";
    import { emptyDocument, serializeDocument, type RichDocument } from "@milo-platform/editor/document";
    import { documentResource, owner, type DocumentClient, type Ref, type ReferenceMatch } from "./client";
    import { referenceProviderKey, parseReferenceProvider, type ReferenceProvider } from "@milo-platform/plugin-ui/integrations";
    import { parseResourceRef } from "@milo-platform/plugin-ui/resource";
    import { assignBlockIDs, blockIDs, hasUnassignedBlocks, validBlockID } from "@milo-platform/editor/blocks";
    import { resourceID } from "@milo-platform/plugin-ui/workspace";
    import { translator, type Locale } from "./i18n";

    let { client, collections, locale, resource, onResourceAnchor, onDirty, onTitle, onChanged, onCanonicalize, onClose }: {
        client: DocumentClient; collections: CollectionClient; locale: Locale; resource: string;
        onResourceAnchor: (listener: (value: string, acknowledge: () => void) => void) => () => void;
        onDirty: (value: boolean) => void; onTitle: (value: {en: string; ru: string}) => void;
        onChanged: () => void; onCanonicalize: (id: string) => Promise<boolean>; onClose: (resource: string) => Promise<boolean>;
    } = $props();
    let t = $derived(translator(locale));
    let labels = $derived({
        editor: t("editor"), toolbar: t("toolbar"), bold: t("bold"), italic: t("italic"), heading: t("heading"),
        bullets: t("bullets"), ordered: t("ordered"), quote: t("quote"), code: t("code"), table: t("table"),
        addRow: t("addRow"), deleteTable: t("deleteTable"), undo: t("undo"), redo: t("redo"), invalid: t("invalid"),
        reference: t("reference"), referenceAddress: t("referenceAddress"), referenceLabel: t("referenceLabel"),
        insertReference: t("insertReference"), paragraph: t("paragraph"), heading1: t("heading1"), heading2: t("heading2"),
        heading3: t("heading3"), collection: t("embedInsert"), slashMenu: t("slashMenu"), slashEmpty: t("slashEmpty"), cancel: t("cancel"),
    });
    let ref = $state.raw<Ref>();
    let title = $state("");
    let content = $state.raw<RichDocument>(emptyDocument());
    let original = $state("");
    let loading = $state(true);
    let busy = $state(false);
    let blocked = $state(false);
    let status = $state<"missing" | "failed" | "unsupported" | "saveFailed" | "deleteFailed" | "saved">();
    let scope: AbortController | undefined;
    let alive = true;
    let persisted = false;
    let currentResource = untrack(() => resource);
    let canonicalFailed = $state(false);
    let confirmDelete: ConfirmDialog;
    let confirmReload: ConfirmDialog;
    let textEditor: ReturnType<typeof TextEditor> | undefined = $state();
    let blockAddress = $state("");
    let blockMissing = $state(false);
    let pendingAnchor = $state.raw<{ value: string; acknowledge: () => void }>();
    let editorReady = $state(false);
    $effect(() => {
        if (!pendingAnchor || loading || busy || (ref && !editorReady)) return;
        const anchor = pendingAnchor;
        untrack(() => {
            blockAddress = anchor.value;
            jumpToBlock();
            pendingAnchor = undefined;
            anchor.acknowledge();
        });
    });
    let selectedBlockAddress = $state("");
    let referenceFailed = $state(false);
    let referenceBusy = $state(false);
    let referenceScope: AbortController | undefined;
    let pickerOpen = $state(false);
    let pickerKind = $state("");
    let providers = $state.raw<ReferenceProvider[]>([]);
    let pickerSearch = $state("");
    let pickerResults = $state.raw<ReferenceMatch[]>([]);
    let pickerSearched = $state(false);
    let pickerLabels = $derived<Record<string, string>>({
        "pavlith.document/document": t("pickDocument"), "pavlith.document/block": t("pickBlock"),
        "pavlith.document/collection": t("pickCollection"), "pavlith.document/record": t("pickRecord"),
        "pavlith.task/task": t("pickTask"), "pavlith.contact/contact": t("pickContact"),
        "pavlith.mail/message": t("pickMessage"), "pavlith.drive/entry": t("pickEntry"),
    });

    async function togglePicker() {
        pickerOpen = !pickerOpen;
        pickerResults = []; pickerSearched = false;
        if (!pickerOpen) return;
        providers = [];
        referenceFailed = false;
        referenceBusy = true;
        const request = new AbortController();
        referenceScope = request;
        try {
            const found = await client.referenceProviders(request.signal);
            if (request.signal.aborted || !alive) return;
            providers = found;
            if (!found.some(provider => referenceProviderKey(provider) === pickerKind)) {
                pickerKind = found.some(provider => referenceProviderKey(provider) === owner + "/document")
                    ? owner + "/document" : found[0] ? referenceProviderKey(found[0]) : "";
            }
        } catch { if (!request.signal.aborted && alive) referenceFailed = true; }
        finally { if (referenceScope === request) { referenceScope = undefined; referenceBusy = false; } }
    }

    function selectedAddress() {
        const id = textEditor?.selectedBlockID();
        // Only identities present in the last saved snapshot are advertised.
        const stored = original ? (JSON.parse(original)[1] as RichDocument) : undefined;
        selectedBlockAddress = id && ref?.revision && stored && blockIDs(stored).has(id)
            ? `milo://${owner}/block/${id}` : "";
        blockMissing = !selectedBlockAddress;
    }

    async function openReference(uri: string) {
        if (busy || referenceBusy) return;
        referenceFailed = false;
        referenceBusy = true;
        const request = new AbortController();
        referenceScope = request;
        try {
            const target = parseResourceRef(uri);
            if (target?.owner === owner && target.type === "block" && validBlockID(target.id)) {
                const item = await client.locateBlock(target.id, request.signal);
                if (!item || item.id !== target.id || !validBlockID(item.documentId)) throw Error("Block unavailable");
                request.signal.throwIfAborted();
                if (item.documentId === ref?.id) {
                    blockAddress = uri;
                    jumpToBlock();
                    if (blockMissing) throw Error("Block unavailable in draft");
                } else {
                    await client.openBlock(item.documentId, target.id);
                }
            } else await client.openReference(uri, request.signal);
        } catch { if (!request.signal.aborted && alive) referenceFailed = true; }
        finally { if (referenceScope === request) { referenceScope = undefined; referenceBusy = false; } }
    }

    async function findReferences() {
        const provider = parseReferenceProvider(pickerKind);
        if (!provider || busy || referenceBusy || !pickerSearch.trim()) return;
        referenceFailed = false;
        referenceBusy = true;
        pickerResults = [];
        pickerSearched = false;
        const request = new AbortController();
        referenceScope = request;
        try {
            const matches = await client.findReferences(provider, pickerSearch, request.signal);
            if (!request.signal.aborted && alive) { pickerResults = matches; pickerSearched = true; }
        } catch { if (!request.signal.aborted && alive) referenceFailed = true; }
        finally { if (referenceScope === request) { referenceScope = undefined; referenceBusy = false; } }
    }

    function chooseReference(match: ReferenceMatch) {
        if (busy || referenceBusy) return;
        if (textEditor?.insertResourceReference(match.uri, match.label)) {
            pickerOpen = false;
            pickerResults = [];
            pickerSearched = false;
        } else referenceFailed = true;
    }
    function jumpToBlock() {
        const id = blockAddress.trim().replace(/^milo:\/\/pavlith\.document\/block\//, "");
        blockMissing = !validBlockID(id) || !textEditor?.focusBlock(id);
    }
    let dirty = $derived(!!ref && (ref.revision === 0 || JSON.stringify([title, content]) !== original));
    let canSave = $derived(dirty || hasUnassignedBlocks(content));
    let validTitle = $derived(!!title.trim() && new TextEncoder().encode(title.trim()).length <= 220 && !/\p{Cc}/u.test(title));
    $effect(() => onDirty(dirty || busy));

    function assign(next: Ref, name: string, body: RichDocument) {
        ref = next;
        title = name;
        content = body;
        original = JSON.stringify([name, body]);
        const label = Array.from(name).slice(0, 120).join("");
        onTitle({ en: label, ru: label });
    }
    // The domain commit has already succeeded. Route failure is not save failure.
    async function canonicalize(id: string) {
        if (currentResource === id) { canonicalFailed = false; return; }
        if (currentResource !== "new:" + id) return;
        try {
            const accepted = await onCanonicalize(id);
            if (alive && accepted) { currentResource = id; canonicalFailed = false; }
            else if (alive) canonicalFailed = true;
        } catch { if (alive) canonicalFailed = true; }
    }

    async function retryCanonicalize() {
        if (!ref || ref.revision < 1 || busy || dirty) return;
        busy = true;
        try { await canonicalize(ref.id); }
        finally { if (alive) busy = false; }
    }

    async function load() {
        scope?.abort();
        const request = new AbortController();
        scope = request;
        loading = true;
        editorReady = false;
        status = undefined;
        blocked = false;
        try {
            const target = documentResource(currentResource);
            if (!target) { ref = undefined; status = "missing"; return; }
            const stored = await client.read(target.id, request.signal);
            if (!alive || request.signal.aborted) return;
            if (stored) {
                persisted = true;
                try {
                    const normalized = checkedContent(stored.content) as RichDocument["content"];
                    assign({ id: stored.id, revision: stored.revision }, stored.title, {version: 1, content: normalized});
                    await canonicalize(stored.id);
                } catch { ref = undefined; status = "unsupported"; }
            } else if (target.fresh && !persisted) {
                assign({ id: target.id, revision: 0 }, t("untitled"), emptyDocument());
            } else { ref = undefined; status = "missing"; }
        } catch { if (alive && !request.signal.aborted) { ref = undefined; status = "failed"; } }
        finally { if (scope === request && alive) loading = false; }
    }

    async function save() {
        if (!ref || busy || blocked || !canSave || !validTitle) return;
        const expected = ref;
        const name = title.trim();
        let body: RichDocument;
        try {
            const identified = assignBlockIDs(content, resourceID);
            body = {version: 1, content: checkedContent(identified) as RichDocument["content"]};
            serializeDocument(body);
        }
        catch { status = "unsupported"; return; }
        busy = true;
        status = undefined;
        const request = new AbortController();
        scope = request;
        try {
            await client.save(expected, name, body, request.signal);
            if (!alive || request.signal.aborted) return;
            persisted = true;
            assign({ id: expected.id, revision: expected.revision + 1 }, name, body);
            status = "saved";
            await canonicalize(expected.id);
            if (alive && !request.signal.aborted) onChanged();
        } catch {
            if (alive && !request.signal.aborted) { status = "saveFailed"; blocked = true; }
        } finally { if (alive) busy = false; }
    }
    async function remove() {
        if (!ref || ref.revision < 1 || busy || blocked) return;
        busy = true;
        try {
            await client.remove(ref);
            if (!alive) return;
            ref = undefined;
            busy = false;
            onDirty(false);
            onChanged();
            if (!await onClose(currentResource)) status = "missing";
        } catch { if (alive) { status = "deleteFailed"; blocked = true; } }
        finally { if (alive) busy = false; }
    }
    const embedContext = getAllContexts();
    function mountCollectionEmbed(element: HTMLElement, target: { collectionId: string; viewId: string | null }) {
        const component = mount(EmbeddedCollection, {
            target: element,
            context: embedContext,
            props: { client: collections, locale, ...target },
        });
        return () => { void unmount(component); };
    }

    onMount(() => {
        const stopAnchor = onResourceAnchor((value, acknowledge) => { pendingAnchor = { value, acknowledge }; });
        void untrack(load);
        return () => { alive = false; stopAnchor(); scope?.abort(); referenceScope?.abort(); };
    });
</script>

<div class="document-page">
    {#if loading}<p role="status">{t("loading")}</p>
    {:else if ref}
        <Toolbar aria-label={t("title")}>
            <Button size="sm" disabled={busy || blocked || !canSave || !validTitle} onclick={save}>{t("save")}</Button>
            <Button size="sm" variant="outline" disabled={busy} onclick={(event: MouseEvent & { currentTarget: HTMLElement }) => confirmReload.show(event.currentTarget)}>{t("reload")}</Button>
            {#if ref.revision > 0}
                <Button size="sm" variant="outline" disabled={busy || blocked} onclick={(event: MouseEvent & { currentTarget: HTMLElement }) => confirmDelete.show(event.currentTarget)}>{t("remove")}</Button>
            {/if}
            <span role="status">{busy ? t("saving") : dirty ? t("unsaved") : t("saved")}</span>
        </Toolbar>
        <label>{t("documentTitle")}<Input bind:value={title} disabled={busy} maxlength={220} /></label>
        <p class="address">{t("address")}: milo://pavlith.document/document/{ref.id}</p>
        {#if canonicalFailed}
            <p role="alert">{t("canonicalFailed")}</p>
            <Button size="sm" variant="outline" disabled={busy || dirty} onclick={retryCanonicalize}>{t("retry")}</Button>
        {/if}
        {#if ref.revision > 0}
            <label>{t("blockAddress")}<Input bind:value={blockAddress} disabled={busy} maxlength={96} /></label>
            <Button size="sm" variant="outline" disabled={busy || !blockAddress.trim()} onclick={jumpToBlock}>{t("jumpToBlock")}</Button>
            {#if blockMissing}<p role="alert">{t("blockMissing")}</p>{/if}
        {/if}
        <div class="reference-tools">
            <Button size="sm" variant="outline" disabled={busy || referenceBusy} onclick={togglePicker}>{t("pickReference")}</Button>
            <Button size="sm" variant="outline" disabled={busy || !ref.revision} onclick={selectedAddress}>{t("selectedBlockAddress")}</Button>
        </div>
        {#if selectedBlockAddress}<label>{t("address")}<input class="copy-address" value={selectedBlockAddress} readonly onfocus={(event) => event.currentTarget.select()} /></label>{/if}
        {#if pickerOpen}
            <div class="picker">
                <label>{t("pickType")}
                    <select bind:value={pickerKind} disabled={referenceBusy || busy} onchange={() => { pickerResults = []; pickerSearched = false; }}>
                        {#each providers as provider (referenceProviderKey(provider))}<option value={referenceProviderKey(provider)}>{pickerLabels[referenceProviderKey(provider)] ?? referenceProviderKey(provider)}</option>{/each}
                    </select>
                </label>
                <label>{t("search")}<Input bind:value={pickerSearch} maxlength={192} disabled={busy || referenceBusy} /></label>
                <Button size="sm" disabled={busy || referenceBusy || !pickerKind || !pickerSearch.trim()} onclick={findReferences}>{t("find")}</Button>
                {#each pickerResults as match (match.uri)}
                    <button class="match" type="button" disabled={busy || referenceBusy} onclick={() => chooseReference(match)}>{match.label}<small>{match.uri}</small></button>
                {/each}
                {#if pickerSearched && !pickerResults.length}<p role="status">{t("noReferences")}</p>{/if}
            </div>
        {/if}
        {#if referenceFailed}<p role="alert">{t("referenceFailed")}</p>{/if}
        <TextEditor {mountCollectionEmbed} bind:this={textEditor} bind:content editable={!busy} {labels} onReady={() => { editorReady = true; }} onOpenReference={(uri) => void openReference(uri)} openReferenceLabel={t("openReference")}>
            {#snippet collectionPicker(choose, cancel)}
                <CollectionPicker client={collections} {locale} {choose} {cancel} />
            {/snippet}
        </TextEditor>
    {:else if status === "failed"}
        <Button size="sm" onclick={load}>{t("retry")}</Button>
    {/if}
    {#if status && status !== "saved"}<p role="alert">{t(status)}</p>{/if}
    <ConfirmDialog bind:this={confirmDelete} title={t("remove")} description={t("deleteConfirm")}
        confirmLabel={t("remove")} cancelLabel={t("cancel")} errorMessage={t("deleteFailed")} destructive confirm={remove} />
    <ConfirmDialog bind:this={confirmReload} title={t("reload")} description={t("reloadConfirm")}
        confirmLabel={t("reload")} cancelLabel={t("cancel")} errorMessage={t("failed")} confirm={load} />
</div>

<style>
    .document-page { display: grid; align-content: start; gap: var(--milo-space-3); padding: var(--milo-space-4); min-width: 0; height: 100%; overflow: auto; }
    label { display: grid; gap: var(--milo-space-1); }
    .address { overflow-wrap: anywhere; color: var(--muted-foreground); }
    .reference-tools { display: flex; flex-wrap: wrap; gap: var(--milo-space-2); }
    .picker { display: grid; gap: var(--milo-space-2); border: 1px solid var(--border); padding: var(--milo-space-2); border-radius: var(--radius); }
    .picker select, .copy-address { width: 100%; background: var(--background); color: var(--foreground); border: 1px solid var(--border); padding: var(--milo-space-2); border-radius: var(--radius); }
    .match { display: grid; text-align: start; padding: var(--milo-space-2); border: 1px solid var(--border); border-radius: var(--radius); overflow-wrap: anywhere; }
    .match small { color: var(--muted-foreground); }
    [role="alert"] { color: var(--destructive); }
</style>
