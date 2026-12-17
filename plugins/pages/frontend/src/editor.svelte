<script lang="ts">
    import { onMount, untrack, mount, unmount, getAllContexts, tick } from "svelte";
    import EmbeddedCollection from "./embedded-collection.svelte";
    import CollectionPicker from "./collection-picker.svelte";
    import AttachmentImport from "./attachment-import.svelte";
    import RecordPageProperties from "./record-page-properties.svelte";
 import {localTemplateBlock} from "./templates.ts";
    import { defaultRecordViewAnchor, recordPageID, recordViewID, pageResourceAddress, duplicateRecordTitle } from "./record-page-navigation";
    import type { CollectionClient } from "./collections";
    import { Ellipsis } from "@lucide/svelte";
    import { Button } from "@milo-platform/ui/button";
    import { Input } from "@milo-platform/ui/input";
    import { Toolbar } from "@milo-platform/ui/toolbar";
    import { DropdownMenu, DropdownMenuTrigger, DropdownMenuContent, DropdownMenuItem } from "@milo-platform/ui/dropdown-menu";
    import { ConfirmDialog } from "@milo-platform/ui/confirm-dialog";
    import { TextEditor } from "@milo-platform/editor/rich-text";
    import { checkedContent } from "@milo-platform/editor/schema";
    import { emptyDocument, type RichDocument, type Node } from "@milo-platform/editor/document";
    import { documentResource, owner, type DocumentClient, type Ref, type PageContext, type PageOptions, type RecoveryDraft } from "./client";
    import { referenceProviderKey, parseReferenceProvider, type ReferenceProviderKey } from "@milo-platform/plugin-ui/integrations";
    import { ResourceLink, ResourcePicker, type ResourcePickerSelection } from "@milo-platform/view/resources";
    import { parseResourceRef } from "@milo-platform/plugin-ui/resource";
    import { blockIDs, hasUnassignedBlocks, validBlockID } from "@milo-platform/editor/blocks";
    import { resourceID } from "@milo-platform/plugin-ui/workspace";
    import { translator, type Locale } from "./i18n";
    import { pageActions } from "./page-actions";
    import { changedPage } from "./page-refresh.ts";
    import { blockMoveUndo, reverseBlockMove, type BlockMoveUndo } from "./block-transfer.ts";

    let { client, collections, locale, resource, templateMode = false, peek = false, initialViewAnchor, rememberViewAnchor, onResourceAnchor, onDirty, onTitle, onChanged, onDataChanged, onCanonicalize, onClose }: {
        client: DocumentClient; collections: CollectionClient; locale: Locale; resource: string; templateMode?: boolean; peek?: boolean;
        initialViewAnchor?: string; rememberViewAnchor?: (anchor: string) => void;
        onResourceAnchor: (listener: (value: string, acknowledge: () => void) => void) => () => void;
        onDirty: (value: boolean, saving?: boolean) => void; onTitle: (value: {en: string; ru: string}) => void;
        onChanged: () => void; onDataChanged: (listener: () => void) => () => void; onCanonicalize: (id: string) => Promise<boolean>; onClose: (resource: string) => Promise<boolean>;
    } = $props();
    const actions = untrack(() => pageActions(client, () => onChanged(), async () => {
        if (alive) { busy = false; await tick(); }
    }));
    let titleInput: HTMLInputElement | null = $state(null);
    let menuTitleFocus = false;
    let pageTools = $state(false);
    let pageMenuButton: HTMLButtonElement | null = $state(null);
    let pendingConfirmation: "reload" | "trash" | undefined;
    let titleFocusPending = $state(untrack(() => resource.startsWith("new:")));
    $effect(() => {
        if (titleFocusPending && titleInput && !loading && !busy) {
            titleInput.focus(); titleInput.select(); titleFocusPending = false;
        }
    });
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
    let slashDescriptions = $derived({
        paragraph: t("slashHintParagraph"),
        heading1: t("slashHintHeading1"),
        heading2: t("slashHintHeading2"),
        heading3: t("slashHintHeading3"),
        bullets: t("slashHintBullets"),
        ordered: t("slashHintOrdered"),
        taskList: t("slashHintTaskList"),
        quote: t("slashHintQuote"),
        toggle: t("slashHintToggle"),
        callout: t("slashHintCallout"),
        divider: t("slashHintDivider"),
        columns: t("slashHintColumns"),
        code: t("slashHintCode"),
        table: t("slashHintTable"),
        math: t("slashHintMath"),
        toc: t("slashHintToc"),
        reference: t("slashHintReference"),
        attachment: t("slashHintAttachment"),
        image: t("slashHintImage"),
        file: t("slashHintFile"),
        bookmark: t("slashHintBookmark"),
        collection: t("slashHintCollection"),
    });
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
    let propertyEditing = $state(false);
    let materializing = $state(false);
    let blocked = $state(false);
    let experience = $state.raw<PageContext | null>(null);
    let recovery = $state.raw<RecoveryDraft | null>(null);
    let checkpointToken = "";
    let checkpointSnapshot = $state("");
    let checkpointing = $state(false);
    let checkpointFailed = $state(false);
    let checkpointAttempt = $state("");
    let checkpointScope: AbortController | undefined;
    let experienceFailed = $state(false);
    let coverPicker = $state(false);
    let pageMove = $state(false);
    let editIcon = $state(false);
    let iconDraft = $state("");
    let copyFailed = $state(false);
    let locked = $derived(!!experience?.options.locked);
    let recoveryConflict = $derived(!!recovery && (!ref || recovery.revision !== ref.revision || locked));
    let dirty = $derived(!!ref && (ref.revision === 0 || JSON.stringify([title, content]) !== original));
    let cleanPage = $derived(!!ref?.revision && !dirty && !blocked && !busy && !checkpointing && !embedDrafts && !propertyEditing && !recovery);
    let viewId = untrack(() => recordPageID(resource) ? recordViewID(initialViewAnchor ?? "") : undefined);
    let viewRefreshPending = $state(false);
    let experienceRequest = 0;
    $effect(() => {
        if (viewRefreshPending && !loading && !busy) {
            viewRefreshPending = false;
            untrack(() => { if (ref?.revision) void refreshExperience(); });
        }
    });
    async function refreshExperience(signal?: AbortSignal) {
        const request = ++experienceRequest;
        const id = ref?.id;
        if (!id || !ref?.revision) { experience = null; return; }
        try {
            const value = await client.pageContext(id, signal, viewId);
            if (alive && request === experienceRequest && !signal?.aborted && ref?.id === id) { experience = value; return value; }
        } catch { if (alive && request === experienceRequest && !signal?.aborted) experienceFailed = true; }
    }
    async function options(changes: Partial<PageOptions>) {
        if (!ref?.revision || !experience || (templateMode && experience.options.revision!==ref.revision) || busy || propertyEditing || checkpointing || recovery || (changes.locked === true && !cleanPage)) return;
        busy = true;
        experienceFailed = false;
        try {
            await client.setPageOptions(ref.id, { ...experience.options, ...changes });
            const next = await refreshExperience();
            if (templateMode && ref && next) ref={...ref,revision:next.options.revision};
            onChanged();
        } catch { experienceFailed = true; await refreshExperience(); }
        finally { if (alive) busy = false; }
    }
    async function saveAsTemplate() {
        if(!cleanPage||!ref||!experience?.recordId||busy)return;
        busy=true;experienceFailed=false;
        try {
            const row=await collections.record(experience.recordId);
            if(!row)throw Error("Missing record");
            const id=await collections.templates.fromRecord({id:row.collectionId,revision:row.collectionRevision},row,ref.revision,title.trim());
            onChanged();await collections.templates.open(row.collectionId,id);
        }catch{experienceFailed=true;}finally{if(alive)busy=false;}
    }
    async function openNeighbor(id: string) {
        if (!cleanPage) return;
        try { await client.openRecordPage(id, "full", experience?.recordNavigation?.viewId); }
        catch { experienceFailed = true; }
    }
    async function openOwningCollection() {
        const navigation = experience?.recordNavigation;
        if (!cleanPage || !navigation) return;
        const destination = navigation.viewId ? "view/" + navigation.viewId : "collection/" + navigation.collectionId;
        try { await client.openReference(`milo://${owner}/${destination}`); }
        catch { experienceFailed = true; }
    }
    async function copyPageLink() {
        if (!ref?.revision) return;
        try { await navigator.clipboard.writeText(pageResourceAddress(owner,ref.id,experience?.recordId || recordPageID(currentResource))); copyFailed = false; }
        catch { copyFailed = true; }
    }
    async function duplicateOwnedRecord() {
        if (!cleanPage || !ref || !experience?.recordId || !experience.recordNavigation) return;
        const expected = ref, recordId = experience.recordId, nav = experience.recordNavigation;
        busy = true;
        experienceFailed = false;
        try {
            const row = await collections.record(recordId);
            if (!row || row.collectionId !== nav.collectionId || row.collectionRevision !== nav.collectionRevision)
                throw Error("Collection changed");
            const id = await collections.duplicateRecord({id:nav.collectionId,revision:nav.collectionRevision},
                row,duplicateRecordTitle(title,t("recordDuplicateSuffix")),expected.revision);
            if (!alive) return;
            await refreshExperience();
            onChanged();
            busy = false;
            if (peek) await tick();
            await client.openRecordPage(id);
        } catch { if (alive) experienceFailed = true; }
        finally { if (alive) busy = false; }
    }
    async function pageAction(kind: "duplicate" | "child" | "move", destination = "") {
        if (peek || !cleanPage || !ref || !experience || experience.recordId) return;
        busy = true;
        experienceFailed = false;
        try {
            if (kind === "duplicate") {
                await actions.duplicate({id:ref.id,revision:experience.treeRevision,documentRevision:ref.revision,
                    title,parent:experience.parent,kind:"page",hasChildren:false,icon:experience.options.icon,
                    favorite:experience.options.favorite,locked:locked},t("recordDuplicateSuffix"),true);
                return;
            }
            if (kind === "child") { await actions.create(ref.id, t("untitled")); return; }
            await client.moveTreeEntry({ id: ref.id, revision: experience.treeRevision }, destination);
            pageMove = false;
            await refreshExperience();
            onChanged();

        } catch { experienceFailed = true; }
        finally { if (alive) busy = false; }
    }
    async function clearRecovery() {
        if (!recovery || busy) return;
        const draft = recovery;
        busy = true;
        experienceFailed = false;
        try {
            await client.discardDraft({ id: draft.id, token: draft.token });
            checkpointToken = "";
            recovery = null;
            onChanged();
        } catch { experienceFailed = true; }
        finally { if (alive) busy = false; }
    }
    function restoreRecovery() {
        if (!recovery || recoveryConflict || busy || !ref) return;
        try {
            const body = checkedContent(recovery.content) as RichDocument["content"];
            checkpointToken = recovery.token;
            checkpointSnapshot = JSON.stringify([recovery.title, recovery.content]);
            title = recovery.title;
            content = { version: 1, content: body };
            recovery = null;
            blocked = false;
        } catch { experienceFailed = true; }
    }
    async function copyRecovery() {
        if (!recovery || busy) return;
        const draft = recovery;
        busy = true;
        experienceFailed = false;
        try {
            if(templateMode){
                const id=await client.copyTemplateDraft(draft,validRecoveryTitle(draft.title)?draft.title.trim():t("untitled"));
                checkpointToken="";recovery=null;onChanged();await client.open(id);return;
            }
            const body = structuredClone(draft.content);
            function clear(node: Node) {
                if (node.attrs) delete node.attrs.blockId;
                node.content?.forEach(clear);
            }
            clear(body.content);
            checkedContent(body);
            const id = resourceID();
            await client.save({ id, revision: 0 }, validRecoveryTitle(draft.title) ? draft.title.trim() : t("untitled"), body);
            await client.discardDraft({ id: draft.id, token: draft.token });
            checkpointToken = "";
            recovery = null;
            onChanged();
            // A committed recovery copy can hand off only after the modal is clean.
            if (peek) { busy = false; await tick(); }
            await client.open(id);
        } catch { experienceFailed = true; }
        finally { if (alive) busy = false; }
    }
    let movePicker = $state<string>();
    let moveUndo = $state.raw<BlockMoveUndo>();
    let moveRedo = $state(false);
    let status = $state<"moveBlockUndoFailed" | "moveBlockFailed" | "missing" | "failed" | "unsupported" | "saveFailed" | "deleteFailed" | "saved">();
    let scope: AbortController | undefined;
    let alive = true;
    let persisted = false;
    let currentResource = $state(untrack(() => resource));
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
        if (busy || propertyEditing || referenceBusy) return;
        referenceFailed = false;
        referenceBusy = true;
        const request = new AbortController();
        referenceScope = request;
        try {
            const target = parseResourceRef(uri);
            if (target?.owner === owner && target.type === "block" && validBlockID(target.id)) {
                if(templateMode&&localTemplateBlock(content,uri)) {
                    blockAddress=uri;jumpToBlock();
                    if(blockMissing)throw Error("Template block unavailable");
                    return;
                }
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
    let canSave = $derived(dirty || hasUnassignedBlocks(content));
    const autosaveDelay = 1500;
    let canMoveBlock = $derived(!!ref?.revision && !dirty && !busy && !loading && !checkpointing && !embedDrafts && !propertyEditing && !blocked && !locked && !recovery);
    let canUndoBlockMove = $derived(!!moveUndo && cleanPage && !loading && !pickerOpen && !movePicker &&
        !referenceBusy && !coverPicker && !pageMove && !editIcon && !!textEditor?.autosaveReady() &&
        (ref?.id === moveUndo.destination.id && ref?.revision === moveUndo.destination.revision ||
            ref?.id === moveUndo.source.id && ref?.revision === moveUndo.source.revision));

    function selectMoveTarget(blockId: string) {
        if (!canMoveBlock) return;
        pickerOpen = false;
        status = undefined;
        movePicker = blockId;
    }

    async function pageParents(_provider: "page", search: string, cursor: string, signal: AbortSignal) {
        if (!ref) return { items: [], next: "" };
        const {items,next} = await client.pageParents(ref.id, search, cursor, signal);
        return {items: items.map(item => ({id:item.id,label:item.title,detail:t(item.kind === "folder" ? "treeNewFolder" : "pickDocument")})),next};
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
            const undo = blockMoveUndo(source, destination, blockId, content);
            await client.moveBlock(source, { id: destination.id, revision: destination.revision }, blockId);
            moveUndo = undo;
            moveRedo = false;
            if (!alive || request.signal.aborted) return;
            movePicker = undefined;
            onChanged();
            await load();
        } catch {
            if (alive && !request.signal.aborted) status = "moveBlockFailed";
        } finally { if (alive) busy = false; }
    }

    async function undoBlockMove() {
        const undo = moveUndo;
        if (!undo || !canUndoBlockMove || !textEditor?.autosaveReady()) return;
        busy = true;
        status = undefined;
        const request = new AbortController();
        scope = request;
        try {
            moveUndo = await reverseBlockMove(undo, client, request.signal);
            moveRedo = !moveRedo;
            if (!alive) return;
            onChanged();
            await load();
        } catch { if (alive) status = "moveBlockUndoFailed"; }
        finally { if (alive) busy = false; }
    }

    function validRecoveryTitle(name: string) { return !!name.trim() && new TextEncoder().encode(name.trim()).length <= 220 && !/\p{Cc}/u.test(name); }
    let validTitle = $derived(validRecoveryTitle(title));
    // Prevent modal dismissal during an in-flight write or nested draft.
    $effect(() => onDirty(dirty || busy || checkpointing || embedDrafts > 0 || propertyEditing || !!recovery,
        busy || checkpointing || embedDrafts > 0 || propertyEditing || materializing));

    // Persist a detached checkpoint earlier than the domain save. Editing
    // remains enabled; an intervening edit schedules a new snapshot.
    $effect(() => {
        if (!ref || loading || busy || checkpointing || locked || recovery || !editorReady) return;
        const snapshot = JSON.stringify([title, content]);
        if (snapshot === original ? !checkpointToken || (checkpointFailed && snapshot === checkpointAttempt) : snapshot === checkpointSnapshot || snapshot === checkpointAttempt) return;
        const timer = setTimeout(() => { void checkpointCurrent(); }, 600);
        return () => clearTimeout(timer);
    });
    async function checkpointCurrent() {
        if (!ref || loading || busy || checkpointing || locked || recovery || !editorReady) return;
        const expected = ref, name = title, body = content;
        const snapshot = JSON.stringify([name, body]);
        if (snapshot === checkpointSnapshot && snapshot !== original) return;
        const request = new AbortController();
        checkpointScope = request;
        checkpointing = true;
        checkpointAttempt = snapshot;
        try {
            if (snapshot === original) {
                if (checkpointToken) await client.discardDraft({ id: expected.id, token: checkpointToken });
                checkpointToken = "";
                checkpointSnapshot = "";
            } else {
                checkedContent(body);
                checkpointToken = await client.checkpoint(expected, name, body, checkpointToken, request.signal);
                checkpointSnapshot = snapshot;
            }
            checkpointFailed = false;
            if (alive && !request.signal.aborted) onChanged();
        } catch { if (alive && !request.signal.aborted) checkpointFailed = true; }
        finally { if (checkpointScope === request) { checkpointScope = undefined; if (alive) checkpointing = false; } }
    }

    // Do not create an untouched new page just because revision is zero.
    // Any actual title/body edit restarts this debounce. Use the same save
    // operation and revision checks as the explicit Save button.
    $effect(() => {
        if (!ref || loading || busy || checkpointing || blocked || embedDrafts || propertyEditing || !validTitle || !editorReady ||
            !textEditor || pickerOpen || movePicker || referenceBusy || locked || recovery || coverPicker || pageMove || editIcon || JSON.stringify([title, content]) === original) return;
        let timer: ReturnType<typeof setTimeout>;
        let stopped = false;
        function attempt() {
            if (stopped || !alive || loading || busy || checkpointing || blocked || embedDrafts || propertyEditing || !validTitle || pickerOpen || movePicker || referenceBusy || locked || recovery || coverPicker || pageMove || editIcon) return;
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
        if (embedDrafts || propertyEditing || checkpointing) return;
        scope?.abort();
        const request = new AbortController();
        scope = request;
        loading = true;
        movePicker = undefined;
        editorReady = false;
        status = undefined;
        blocked = false;
        experience = null;
        recovery = null;
        checkpointToken = "";
        checkpointSnapshot = "";
        checkpointAttempt = "";
        checkpointFailed = false;
        try {
            const record = recordPageID(currentResource);
            let target = documentResource(currentResource);
            if (record) {
                materializing = true;
                try { target = {id:await collections.ensureRecordPage(record,request.signal),fresh:false}; }
                finally { if (scope === request) materializing = false; }
            }
            if (!target) { ref = undefined; status = "missing"; return; }
            let stored = await client.read(target.id, request.signal);
            const draft = await client.recoverDraft(target.id, request.signal);
            if (!stored && target.fresh && !templateMode && !draft) {
                await client.createTreeEntry("page", "", t("untitled"), target.id);
                stored = await client.read(target.id, request.signal);
                titleFocusPending = true;
            }
            if (!alive || request.signal.aborted) return;
            if (stored) {
                persisted = true;
                try {
                    const normalized = checkedContent(stored.content) as RichDocument["content"];
                    assign({ id: stored.id, revision: stored.revision }, stored.title, {version: 1, content: normalized});
                    await canonicalize(stored.id);
                    await client.visitPage(stored.id).catch(() => {});
                    const context = await refreshExperience(request.signal);
                    if (record && context?.recordId !== record) throw Error("Record page owner changed");
                    if (!templateMode && !record && context?.recordId) {
                        // Restored document-ID tabs hand off before mounting an editor.
                        // Recovery stays keyed by the same body in the canonical tab.
                        ref=undefined;
                        const anchor=pendingAnchor;
                        try {
                            if(anchor&&validBlockID(anchor.value)) await client.openBlock(stored.id,anchor.value);
                            else await client.openRecordPage(context.recordId);
                            anchor?.acknowledge();pendingAnchor=undefined;
                            if(!await onClose(currentResource)) status="failed";
                        } catch {status="failed";}
                        return;
                    }
                    if (alive && !request.signal.aborted) onChanged();
                } catch { ref = undefined; status = "unsupported"; }
            } else if (!record && ((target.fresh && !persisted) || draft?.revision === 0)) {
                assign({ id: target.id, revision: 0 }, t("untitled"), emptyDocument());
            } else { ref = undefined; status = "missing"; }
            if (draft && alive && !request.signal.aborted) {
                // A commit may have succeeded before its response or cleanup.
                const candidate = checkedContent(draft.content);
                if (stored && stored.title === draft.title && original === JSON.stringify([draft.title, {version: 1, content: candidate}])) {
                    await client.discardDraft({ id: draft.id, token: draft.token });
                } else recovery = draft;
            }
        } catch { if (alive && !request.signal.aborted) { ref = undefined; status = "failed"; } }
        finally { if (scope === request && alive) loading = false; }
    }

    async function save() {
        if (!ref || busy || checkpointing || embedDrafts || propertyEditing || blocked || !canSave || !validTitle || !editorReady || !textEditor || locked || recovery) return;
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
            checkpointToken = await client.checkpoint(expected, name, body, checkpointToken, request.signal);
            checkpointSnapshot = JSON.stringify([name, body]);
            checkpointFailed = false;
            await client.save(expected, name, body, request.signal);
            if (!alive || request.signal.aborted) return;
            persisted = true;
            assign({ id: expected.id, revision: expected.revision + 1 }, name, body);
            status = "saved";
            await canonicalize(expected.id);
            await client.discardDraft({id: expected.id, token: checkpointToken}).then(() => { checkpointToken = ""; checkpointSnapshot = ""; checkpointAttempt = ""; }).catch(() => {});
            if (expected.revision === 0) await client.visitPage(expected.id).catch(() => {});
            await refreshExperience(request.signal);
            if (alive && !request.signal.aborted) onChanged();
        } catch {
            if (alive && !request.signal.aborted) { status = "saveFailed"; blocked = true; }
        } finally { if (alive) busy = false; }
    }
    async function remove() {
        if (peek || !ref || ref.revision < 1 || dirty || busy || checkpointing || embedDrafts || propertyEditing || blocked || locked || recovery) return;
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
        if (!loading && !busy) void refreshExperience();
    }
    function mountResourceReference(element: HTMLElement, uri: string, label: string) {
        const localBlock=templateMode&&!!localTemplateBlock(content,uri);
        const component = mount(ResourceLink, {
            target: element, context: embedContext,
            props: { address: uri, label, subscribe: localBlock?undefined:client.subscribeResource, preview: localBlock?undefined:client.previewResource, open: () => void openReference(uri), get locale() { return locale; }, inline: true },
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
            props: { client: collections, documents: client, get locale() { return locale; }, get disabled() { return busy || propertyEditing || locked; }, ...target, onChanged: notifyEmbed, onDataChanged: subscribeEmbed, onDirty: setDirty },
        });
        return () => { setDirty(false); disposed = true; void unmount(component); };
    }

    let dataRefreshPending = $state(false);
    let dataRefreshing = $state(false);
    let dataRefreshScope: AbortController | undefined;
    function refreshablePage() {
        return alive && !templateMode && cleanPage && !loading && editorReady &&
            !pickerOpen && !movePicker && !referenceBusy && !coverPicker && !pageMove && !editIcon &&
            textEditor?.autosaveReady() ? ref : undefined;
    }
    async function refreshPageData() {
        const request = new AbortController();
        dataRefreshScope = request;
        dataRefreshing = true;
        dataRefreshPending = false;
        try {
            const page = await changedPage(refreshablePage, client.pageHeader, client.read, request.signal);
            if (page) {
                const normalized = checkedContent(page.content) as RichDocument["content"];
                assign({ id: page.id, revision: page.revision }, page.title, { version: 1, content: normalized });
            }
            if (alive && !request.signal.aborted) await refreshExperience(request.signal);
        } catch { if (alive && !request.signal.aborted) experienceFailed = true; }
        finally { if (alive) dataRefreshing = false; }
    }
    $effect(() => {
        if (dataRefreshPending && !dataRefreshing && !busy && !loading && !checkpointing && !embedDrafts && !propertyEditing) {
            untrack(() => { void refreshPageData(); });
        }
    });

    onMount(() => {
        const stopAnchor = onResourceAnchor((value, acknowledge) => {
            const activeView = recordPageID(currentResource) ? recordViewID(value) : undefined;
            if (value === "page-title") { titleFocusPending = true; acknowledge(); } else if (activeView || (value === defaultRecordViewAnchor && recordPageID(currentResource))) {
                viewId = activeView;
                rememberViewAnchor?.(value);
                acknowledge();
                viewRefreshPending = true;
            } else {
                pendingAnchor = { value, acknowledge };
            }
        });
        void untrack(load);
        const stopData = onDataChanged(() => { dataRefreshPending = true; });
        return () => { alive = false; stopAnchor(); stopData(); scope?.abort(); referenceScope?.abort(); checkpointScope?.abort(); dataRefreshScope?.abort(); };
    });
</script>

<div class="document-page" class:wide={experience?.options.wide} class:small={experience?.options.small}>
    {#if loading}<p role="status">{t("loading")}</p>
    {:else if ref}
        {#if experience?.recordNavigation}
            {@const navigation = experience.recordNavigation}
            <nav class="page-crumbs" aria-label={t("pageBreadcrumbs")}>
                <Button size="sm" variant="ghost" disabled={!cleanPage} onclick={() => void openOwningCollection()}>{navigation.collectionTitle}</Button>
                <span aria-hidden="true">/</span><span aria-current="page">{title}</span>
                <span class="record-neighbors">
                    <Button size="sm" variant="ghost" disabled={!cleanPage || !navigation.previous} aria-label={t("recordPagePrevious")} title={navigation.previous?.title} onclick={() => navigation.previous && void openNeighbor(navigation.previous.id)}>←</Button>
                    <Button size="sm" variant="ghost" disabled={!cleanPage || !navigation.next} aria-label={t("recordPageNext")} title={navigation.next?.title} onclick={() => navigation.next && void openNeighbor(navigation.next.id)}>→</Button>
                </span>
            </nav>
        {:else if experience?.path.length}
            <nav class="page-crumbs" aria-label={t("pageBreadcrumbs")}>
                {#each experience.path as crumb, index (crumb.id)}
                    {#if index > 0}<span aria-hidden="true">/</span>{/if}
                    {#if crumb.id === ref.id}<span aria-current="page">{title}</span>
                    {:else if crumb.kind === "page"}<Button size="sm" variant="ghost" onclick={() => client.open(crumb.id).catch(() => { experienceFailed = true; })}>{crumb.title}</Button>
                    {:else}<span>{crumb.title}</span>{/if}
                {/each}
            </nav>
        {/if}
        <Toolbar aria-label={t("title")} class="page-chrome">
            {#if peek}
                <Button size="sm" variant="outline" disabled={!cleanPage || !experience?.recordId} onclick={() => experience?.recordId && void openNeighbor(experience.recordId)}>{t("recordPageFull")}</Button>
            {/if}
                <DropdownMenu>
                    <DropdownMenuTrigger>
                        {#snippet child({props})}<Button {...props} bind:ref={pageMenuButton} size="icon-sm" variant="ghost" aria-label={t("pageOptions")} title={t("pageOptions")} disabled={busy || propertyEditing || checkpointing || !!recovery}><Ellipsis aria-hidden="true" /></Button>{/snippet}
                    </DropdownMenuTrigger>
                    <DropdownMenuContent align="start" onCloseAutoFocus={(event) => {
                        if (menuTitleFocus) { event.preventDefault(); menuTitleFocus = false; titleInput?.focus(); titleInput?.select(); }
                        else if (pendingConfirmation) {
                            const action = pendingConfirmation;
                            pendingConfirmation = undefined;
                            if (pageMenuButton) {
                                event.preventDefault();
                                (action === "trash" ? confirmDelete : confirmReload).show(pageMenuButton);
                            }
                        }
                    }}>
                        {#if experience && !(templateMode && dirty)}
                        {#if !templateMode && !experience.recordId}
                            <DropdownMenuItem disabled={!cleanPage || locked} onSelect={() => { menuTitleFocus = true; }}>{t("rename")}</DropdownMenuItem>
                            <DropdownMenuItem disabled={!cleanPage} onSelect={() => void client.openBeside(ref!.id)}>{t("recordPageBeside")}</DropdownMenuItem>
                            <DropdownMenuItem onSelect={() => void client.openGraph(ref!.id).catch(() => { experienceFailed = true; })}>{t("sidebarGraph")}</DropdownMenuItem>
                            <DropdownMenuItem disabled={!cleanPage} onSelect={() => void actions.folder(ref!.id, t("treeNewFolder")).catch(() => { experienceFailed = true; })}>{t("treeNewFolder")}</DropdownMenuItem>
                        {/if}
                        {#if !templateMode}<DropdownMenuItem onSelect={() => void options({ favorite: !experience?.options.favorite })}>{t(experience.options.favorite ? "pageUnfavorite" : "pageFavorite")}</DropdownMenuItem>{/if}
                        <DropdownMenuItem onSelect={() => { iconDraft = experience?.options.icon ?? ""; editIcon = true; }}>{t("pageIcon")}</DropdownMenuItem>
                        <DropdownMenuItem onSelect={() => { coverPicker = true; }}>{t("pageCover")}</DropdownMenuItem>
                        {#if experience.options.cover}<DropdownMenuItem onSelect={() => void options({cover:""})}>{t("pageRemoveCover")}</DropdownMenuItem>{/if}
                        <DropdownMenuItem onSelect={() => void options({ wide: !experience?.options.wide })}>{t(experience.options.wide ? "pageNormalWidth" : "pageFullWidth")}</DropdownMenuItem>
                        <DropdownMenuItem onSelect={() => void options({ small: !experience?.options.small })}>{t(experience.options.small ? "pageNormalText" : "pageSmallText")}</DropdownMenuItem>
                        {#if !templateMode}<DropdownMenuItem disabled={!locked && !cleanPage} onSelect={() => void options({locked: !locked})}>{t(locked ? "pageUnlock" : "pageLock")}</DropdownMenuItem>
                        <DropdownMenuItem onSelect={() => void copyPageLink()}>{t("pageCopyLink")}</DropdownMenuItem>
                        {#if experience.recordNavigation}<DropdownMenuItem disabled={!cleanPage} onSelect={() => void openOwningCollection()}>{t("relationCollectionOpen")}</DropdownMenuItem>{/if}
                        {#if experience.recordId}<DropdownMenuItem disabled={!cleanPage || !experience.recordNavigation} onSelect={() => void duplicateOwnedRecord()}>{t("recordDuplicate")}</DropdownMenuItem>
 <DropdownMenuItem disabled={!cleanPage} onSelect={()=>void saveAsTemplate()}>{t("templateSaveRecord")}</DropdownMenuItem>
                        {:else}<DropdownMenuItem disabled={peek || !cleanPage} onSelect={() => void pageAction("duplicate")}>{t("pageDuplicate")}</DropdownMenuItem>{/if}
                        <DropdownMenuItem disabled={peek || !cleanPage || !!experience.recordId} onSelect={() => void pageAction("child")}>{t("pageNewChild")}</DropdownMenuItem>
                        <DropdownMenuItem disabled={peek || !cleanPage || !!experience.recordId} onSelect={() => { pageMove = true; }}>{t("pageMoveTo")}</DropdownMenuItem>
                        {#if !peek && experience.parent && !experience.recordId}<DropdownMenuItem disabled={!cleanPage} onSelect={() => void pageAction("move")}>{t("treeMoveRoot")}</DropdownMenuItem>{/if}{/if}
                        {/if}
                        <DropdownMenuItem disabled={busy || checkpointing || !!embedDrafts || propertyEditing || blocked || !canSave || !validTitle || !editorReady || locked || !!recovery} onSelect={() => void save()}>{t("save")}</DropdownMenuItem>
                        <DropdownMenuItem disabled={busy || checkpointing || !!embedDrafts || propertyEditing} onSelect={() => { pendingConfirmation = "reload"; }}>{t("reload")}</DropdownMenuItem>
                        <DropdownMenuItem onSelect={() => { pageTools = !pageTools; }}>{t("address")}</DropdownMenuItem>
                        <DropdownMenuItem disabled={busy || propertyEditing || referenceBusy} onSelect={togglePicker}>{t("pickReference")}</DropdownMenuItem>
                        {#if !templateMode && !peek && ref.revision > 0 && experience && !experience.recordId}
                            <DropdownMenuItem variant="destructive" disabled={dirty || busy || checkpointing || !!embedDrafts || propertyEditing || blocked || locked || !!recovery} onSelect={() => { pendingConfirmation = "trash"; }}>{t("sidebarTrashMove")}</DropdownMenuItem>
                        {/if}
                    </DropdownMenuContent>
                </DropdownMenu>
            <span class="autosave-hint" role="status" title={t("autosaveHint")}>{busy ? t("saving") : dirty ? t("unsaved") : t("saved")}</span>
            {#if checkpointFailed}<span role="alert">{t("pageCheckpointFailed")}</span>{/if}
        </Toolbar>
        {#if experience?.options.cover}
            <div class="page-cover">
                <ResourceLink address={experience.options.cover} label={t("pageCover")} subscribe={client.subscribeResource} preview={client.previewResource} media={client.readResourceMedia} open={() => void openReference(experience!.options.cover)} {locale} />
            </div>
        {/if}
        {#if locked}<p role="status">{t("pageLocked")}</p>{/if}
        <div class="page-heading">
            {#if experience?.options.icon}<span class="page-icon" aria-hidden="true">{experience.options.icon}</span>{/if}
            <Input bind:ref={titleInput} class="page-title" aria-label={t("documentTitle")} bind:value={title} disabled={busy || propertyEditing || locked || !!recovery} maxlength={220} />
        </div>
        {#if experience?.recordId}
            {#key experience.recordId}
                <RecordPageProperties client={collections} documents={client} id={experience.recordId} {locale}
                    disabled={dirty || busy || checkpointing || !!embedDrafts || blocked || locked || !!recovery || pickerOpen || !!movePicker || referenceBusy || coverPicker || pageMove || editIcon}
                    onDirty={(value) => { propertyEditing = value; }} onChanged={notifyEmbed} onDataChanged={subscribeEmbed} />
            {/key}
        {/if}
        {#if editIcon}
            <div class="reference-tools">
                <Input aria-label={t("pageIcon")} bind:value={iconDraft} maxlength={16} />
                <Button size="sm" onclick={() => { if (new TextEncoder().encode(iconDraft).length <= 32) { editIcon = false; void options({icon: iconDraft}); } }}>{t("save")}</Button>
                <Button size="sm" variant="ghost" onclick={() => { editIcon = false; }}>{t("cancel")}</Button>
            </div>
        {/if}
        {#if coverPicker}
            <ResourcePicker discover={signal => discoverFiles("image", signal)} load={(key, search, cursor, signal) => searchFiles("image", key, search, cursor, signal)} {locale}
                labels={{type:t("pageCover"),search:t("resourceSearch"),find:t("find"),loading:t("resourceLoading"),failed:t("referenceFailed"),empty:t("noReferences"),noProviders:t("noResourceProviders"),retry:t("retry"),cancel:t("cancel"),more:t("editorMoreFiles")}}
                disabled={busy} onPick={({item}) => { coverPicker = false; void options({cover:item.id}); }} onCancel={() => { coverPicker = false; }} />
        {/if}
        {#if pageMove}
            <ResourcePicker local={["page"]} load={pageParents} {locale} browse
                labels={{type:t("pageMoveTo"),search:t("findDestinationPage"),find:t("find"),loading:t("loading"),failed:t("failed"),empty:t("noDestinationPages"),noProviders:t("noDestinationPages"),retry:t("retry"),cancel:t("cancel")}}
                disabled={!cleanPage} onPick={({item}) => void pageAction("move",item.id)} onCancel={() => { pageMove = false; }} />
        {/if}
        {#if copyFailed || experienceFailed}<p role="alert">{t("pageActionFailed")}</p>{/if}
        {#if pageTools}
        {#if !templateMode}<p class="address">{t("address")}: {pageResourceAddress(owner,ref.id,experience?.recordId || recordPageID(currentResource))}</p>{/if}
        {#if ref.revision > 0}
            <label>{t("blockAddress")}<Input bind:value={blockAddress} disabled={busy} maxlength={96} /></label>
            <Button size="sm" variant="outline" disabled={busy || !blockAddress.trim()} onclick={jumpToBlock}>{t("jumpToBlock")}</Button>
            {#if blockMissing}<p role="alert">{t("blockMissing")}</p>{/if}
        {/if}
        <div class="reference-tools">
            <Button size="sm" variant="outline" disabled={busy || propertyEditing || referenceBusy} onclick={togglePicker}>{t("pickReference")}</Button>
            <Button size="sm" variant="outline" disabled={templateMode || busy || !ref.revision} onclick={selectedAddress}>{t("selectedBlockAddress")}</Button>
        </div>
        {#if selectedBlockAddress}<label>{t("address")}<input class="copy-address" value={selectedBlockAddress} readonly onfocus={(event) => event.currentTarget.select()} /></label>{/if}
        {/if}
        {#if canonicalFailed}
            <p role="alert">{t("canonicalFailed")}</p>
            <Button size="sm" variant="outline" disabled={busy || dirty} onclick={retryCanonicalize}>{t("retry")}</Button>
        {/if}
        {#if pickerOpen}
            <ResourcePicker discover={discoverPicker} load={searchPicker} {locale}
                defaultProvider={referenceProviderKey({ owner, type: "document" })}
                labels={{ type: t("pickType"), search: t("resourceSearch"), find: t("find"), loading: t("resourceLoading"),
                    failed: t("referenceFailed"), empty: t("noReferences"), noProviders: t("noResourceProviders"),
                    retry: t("retry"), cancel: t("cancel") }}
                disabled={busy || propertyEditing || referenceBusy} onPick={chooseReference} onCancel={togglePicker} />
        {/if}
        {#if referenceFailed}<p role="alert">{t("referenceFailed")}</p>{/if}
        {#if movePicker}
            <ResourcePicker local={["page"]} load={moveTargets} {locale} browse
                labels={{ type: t("moveBlockToPage"), search: t("findDestinationPage"), find: t("find"), loading: t("loading"),
                    failed: t("failed"), empty: t("noDestinationPages"), noProviders: t("noDestinationPages"),
                    retry: t("retry"), cancel: t("cancel") }}
                disabled={!canMoveBlock} onPick={moveToTarget} onCancel={() => { movePicker = undefined; }} />
        {/if}
        <TextEditor variant="document" {mountCollectionEmbed} {mountResourceReference} {mountResourceAttachment} bind:this={textEditor} bind:content editable={!busy && !embedDrafts && !propertyEditing && !locked && !recovery} {labels} {blockLabels} {tableLabels} {slashLabels} {slashDescriptions} {colorLabels} {attachmentLabels} {bookmarkLabels} {outlineLabels} {mathLabels} onOpenExternal={client.openExternal} onFetchBookmarkMetadata={client.linkMetadata}
            moveToPage={{ label: t("moveBlockToPage"), enabled: !templateMode && canMoveBlock, run: selectMoveTarget }} onReady={() => { editorReady = true; }} onOpenReference={(uri) => void openReference(uri)} openReferenceLabel={t("openReference")}>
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
                    disabled={busy || propertyEditing || referenceBusy} onPick={({ item }) => { referenceFailed = !choose(item.id, item.label); }}
                    onCancel={cancel} />
                {:else}
                    <Button size="sm" variant="outline" onclick={cancel}>{t("cancel")}</Button>
                {/if}
                {#if kind !== "attachment"}
                    <AttachmentImport {client} {locale} {kind} {choose} {initialFile} disabled={busy || propertyEditing || referenceBusy} />
                {/if}
            {/snippet}
        </TextEditor>
    {:else if status === "failed"}
        <Button size="sm" onclick={load}>{t("retry")}</Button>
    {/if}
    {#if recovery && !loading}
        <section class="recovery-panel" aria-label={t("pageRecovery")}>
            <strong>{t("pageRecovery")}: {recovery.title}</strong>
            <p>{t(recoveryConflict ? "pageRecoveryConflict" : "pageRecoveryFound")}</p>
            {#if !recoveryConflict}<Button size="sm" disabled={busy} onclick={restoreRecovery}>{t("pageRestoreDraft")}</Button>{/if}
            <Button size="sm" variant="outline" disabled={busy} onclick={copyRecovery}>{t("pageDraftCopy")}</Button>
            <Button size="sm" variant="ghost" disabled={busy} onclick={clearRecovery}>{t("draftDiscard")}</Button>
            {#if experienceFailed}<p role="alert">{t("pageActionFailed")}</p>{/if}
        </section>
    {/if}
    {#if moveUndo}
        <Button size="sm" variant="outline" disabled={!canUndoBlockMove} onclick={undoBlockMove}>{t(moveRedo ? "moveBlockRedo" : "moveBlockUndo")}</Button>
    {/if}
    {#if status && status !== "saved"}<p role="alert">{t(status)}</p>{/if}
    <ConfirmDialog bind:this={confirmDelete} title={t("sidebarTrashMove")} description={t("sidebarTrashConfirm")}
        confirmLabel={t("sidebarTrashMove")} cancelLabel={t("cancel")} errorMessage={t("deleteFailed")} destructive confirm={remove} />
    <ConfirmDialog bind:this={confirmReload} title={t("reload")} description={t("reloadConfirm")}
        confirmLabel={t("reload")} cancelLabel={t("cancel")} errorMessage={t("failed")} confirm={load} />
</div>

<style>
    .document-page { display: grid; align-content: start; gap: var(--milo-space-3); padding: var(--milo-space-4) clamp(2.75rem, 6%, 5rem) 5rem; min-width: 0; height: 100%; overflow: auto; }
    .document-page:not(.wide) > :global(*) { width: min(100%, 48rem); margin-inline: auto; }
    .document-page.small { --milo-document-font-size: .875rem; }
    .document-page :global(.page-chrome) { justify-content: flex-end; border: 0; background: transparent; padding: 0; }
    .page-crumbs { display: flex; flex-wrap: wrap; align-items: center; gap: var(--milo-space-1); color: var(--muted-foreground); }
    .record-neighbors { display: flex; margin-inline-start: auto; gap: var(--milo-space-1); }
    .page-heading { display: flex; flex-direction: column; align-items: flex-start; gap: var(--milo-space-2); margin-block: var(--milo-space-4) var(--milo-space-2); }
    .page-heading :global(.page-title) { font-size: clamp(1.75rem, 4vw, 2.25rem); font-weight: 700; line-height: 1.2; height: auto; min-height: 3rem; width: 100%; padding-inline: 0; border-color: transparent; background: transparent; box-shadow: none; }
    .page-icon { font-size: 3rem; line-height: 1.2; }
    .page-cover { overflow: hidden; }
    .page-cover :global(img) { max-height: 16rem; width: 100%; object-fit: cover; }
    .recovery-panel { display: flex; flex-wrap: wrap; align-items: center; gap: var(--milo-space-2); border: 1px solid var(--border); border-radius: var(--radius); padding: var(--milo-space-3); }
    .recovery-panel p { width: 100%; }
    label { display: grid; gap: var(--milo-space-1); }
    .address { overflow-wrap: anywhere; color: var(--muted-foreground); }
    .autosave-hint { color: var(--muted-foreground); font-size: .75rem; }
    .reference-tools { display: flex; flex-wrap: wrap; gap: var(--milo-space-2); }
    .copy-address { width: 100%; background: var(--background); color: var(--foreground); border: 1px solid var(--border); padding: var(--milo-space-2); border-radius: var(--radius); }
    [role="alert"] { color: var(--destructive); }
</style>
