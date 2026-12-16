<script lang="ts">
    import { onMount, untrack, mount, unmount, getAllContexts } from "svelte";
    import EmbeddedCollection from "./embedded-collection.svelte";
    import CollectionPicker from "./collection-picker.svelte";
    import AttachmentImport from "./attachment-import.svelte";
    import type { CollectionClient } from "./collections";
    import { Button } from "@milo-platform/ui/button";
    import { Input } from "@milo-platform/ui/input";
    import { Toolbar } from "@milo-platform/ui/toolbar";
    import { ConfirmDialog } from "@milo-platform/ui/confirm-dialog";
    import { TextEditor } from "@milo-platform/editor/rich-text";
    import { checkedContent } from "@milo-platform/editor/schema";
    import { emptyDocument, serializeDocument, type RichDocument } from "@milo-platform/editor/document";
    import { documentResource, owner, type DocumentClient, type Ref } from "./client";
    import { referenceProviderKey, parseReferenceProvider, type ReferenceProviderKey } from "@milo-platform/plugin-ui/integrations";
    import { ResourceLink, ResourcePicker, type ResourcePickerSelection } from "@milo-platform/view/resources";
    import { parseResourceRef } from "@milo-platform/plugin-ui/resource";
    import { blockIDs, hasUnassignedBlocks, validBlockID } from "@milo-platform/editor/blocks";
    import { resourceID } from "@milo-platform/plugin-ui/workspace";
    import { translator, type Locale } from "./i18n";

    let { client, collections, locale, resource, onResourceAnchor, onDirty, onTitle, onChanged, onDataChanged, onCanonicalize, onClose }: {
        client: DocumentClient; collections: CollectionClient; locale: Locale; resource: string;
        onResourceAnchor: (listener: (value: string, acknowledge: () => void) => void) => () => void;
        onDirty: (value: boolean) => void; onTitle: (value: {en: string; ru: string}) => void;
        onChanged: () => void; onDataChanged: (listener: () => void) => () => void; onCanonicalize: (id: string) => Promise<boolean>; onClose: (resource: string) => Promise<boolean>;
    } = $props();
    let t = $derived(translator(locale));
    let labels = $derived({
        editor: t("editor"), toolbar: t("toolbar"), bold: t("bold"), italic: t("italic"), heading: t("heading"),
        bullets: t("bullets"), ordered: t("ordered"), quote: t("quote"), callout: t("callout"), divider: t("divider"), columns: t("editorColumns"), toggle: t("editorToggle"), taskList: t("editorTaskList"), taskItem: t("editorTaskItem"), code: t("code"), table: t("table"),
        addRow: t("addRow"), deleteTable: t("deleteTable"), undo: t("undo"), redo: t("redo"), invalid: t("invalid"),
        reference: t("reference"), referenceAddress: t("referenceAddress"), referenceLabel: t("referenceLabel"),
        insertReference: t("insertReference"), paragraph: t("paragraph"), heading1: t("heading1"), heading2: t("heading2"),
        heading3: t("heading3"), collection: t("embedInsert"), attachment: t("editorAttachment"), image: t("editorImage"), file: t("editorFile"), toc: t("editorTableOfContents"), math: t("editorMathBlock"), bookmark: t("editorBookmark"), transferSingle: t("editorTransferSingle"), transferPosition: t("editorTransferPosition"), slashMenu: t("slashMenu"), slashEmpty: t("slashEmpty"), cancel: t("cancel"),
    });
    let bookmarkLabels = $derived({ url: t("editorBookmarkURL"), title: t("editorBookmarkTitle"), description: t("editorBookmarkDescription"), save: t("save"), copy: t("editorBookmarkCopy"), copied: t("editorBookmarkCopied"), copyFailed: t("editorBookmarkCopyFailed"), open: t("editorBookmarkOpen"), openFailed: t("editorBookmarkOpenFailed"), fetch: t("editorBookmarkFetch"), fetching: t("editorBookmarkFetching"), fetchFailed: t("editorBookmarkFetchFailed"), siteName: t("editorBookmarkSiteName") });
    let mathLabels = $derived({ inline: t("editorMathInline"), block: t("editorMathBlock"), latex: t("editorMathLatex"), save: t("editorMathInsert"), hint: t("editorMathHint"), edit: t("editorMathEdit") });
    let outlineLabels = $derived({ title: t("editorTableOfContents"), empty: t("editorTableOfContentsEmpty"), untitled: t("editorUntitledHeading") });
    let attachmentLabels = $derived({ width: t("editorAttachmentWidth"), align: t("editorAttachmentAlign"), left: t("editorAttachmentLeft"), center: t("editorAttachmentCenter"), right: t("editorAttachmentRight"), caption: t("editorAttachmentCaption") });
    let colorLabels = $derived({
        colors: t("editorColors"), textColor: t("editorTextColor"), highlight: t("editorHighlight"), background: t("editorBackground"),
        blue: t("editorBlue"), green: t("editorGreen"), amber: t("editorAmber"), red: t("editorRed"), clear: t("editorColorDefault"),
    });
    let slashLabels = $derived({ text: t("slashText"), structure: t("slashStructure"), resources: t("slashResources") });
    let tableLabels = $derived({
        addColumn: t("tableAddColumn"), deleteColumn: t("tableDeleteColumn"),
        deleteRow: t("tableDeleteRow"), toggleHeader: t("tableToggleHeader"),
    });
    let blockLabels = $derived({
        blockActions: t("blockActions"), selectBlock: t("selectBlock"), addBlock: t("addBlock"), duplicateBlock: t("duplicateBlock"),
        moveBlockUp: t("moveBlockUp"), moveBlockDown: t("moveBlockDown"), deleteBlock: t("deleteBlock"),
        placeholder: t("blockPlaceholder"), toParagraph: t("blockToParagraph"), toHeading: t("blockToHeading"),
    });
    let ref = $state.raw<Ref>();
    let title = $state("");
    let content = $state.raw<RichDocument>(emptyDocument());
    let original = $state("");
    let loading = $state(true);
    let busy = $state(false);
    let embedDrafts = $state(0);
    let blocked = $state(false);
    let movePicker = $state<string>();
    let status = $state<"moveBlockFailed" | "missing" | "failed" | "unsupported" | "saveFailed" | "deleteFailed" | "saved">();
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
    async function discoverPicker(signal: AbortSignal) {
        return (await client.referenceProviders(signal)).map(provider => ({
            value: referenceProviderKey(provider), ...provider.presentation,
        }));
    }

    async function searchPicker(key: ReferenceProviderKey, search: string, _cursor: string, signal: AbortSignal) {
        const provider = parseReferenceProvider(key);
        if (!provider) throw Error("Invalid provider");
        const items = (await client.findReferences(provider, search, signal)).map(match => ({
            id: match.uri, label: match.label, detail: match.uri,
        }));
        return { items, next: "" };
    }

    async function discoverFiles(kind: "file" | "image", signal: AbortSignal) {
        return (await client.referenceProviders(signal)).filter(provider =>
            provider.operations.includes("file-search") && (kind === "file" || provider.operations.includes("media-read")))
            .map(provider => ({ value: referenceProviderKey(provider), ...provider.presentation }));
    }
    async function searchFiles(kind: "file" | "image", key: ReferenceProviderKey, search: string, cursor: string, signal: AbortSignal) {
        const provider = parseReferenceProvider(key);
        if (!provider) throw Error("Invalid provider");
        const page = await client.findFiles(provider, kind, search, cursor, signal);
        return { items: page.items.map(item => ({ id: item.uri, label: item.label, detail: item.uri })), next: page.next };
    }

    function togglePicker() {
        movePicker = undefined;
        pickerOpen = !pickerOpen;
        referenceFailed = false;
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

    function chooseReference({ item }: ResourcePickerSelection<ReferenceProviderKey>) {
        if (busy || referenceBusy) return;
        if (textEditor?.insertResourceReference(item.id, item.label)) pickerOpen = false;
        else referenceFailed = true;
    }
    function jumpToBlock() {
        const id = blockAddress.trim().replace(/^milo:\/\/pavlith\.document\/block\//, "");
        blockMissing = !validBlockID(id) || !textEditor?.focusBlock(id);
    }
    let dirty = $derived(!!ref && (ref.revision === 0 || JSON.stringify([title, content]) !== original));
    let canSave = $derived(dirty || hasUnassignedBlocks(content));
    const autosaveDelay = 1500;
    let canMoveBlock = $derived(!!ref?.revision && !dirty && !busy && !embedDrafts && !blocked);

    function selectMoveTarget(blockId: string) {
        if (!canMoveBlock) return;
        pickerOpen = false;
        status = undefined;
        movePicker = blockId;
    }

    async function moveTargets(_provider: "page", search: string, cursor: string, signal: AbortSignal) {
        const { items, next } = await client.listPages(search, cursor, signal);
        return { items: items.filter(item => item.id !== ref?.id).map(item => ({ id: item.id, label: item.title })), next };
    }

    async function moveToTarget({ item }: ResourcePickerSelection<"page">) {
        if (!canMoveBlock || !ref || !movePicker || ref.id === item.id) return;
        const source = ref;
        const blockId = movePicker;
        const request = new AbortController();
        scope = request;
        busy = true;
        status = undefined;
        try {
            const destination = await client.pageHeader(item.id, request.signal);
            if (!destination || destination.id !== item.id || destination.revision < 1) throw Error("Missing destination");
            await client.moveBlock(source, { id: destination.id, revision: destination.revision }, blockId);
            if (!alive || request.signal.aborted) return;
            movePicker = undefined;
            onChanged();
            await load();
        } catch {
            if (alive && !request.signal.aborted) status = "moveBlockFailed";
        } finally { if (alive) busy = false; }
    }

    let validTitle = $derived(!!title.trim() && new TextEncoder().encode(title.trim()).length <= 220 && !/\p{Cc}/u.test(title));
    $effect(() => onDirty(dirty || busy || embedDrafts > 0));

    // Do not create an untouched new page just because revision is zero.
    // Any actual title/body edit restarts this debounce. Use the same save
    // operation and revision checks as the explicit Save button.
    $effect(() => {
        if (!ref || loading || busy || blocked || embedDrafts || !validTitle || !editorReady ||
            !textEditor || pickerOpen || movePicker || referenceBusy || JSON.stringify([title, content]) === original) return;
        let timer: ReturnType<typeof setTimeout>;
        let stopped = false;
        function attempt() {
            if (stopped || !alive || loading || busy || blocked || embedDrafts || !validTitle || pickerOpen || movePicker || referenceBusy) return;
            if (!textEditor?.autosaveReady()) {
                timer = setTimeout(attempt, autosaveDelay);
                return;
            }
            void save();
        }
        timer = setTimeout(attempt, autosaveDelay);
        return () => { stopped = true; clearTimeout(timer); };
    });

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
        if (embedDrafts) return;
        scope?.abort();
        const request = new AbortController();
        scope = request;
        loading = true;
        movePicker = undefined;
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
        if (!ref || busy || embedDrafts || blocked || !canSave || !validTitle || !editorReady || !textEditor) return;
        const expected = ref;
        const name = title.trim();
        let body: RichDocument;
        try {
            body = textEditor.prepareForSave(resourceID);
        }
        catch { status = "unsupported"; blocked = true; return; }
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
        if (!ref || ref.revision < 1 || busy || embedDrafts || blocked) return;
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
    const embedListeners = new Set<() => void>();
    function subscribeEmbed(listener: () => void) {
        embedListeners.add(listener);
        const release = onDataChanged(listener);
        return () => { embedListeners.delete(listener); release(); };
    }
    function notifyEmbed() {
        for (const listener of embedListeners) listener();
        onChanged();
    }
    function mountResourceReference(element: HTMLElement, uri: string, label: string) {
        const component = mount(ResourceLink, {
            target: element, context: embedContext,
            props: { address: uri, label, subscribe: client.subscribeResource, preview: client.previewResource, open: () => void openReference(uri), get locale() { return locale; }, inline: true },
        });
        return () => { void unmount(component); };
    }
    function mountResourceAttachment(element: HTMLElement, uri: string, label: string) {
        const component = mount(ResourceLink, {
            target: element, context: embedContext,
            props: { address: uri, label, subscribe: client.subscribeResource, preview: client.previewResource,
                media: client.readResourceMedia, open: () => void openReference(uri), get locale() { return locale; } },
        });
        return () => { void unmount(component); };
    }
    function mountCollectionEmbed(element: HTMLElement, target: { collectionId: string; viewId: string | null }) {
        let dirtyEmbed = false, disposed = false;
        function setDirty(value: boolean) {
            if (disposed || value === dirtyEmbed) return;
            dirtyEmbed = value;
            embedDrafts += value ? 1 : -1;
        }
        const component = mount(EmbeddedCollection, {
            target: element,
            context: embedContext,
            props: { client: collections, documents: client, get locale() { return locale; }, get disabled() { return busy; }, ...target, onChanged: notifyEmbed, onDataChanged: subscribeEmbed, onDirty: setDirty },
        });
        return () => { setDirty(false); disposed = true; void unmount(component); };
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
            <Button size="sm" disabled={busy || !!embedDrafts || blocked || !canSave || !validTitle || !editorReady} onclick={save}>{t("save")}</Button>
            <Button size="sm" variant="outline" disabled={busy || !!embedDrafts} onclick={(event: MouseEvent & { currentTarget: HTMLElement }) => confirmReload.show(event.currentTarget)}>{t("reload")}</Button>
            {#if ref.revision > 0}
                <Button size="sm" variant="outline" disabled={busy || !!embedDrafts || blocked} onclick={(event: MouseEvent & { currentTarget: HTMLElement }) => confirmDelete.show(event.currentTarget)}>{t("remove")}</Button>
            {/if}
            <span role="status">{busy ? t("saving") : dirty ? t("unsaved") : t("saved")}</span>
            <span class="autosave-hint">{t("autosaveHint")}</span>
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
            <ResourcePicker discover={discoverPicker} load={searchPicker} {locale}
                defaultProvider={referenceProviderKey({ owner, type: "document" })}
                labels={{ type: t("pickType"), search: t("resourceSearch"), find: t("find"), loading: t("resourceLoading"),
                    failed: t("referenceFailed"), empty: t("noReferences"), noProviders: t("noResourceProviders"),
                    retry: t("retry"), cancel: t("cancel") }}
                disabled={busy || referenceBusy} onPick={chooseReference} onCancel={togglePicker} />
        {/if}
        {#if referenceFailed}<p role="alert">{t("referenceFailed")}</p>{/if}
        {#if movePicker}
            <ResourcePicker local={["page"]} load={moveTargets} {locale} browse
                labels={{ type: t("moveBlockToPage"), search: t("findDestinationPage"), find: t("find"), loading: t("loading"),
                    failed: t("failed"), empty: t("noDestinationPages"), noProviders: t("noDestinationPages"),
                    retry: t("retry"), cancel: t("cancel") }}
                disabled={!canMoveBlock} onPick={moveToTarget} onCancel={() => { movePicker = undefined; }} />
        {/if}
        <TextEditor {mountCollectionEmbed} {mountResourceReference} {mountResourceAttachment} bind:this={textEditor} bind:content editable={!busy && !embedDrafts} {labels} {blockLabels} {tableLabels} {slashLabels} {colorLabels} {attachmentLabels} {bookmarkLabels} {outlineLabels} {mathLabels} onOpenExternal={client.openExternal} onFetchBookmarkMetadata={client.linkMetadata}
            moveToPage={{ label: t("moveBlockToPage"), enabled: canMoveBlock, run: selectMoveTarget }} onReady={() => { editorReady = true; }} onOpenReference={(uri) => void openReference(uri)} openReferenceLabel={t("openReference")}>
            {#snippet collectionPicker(choose, cancel)}
                <CollectionPicker client={collections} {locale} {choose} {cancel} />
            {/snippet}
            {#snippet attachmentPicker(choose, cancel, kind, initialFile)}
                {#if !initialFile}
                <ResourcePicker discover={kind === "attachment" ? discoverPicker : signal => discoverFiles(kind, signal)}
                    load={kind === "attachment" ? searchPicker : (key, search, cursor, signal) => searchFiles(kind, key, search, cursor, signal)} {locale}
                    labels={{ type: kind === "image" ? t("editorImage") : kind === "file" ? t("editorFile") : t("editorAttachment"), search: t("resourceSearch"), find: t("find"), loading: t("resourceLoading"),
                        failed: t("referenceFailed"), empty: t("noReferences"), noProviders: t("noResourceProviders"),
                        retry: t("retry"), cancel: t("cancel"), more: t("editorMoreFiles") }}
                    disabled={busy || referenceBusy} onPick={({ item }) => { referenceFailed = !choose(item.id, item.label); }}
                    onCancel={cancel} />
                {:else}
                    <Button size="sm" variant="outline" onclick={cancel}>{t("cancel")}</Button>
                {/if}
                {#if kind !== "attachment"}
                    <AttachmentImport {client} {locale} {kind} {choose} {initialFile} disabled={busy || referenceBusy} />
                {/if}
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
    .autosave-hint { color: var(--muted-foreground); font-size: .75rem; }
    .reference-tools { display: flex; flex-wrap: wrap; gap: var(--milo-space-2); }
    .copy-address { width: 100%; background: var(--background); color: var(--foreground); border: 1px solid var(--border); padding: var(--milo-space-2); border-radius: var(--radius); }
    [role="alert"] { color: var(--destructive); }
</style>
