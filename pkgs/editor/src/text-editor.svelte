<!--
// Copyright © 2020, 2021 Anticrm Platform Contributors.
// Copyright © 2021, 2023, 2024 Hardcore Engineering Inc.
//
// Licensed under the Eclipse Public License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License. You may
// obtain a copy of the License at https://www.eclipse.org/legal/epl-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
//
// See the License for the specific language governing permissions and
// limitations under the License.
-->
<!-- Modified for Milo: local kit, JSON ownership, abort-bound lifecycle and toolbar. -->
<script lang="ts">
    import { Sigma, Braces, ChevronRight, Columns2, Database, Paperclip, Bookmark as BookmarkIcon, Image, File as FileIcon, Heading1, Heading2, Heading3, Link, List, ListChecks, ListOrdered, Minus, NotebookText, Pilcrow, Quote, Table } from "@lucide/svelte";
    import { Editor } from "@tiptap/core";
    import { Fragment } from "@tiptap/pm/model";
    import { NodeSelection, Selection, TextSelection } from "@tiptap/pm/state";
    import { onMount, untrack, type Snippet } from "svelte";
    import type { EditorState, Transaction } from "@tiptap/pm/state";
    import { Button } from "@milo-platform/ui/button";
    import { DropdownMenu, DropdownMenuTrigger, DropdownMenuContent, DropdownMenuItem, DropdownMenuSeparator } from "@milo-platform/ui/dropdown-menu";
    import { BlockClipboard } from "./block-clipboard.ts";
    import { blockAction, blockAtPointer, moveBlocks, selectedBlocks, identifyBlocks, setBlockBackground, setAttachmentLayout, updateBookmark, turnBlocksInto, type BlockAction, type BlockType } from "./block-actions.ts";
    import { Input } from "@milo-platform/ui/input";
    import { backgroundBlockTypes, editorColors, validReference, validCollectionEmbed, attachmentLayout, validBookmark, type BookmarkData, type AttachmentLayout, type EditorColor } from "./extensions.ts";
    import { hostedCollectionEmbed, type CollectionEmbedMount } from "./collection-node-view.ts";
    import { hostedResourceReference, hostedResourceAttachment, hostedBookmark, type ResourceReferenceMount } from "./reference-node-view.ts";
    import { hostedTableOfContents } from "./outline.ts";
    import { HostedMathInline, HostedMathBlock, insertInlineMath, changeMath, validMathLatex } from "./math.ts";
    import { isAddressableBlock, validBlockID } from "@milo-platform/editor/blocks";
    import { matchSlash, filterSlash, moveSlash, allowsSlashParagraph, slashCommands, slashGroups, executeSlash, executeSlashReference, insertCollectionAtParagraph, insertResourceAttachmentAtParagraph, insertBookmarkAtParagraph, insertMathBlockAtParagraph, transferredFiles, hasExternalFiles, transferredFileKind, type SlashMatch, type SlashCommandID, type SlashGroup } from "./slash-commands.ts";
    import { Toolbar } from "@milo-platform/ui/toolbar";
    import { connectEditor, type EditorHandle } from "./adapter";
    import { emptyDocument, parseDocument, serializeDocument, type RichDocument } from "@milo-platform/editor/document";
    import { editorKit, checkedContent, boundedTransactions } from "./schema.ts";

    const colorSections = ["textColor", "highlight", "background"] as const;
    type ColorSection = typeof colorSections[number];

    interface Props {
        content?: RichDocument;
        editable?: boolean;
        variant?: "compact" | "document";
        onOpenReference?: (uri: string) => void;
        openReferenceLabel?: string;
        moveToPage?: { label: string; enabled: boolean; run: (blockId: string) => void };
        colorLabels?: Record<ColorSection | EditorColor | "colors" | "clear", string>;
        slashLabels?: Record<SlashGroup, string>;
        slashDescriptions?: Partial<Record<SlashCommandID, string>>;
        tableLabels?: Record<"addColumn" | "deleteColumn" | "deleteRow" | "toggleHeader", string>;
        blockLabels?: Record<BlockAction | "blockActions" | "placeholder" | "toParagraph" | "toHeading" | "selectBlock", string>;
        onReady?: () => void;
        mountCollectionEmbed?: CollectionEmbedMount;
        mountResourceReference?: ResourceReferenceMount;
        mountResourceAttachment?: ResourceReferenceMount;
        attachmentLabels?: Record<"width" | "align" | "left" | "center" | "right" | "caption", string>;
        outlineLabels?: { title: string; empty: string; untitled: string };
        mathLabels?: { inline: string; block: string; latex: string; save: string; hint: string; edit: string };
        bookmarkLabels?: Record<"url" | "title" | "description" | "save" | "copy" | "copied" | "copyFailed", string> & { open?: string; openFailed?: string; fetch?: string; fetching?: string; fetchFailed?: string; siteName?: string };
        onOpenExternal?: (url: string, signal: AbortSignal) => Promise<boolean>;
        onFetchBookmarkMetadata?: (url: string, signal: AbortSignal) => Promise<{ title: string; description: string; siteName: string } | null>;
        collectionPicker?: Snippet<[(collectionId: string, viewId: string | null) => boolean, () => void]>;
        attachmentPicker?: Snippet<[(uri: string, label: string) => boolean, () => void, "attachment" | "image" | "file", File | undefined]>;
        labels: Record<"editor" | "toolbar" | "bold" | "italic" | "heading" | "bullets" | "ordered" | "quote" | "code" | "table" | "addRow" | "deleteTable" | "undo" | "redo" | "invalid" | "reference" | "referenceAddress" | "referenceLabel" | "insertReference" | "callout" | "divider" | "columns" | "toggle" | "taskList" | "taskItem" | "paragraph" | "heading1" | "heading2" | "heading3" | "slashMenu" | "slashEmpty" | "cancel", string> & { toc?: string; collection?: string; attachment?: string; image?: string; file?: string; bookmark?: string; math?: string; transferSingle?: string; transferPosition?: string };
    }

    let { content = $bindable(emptyDocument()), editable = true, variant = "compact", labels, onOpenReference, openReferenceLabel, blockLabels, tableLabels, slashLabels, slashDescriptions, colorLabels, moveToPage, onReady, mountCollectionEmbed, mountResourceReference, mountResourceAttachment, attachmentLabels, outlineLabels, mathLabels, bookmarkLabels, onOpenExternal, onFetchBookmarkMetadata, collectionPicker, attachmentPicker }: Props = $props();
    let element: HTMLElement;
    let body: HTMLDivElement;
    let slashMenuElement = $state<HTMLDivElement>();
    let formatPosition = $state<{ x: number; y: number }>();
    let editingBodyFocused = $state(false);
    let blockMenu = $state(false);
    let colorMenu = $state(false);
    let blockTop = $state(0);
    let slashPosition = $state({ x: 0, y: 0 });
    let dropTop = $state<number>();
    let dragging: EditorState | undefined;
    let dropMove: { state: EditorState; position: number; transaction?: Transaction } | undefined;
    const dragType = "application/x-milo-editor-blocks";
    const commandIcons = { paragraph: Pilcrow, heading1: Heading1, heading2: Heading2, heading3: Heading3,
        bullets: List, taskList: ListChecks, ordered: ListOrdered, quote: Quote, toggle: ChevronRight, callout: NotebookText, divider: Minus, columns: Columns2, code: Braces, table: Table, reference: Link, attachment: Paperclip, image: Image, file: FileIcon, bookmark: BookmarkIcon, toc: List, math: Sigma, collection: Database };
    const menuActions = ["duplicateBlock", "moveBlockUp", "moveBlockDown", "deleteBlock"] as const;
    let blockRange = $derived.by(() => {
        void transaction;
        return editor ? selectedBlocks(editor.state) : undefined;
    });
    let movableBlockID = $derived.by(() => {
        if (!editor || !blockRange || blockRange.first.index !== blockRange.last.index ||
            !editor.schema.nodes.doc.validContent(Fragment.from(blockRange.first.node))) return undefined;
        const id = blockRange.first.node.attrs.blockId;
        return validBlockID(id) ? id : undefined;
    });
    let canColorBlocks = $derived.by(() => {
        if (!editor || !blockRange) return false;
        for (let index = blockRange.first.index; index <= blockRange.last.index; index++) {
            if (backgroundBlockTypes.includes(blockRange.parent.child(index).type.name)) return true;
        }
        return false;
    });
    let canTurnBlocks = $derived.by(() => {
        if (!editor || !blockRange) return false;
        const { first, last } = blockRange;
        for (let index = first.index; index <= last.index; index++) {
            if (!["paragraph", "heading"].includes(blockRange.parent.child(index).type.name)) return false;
            if (!blockRange.parent.canReplaceWith(index, index + 1, editor.schema.nodes.heading)) return false;
        }
        return true;
    });
    let showPlaceholder = $derived.by(() => {
        void transaction;
        return editable && !!editor?.isEmpty && editor.state.doc.childCount === 1 && editor.state.doc.firstChild?.type.name === "paragraph";
    });

    function updateBlockTop() {
        if (!editor || !body) return;
        const block = editor.view.nodeDOM(selectedBlocks(editor.state).from);
        const target = block instanceof Element ? block.getBoundingClientRect() : undefined;
        const bounds = body.getBoundingClientRect();
        if (target) blockTop = target.top - bounds.top;
        const selection = editor.state.selection;
        if (allowsSlashParagraph(selection)) {
            const paragraph = editor.view.nodeDOM(selection.$from.before());
            if (paragraph instanceof Element) {
                const rect = paragraph.getBoundingClientRect();
                slashPosition = { x: rect.left - bounds.left, y: rect.top - bounds.top };
            }
        }
        if (!editor.isEditable || !(selection instanceof TextSelection) || selection.empty) {
            formatPosition = undefined;
            return;
        }
        const anchor = editor.view.coordsAtPos(selection.from);
        const head = editor.view.coordsAtPos(selection.to);
        formatPosition = {
            x: (anchor.top === head.top ? (anchor.left + head.right) / 2 : anchor.left) - bounds.left,
            y: anchor.top - bounds.top,
        };
    }

    function applyBlockTransaction(tr: Transaction | undefined): boolean {
        if (!editor?.isEditable || !tr) return false;
        const before = editor.state.doc;
        editor.view.dispatch(tr);
        editor.commands.focus();
        return !editor.state.doc.eq(before);
    }

    function performBlockAction(action: BlockAction): boolean {
        return !!editor?.isEditable && applyBlockTransaction(blockAction(editor.state, action));
    }

    function turnSelectionInto(type: BlockType) {
        if (editor?.isEditable) applyBlockTransaction(turnBlocksInto(editor.state, type));
    }

    function setColor(section: ColorSection, color: EditorColor | null) {
        if (!editor?.isEditable) return;
        if (section === "background") {
            applyBlockTransaction(setBlockBackground(editor.state, color));
            return;
        }
        const chain = editor.chain().focus();
        if (color) chain.setMark(section, { color }).run();
        else chain.unsetMark(section).run();
    }

    function selectBlock(): boolean {
        if (!editor || !blockRange || blockRange.first.index !== blockRange.last.index) return false;
        return editor.chain().setNodeSelection(blockRange.from).focus().scrollIntoView().run();
    }

    function startBlockDrag(event: DragEvent) {
        if (!editor?.isEditable || !event.dataTransfer) return;
        dragging = editor.state;
        dropMove = undefined;
        event.dataTransfer.effectAllowed = "move";
        event.dataTransfer.setData(dragType, "1");
    }

    function endBlockDrag() {
        dragging = undefined;
        dropMove = undefined;
        dropTop = undefined;
    }

    function dropTarget(event: DragEvent) {
        if (!editor?.isEditable || !dragging || dragging.doc !== editor.state.doc ||
            !dragging.selection.eq(editor.state.selection) || !blockRange) return;
        const coordinates = editor.view.posAtCoords({ left: event.clientX, top: event.clientY });
        if (!coordinates) return;
        const positionAtPointer = coordinates.pos;
        const block = blockAtPointer(editor.state.doc, positionAtPointer);
        const element = editor.view.nodeDOM(block.start);
        if (!(element instanceof Element)) return;
        const bounds = element.getBoundingClientRect();
        const after = event.clientY > bounds.top + bounds.height / 2;
        const position = block.start + (after ? block.node.nodeSize : 0);
        if (dropMove?.state !== editor.state || dropMove.position !== position) {
            dropMove = { state: editor.state, position, transaction: moveBlocks(editor.state, position) };
        }
        if (!dropMove.transaction) return;
        return { transaction: dropMove.transaction, top: (after ? bounds.bottom : bounds.top) - body.getBoundingClientRect().top };
    }

    function overBlocks(event: DragEvent) {
        if (attachmentPicker && hasExternalFiles(event.dataTransfer)) {
            event.preventDefault();
            event.stopPropagation();
            if (event.dataTransfer) event.dataTransfer.dropEffect = editable && !pendingPicker ? "copy" : "none";
            return;
        }
        if (!event.dataTransfer?.types.includes(dragType)) return;
        event.stopPropagation();
        const target = dropTarget(event);
        event.dataTransfer.dropEffect = target ? "move" : "none";
        dropTop = target?.top;
        if (target) event.preventDefault();
    }

    function dropBlocks(event: DragEvent) {
        if (captureFileTransfer(event, event.dataTransfer)) return;
        if (!event.dataTransfer?.types.includes(dragType)) return;
        event.stopPropagation();
        event.preventDefault();
        const target = dropTarget(event);
        if (editor && target) applyBlockTransaction(target.transaction);
        endBlockDrag();
    }
    let editor = $state.raw<Editor>();
    let handle = $state.raw<EditorHandle>();
    let transaction = $state(0);
    let failed = $state(false);
    let showReference = $state(false);
    let referenceAddress = $state("");
    let referenceLabel = $state("");
    let applied = "";
    let focused = $state(false);
    let dismissed = $state("");
    let slashIndex = $state(0);
    let pendingReference = $state.raw<SlashMatch>();
    type PickerKind = "collection" | "attachment" | "image" | "file" | "bookmark" | "math";
    let pendingPicker = $state.raw<{ kind: PickerKind; instance: Editor; state: EditorState; match?: SlashMatch; file?: File }>();
    let transferError = $state<"transferSingle" | "transferPosition">();
    let bookmarkDraft = $state<BookmarkData>({ url: "", title: "", description: "", siteName: "" });
    let bookmarkEdit = $state.raw<{ instance: Editor; state: EditorState }>();
    let mathDraft = $state("x^2");
    let mathEdit = $state.raw<{ instance: Editor; state: EditorState }>();
    let metadataRequest: AbortController | undefined;
    let metadataBusy = $state(false);
    let metadataFailed = $state(false);
    function cancelMetadata() {
        metadataRequest?.abort();
        metadataRequest = undefined;
        metadataBusy = false;
        metadataFailed = false;
    }
    // Any new draft, closed picker or change of URL invalidates the response.
    $effect(() => {
        void bookmarkDraft.url;
        void bookmarkEdit;
        void pendingPicker;
        return () => { untrack(cancelMetadata); };
    });
    async function fetchBookmarkMetadata() {
        const load = onFetchBookmarkMetadata;
        const { url, title, description, siteName } = bookmarkDraft;
        if (!load || metadataBusy || !editable || !url.startsWith("https://") || !validBookmark({url, title, description, siteName})) return;
        const request = new AbortController();
        metadataRequest = request;
        metadataBusy = true;
        metadataFailed = false;
        try {
            const result = await load(url, request.signal);
            if (request.signal.aborted || metadataRequest !== request || bookmarkDraft.url !== url) return;
            if (!result) return;
            if (!validBookmark({ url, title: result.title, description: result.description, siteName: result.siteName })) throw Error("Invalid metadata");
            // Do not overwrite text entered while the request was in progress.
            if (bookmarkDraft.title === title && result.title) bookmarkDraft.title = result.title;
            if (bookmarkDraft.description === description && result.description) bookmarkDraft.description = result.description;
            if (bookmarkDraft.siteName === siteName && result.siteName) bookmarkDraft.siteName = result.siteName;
        } catch { if (!request.signal.aborted && metadataRequest === request) metadataFailed = true; }
        finally { if (metadataRequest === request) { metadataRequest = undefined; metadataBusy = false; } }
    }
    let slash = $derived.by(() => {
        void transaction;
        return editable && focused && !showReference && !pendingPicker && editor ? matchSlash(editor.state) : undefined;
    });
    let slashOptions = $derived(slash && slash.key !== dismissed ? filterSlash(slash.query, labels).filter(id =>
        (id !== "table" || editor?.state.selection.$from.parent.attrs.blockId == null) &&
        (id !== "collection" || !!collectionPicker && !!labels.collection) &&
        ((id !== "attachment" && id !== "image" && id !== "file") || !!attachmentPicker && !!labels[id]) &&
        (id !== "bookmark" || !!bookmarkLabels && !!labels.bookmark) &&
        (id !== "math" || !!mathLabels && !!labels.math)) : []);
    let slashOpen = $derived(!!slash && slash.key !== dismissed);
    let selectionIndex = $derived(Math.min(slashIndex, Math.max(0, slashOptions.length - 1)));
    let groupedCommands = $derived(slashGroups.map(group => ({
        group,
        commands: slashCommands.filter(item => item.group === group && slashOptions.includes(item.id)),
    })).filter(group => group.commands.length));
    let showFormatting = $derived(editable && (editingBodyFocused || colorMenu) && !!formatPosition && !slashOpen && !blockMenu && !showReference && !pendingPicker && !mathEdit);

    $effect(() => {
        void selectionIndex;
        const active = slashMenuElement?.querySelector('[aria-current="true"]');
        if (!(active instanceof HTMLElement) || !slashMenuElement) return;
        const top = active.offsetTop;
        const lower = top + active.offsetHeight - slashMenuElement.clientHeight;
        if (top < slashMenuElement.scrollTop) slashMenuElement.scrollTop = top;
        else if (lower > slashMenuElement.scrollTop) slashMenuElement.scrollTop = lower;
    });

    function updateSlash() {
        const next = editor ? matchSlash(editor.state) : undefined;
        if (!next || next.key !== dismissed) dismissed = "";
        slashIndex = 0;
    }

    function chooseSlash(id: SlashCommandID) {
        if (!editor || !slash || slash.key === dismissed || !slashOptions.includes(id)) return;
        const match = slash;
        if (id === "collection" || id === "attachment" || id === "image" || id === "file" || id === "bookmark" || id === "math") { openPicker(id, match); return; }
        if (id === "reference") {
            pendingReference = match;
            showReference = true;
            return;
        }
        if (executeSlash(editor, match, id)) {
            dismissed = match.key;
            editor.commands.focus();
        } else {
            failed = true;
        }
    }

    function slashKeyDown(event: KeyboardEvent): boolean {
        if (!slashOpen || !slash || event.isComposing || event.altKey || event.ctrlKey || event.metaKey || event.shiftKey) return false;
        if (event.key === "Escape") {
            dismissed = slash.key;
            return true;
        }
        if (!slashOptions.length) return false;
        if (event.key === "ArrowDown" || event.key === "ArrowUp") {
            slashIndex = moveSlash(selectionIndex, event.key === "ArrowDown" ? 1 : -1, slashOptions.length);
            return true;
        }
        if (event.key === "Enter") {
            chooseSlash(slashOptions[selectionIndex]);
            return true;
        }
        return false;
    }

    let selectedAttachment = $derived.by(() => {
        void transaction;
        const selection = editor?.state.selection;
        return selection instanceof NodeSelection && selection.node.type.name === "resourceAttachment"
            ? { position: selection.from, id: selection.node.attrs.blockId, ...attachmentLayout(selection.node.attrs) } : undefined;
    });
    function updateAttachment(expected: NonNullable<typeof selectedAttachment>, changes: Partial<AttachmentLayout>) {
        if (!editor?.isEditable || !editable) return;
        const selection = editor.state.selection;
        if (!(selection instanceof NodeSelection) || selection.node.type.name !== "resourceAttachment" ||
            selection.from !== expected.position || selection.node.attrs.blockId !== expected.id) return;
        const tr = setAttachmentLayout(editor.state, changes);
        if (tr) editor.view.dispatch(tr);
    }

    let selectedBookmark = $derived.by(() => {
        void transaction;
        const selection = editor?.state.selection;
        return selection instanceof NodeSelection && selection.node.type.name === "bookmark" ? selection.node.attrs : undefined;
    });
    function editBookmark() {
        if (!editor?.isEditable || !selectedBookmark || pendingPicker) return;
        bookmarkDraft = { url: selectedBookmark.url, title: selectedBookmark.title, description: selectedBookmark.description, siteName: selectedBookmark.siteName ?? "" };
        bookmarkEdit = { instance: editor, state: editor.state };
    }
    function closeBookmark() {
        cancelMetadata();
        bookmarkEdit = undefined;
        if (pendingPicker?.kind === "bookmark") cancelPicker();
        else editor?.commands.focus();
    }
    function saveBookmark() {
        if (!editor?.isEditable || !validBookmark(bookmarkDraft)) return;
        cancelMetadata();
        const edit = bookmarkEdit;
        if (edit) {
            if (editor !== edit.instance || editor.state.doc !== edit.state.doc ||
                !editor.state.selection.eq(edit.state.selection)) { closeBookmark(); return; }
            const tr = updateBookmark(editor.state, bookmarkDraft);
            if (tr) editor.view.dispatch(tr);
            closeBookmark();
        } else {
            finishPicker("bookmark", (instance, match) => insertBookmarkAtParagraph(instance, bookmarkDraft, match));
        }
    }

    let selectedMath = $derived.by(() => {
        void transaction;
        const selection = editor?.state.selection;
        return selection instanceof NodeSelection && ["inlineMath", "blockMath"].includes(selection.node.type.name)
            ? { latex: selection.node.attrs.latex as string } : undefined;
    });
    function openInlineMath() {
        if (!editor?.isEditable || !editable || mathEdit || pendingPicker || showReference) return;
        const selection = editor.state.selection;
        if (selection instanceof NodeSelection) {
            if (!selectedMath) return;
            mathDraft = selectedMath.latex;
        } else {
            if (!selection.$from.sameParent(selection.$to) || !["paragraph", "heading"].includes(selection.$from.parent.type.name)) return;
            const source = editor.state.doc.textBetween(selection.from, selection.to);
            mathDraft = validMathLatex(source) ? source : "x^2";
        }
        mathEdit = { instance: editor, state: editor.state };
    }
    function cancelMath() {
        mathEdit = undefined;
        if (pendingPicker?.kind === "math") cancelPicker();
        else editor?.commands.focus();
    }
    function saveMath() {
        if (!editor?.isEditable || !validMathLatex(mathDraft)) return;
        const edit = mathEdit;
        if (edit) {
            if (edit.instance !== editor || edit.state.doc !== editor.state.doc ||
                !edit.state.selection.eq(editor.state.selection)) { mathEdit = undefined; return; }
            const tr = editor.state.selection instanceof NodeSelection
                ? changeMath(editor.state, mathDraft) : insertInlineMath(editor.state, mathDraft);
            if (tr) editor.view.dispatch(tr);
            mathEdit = undefined;
            editor.commands.focus();
        } else {
            finishPicker("math", (instance, match) => insertMathBlockAtParagraph(instance, mathDraft, match));
        }
    }

    function selectedReference(): string | undefined {
        void transaction;
        const selection = editor?.state.selection;
        if (!(selection instanceof NodeSelection)) return;
        const node = selection.node.type.name === "resourceAttachment" ? selection.node.firstChild : selection.node;
        if (node?.type.name !== "resourceReference") return;
        const { uri, label } = node.attrs;
        if (validReference(uri, label)) return uri as string;
    }
    function openSelectedReference() {
        const uri = selectedReference();
        if (uri) onOpenReference?.(uri);
    }

    // These are the adapted upstream editor methods. The host retains
    // persistence and dirty-state ownership via the bound JSON content.
    export function isEditable(): boolean { return editor?.isEditable ?? false; }
    export function getContent(): RichDocument { return handle?.getDocument() ?? parseDocument(serializeDocument(content)); }
    export function focus(): void { handle?.focus(); }
    // Address lookup uses the current editor state, not HTML IDs or a
    // selector constructed from a resource URI. It never changes content.
    export function focusBlock(id: string): boolean {
        if (!editor || !validBlockID(id)) return false;
        let position: number | undefined, atom = false;
        editor.state.doc.descendants((node, pos) => {
            if (isAddressableBlock(node.type.name) && node.attrs.blockId === id) {
                atom = node.isAtom;
                position = atom ? pos : pos + 1;
            }
            return position === undefined;
        });
        if (position === undefined) return false;
        const target = position;
        const node = editor.view.domAtPos(target).node;
        let parent = node instanceof Element ? node : node.parentElement;
        while (parent && editor.view.dom.contains(parent)) {
            if (parent instanceof HTMLDetailsElement) parent.open = true;
            parent = parent.parentElement;
        }
        return atom ? editor.chain().setNodeSelection(target).focus().scrollIntoView().run()
            : editor.commands.command(({ tr }) => {
                tr.setSelection(Selection.near(tr.doc.resolve(target))).scrollIntoView();
                return true;
            }) && editor.commands.focus();
    }
    export function selectedBlockID(): string | undefined {
        const selection = editor?.state.selection;
        if (!selection) return;
        if (selection instanceof NodeSelection && isAddressableBlock(selection.node.type.name) && validBlockID(selection.node.attrs.blockId)) return selection.node.attrs.blockId as string;
        for (let depth = selection.$from.depth; depth >= 0; depth--) {
            const node = selection.$from.node(depth);
            if (isAddressableBlock(node.type.name) && validBlockID(node.attrs.blockId)) return node.attrs.blockId as string;
        }
    }
    // Do not interrupt a composition, open form, slash menu or block gesture.
    export function autosaveReady(): boolean {
        return !!editor?.isEditable && !!handle && !editor.view.composing &&
            !pendingPicker && !showReference && !bookmarkEdit && !mathEdit &&
            !blockMenu && !colorMenu && !dragging && !slashOpen;
    }

    // Validate the detached candidate before dispatching. Only ID attributes
    // change, so the existing ProseMirror history and selection stay mounted.
    export function prepareForSave(allocate: () => string): RichDocument {
        if (!editor || !handle || editor.view.composing) throw Error("Editor not ready");
        const tr = identifyBlocks(editor.state, allocate);
        const body: RichDocument = {
            version: 1,
            content: (tr?.doc ?? editor.state.doc).toJSON() as RichDocument["content"],
        };
        checkedContent(body);
        serializeDocument(body);
        if (tr) {
            editor.view.dispatch(tr);
            if (!editor.state.doc.eq(tr.doc)) throw Error("Identity assignment rejected");
        }
        return body;
    }

    export function setContent(newContent: RichDocument): void { content = newContent; }
    export function clear(): void { content = emptyDocument(); }

    export function insertResourceReference(uri: string, label: string): boolean {
        if (!editor?.isEditable || !validReference(uri, label)) return false;
        return editor.chain().focus().insertContent({
            type: "resourceReference",
            attrs: { uri, label },
        }).run();
    }

    // The host chooses the collection and optional saved view. Insertion
    // changes only the document; it does not create or mutate a collection.
    export function insertCollectionEmbed(collectionId: string, viewId: string | null = null): boolean {
        if (!editor?.isEditable || !validCollectionEmbed(collectionId, viewId)) return false;
        return editor.chain().focus().insertContent({
            type: "collectionEmbed",
            attrs: { collectionId, viewId },
        }).run();
    }

    function canPickBlock() {
        void transaction;
        const selection = editor?.state.selection;
        return !!editor?.isEditable && !!selection && allowsSlashParagraph(selection);
    }
    function openPicker(kind: PickerKind, match?: SlashMatch, file?: File) {
        if (!editor || pendingPicker || !canPickBlock() ||
            (kind === "collection" ? !collectionPicker : kind === "bookmark" ? !bookmarkLabels : kind === "math" ? !mathLabels : !attachmentPicker)) return;
        showReference = false;
        pendingReference = undefined;
        transferError = undefined;
        bookmarkEdit = undefined;
        mathEdit = undefined;
        if (kind === "math") mathDraft = "x^2";
        if (kind === "bookmark") bookmarkDraft = { url: "", title: "", description: "", siteName: "" };
        pendingPicker = { kind, instance: editor, state: editor.state, match, file };
    }
    function captureFileTransfer(event: ClipboardEvent | DragEvent, transfer: DataTransfer | null) {
        if (!attachmentPicker) return false;
        const files = transferredFiles(transfer);
        if (!files.length && !hasExternalFiles(transfer)) return false;
        // Never allow the WebView's default file navigation, even readonly.
        event.preventDefault();
        event.stopPropagation();
        if (!editor?.isEditable || !editable || pendingPicker || showReference) return true;
        transferError = undefined;
        if (files.length !== 1) { transferError = "transferSingle"; return true; }
        if ("clientX" in event) {
            const position = editor.view.posAtCoords({ left: event.clientX, top: event.clientY });
            if (!position) { transferError = "transferPosition"; return true; }
            const selection = Selection.near(editor.state.doc.resolve(position.pos));
            if (!(selection instanceof TextSelection) || !allowsSlashParagraph(selection)) {
                transferError = "transferPosition";
                return true;
            }
            editor.view.dispatch(editor.state.tr.setSelection(selection));
        }
        if (!canPickBlock()) { transferError = "transferPosition"; return true; }
        openPicker(transferredFileKind(files[0]), undefined, files[0]);
        return true;
    }
    function cancelPicker() {
        if (pendingPicker?.match) dismissed = pendingPicker.match.key;
        pendingPicker = undefined;
        editor?.commands.focus();
    }
    function finishPicker(kind: PickerKind, insert: (instance: Editor, match?: SlashMatch) => boolean): boolean {
        const pending = pendingPicker;
        if (!pending || pending.kind !== kind || !editor || !editor.isEditable ||
            pending.instance !== editor || pending.state.doc !== editor.state.doc ||
            !pending.state.selection.eq(editor.state.selection)) return false;
        const inserted = insert(editor, pending.match);
        if (inserted) {
            pendingPicker = undefined;
            editor.commands.focus();
        }
        return inserted;
    }
    function chooseCollection(collectionId: string, viewId: string | null): boolean {
        return finishPicker("collection", (instance, match) => insertCollectionAtParagraph(instance, collectionId, viewId, match));
    }
    function chooseAttachment(uri: string, label: string): boolean {
        const kind = pendingPicker?.kind;
        if (!kind || kind === "collection" || kind === "bookmark" || kind === "math") return false;
        return finishPicker(kind, (instance, match) => insertResourceAttachmentAtParagraph(instance, uri, label, match));
    }

    function cancelReference() {
        if (pendingReference) dismissed = pendingReference.key;
        pendingReference = undefined;
        showReference = false;
        referenceAddress = "";
        referenceLabel = "";
        editor?.commands.focus();
    }

    function insertReference() {
        const uri = referenceAddress.trim();
        const label = referenceLabel.trim();
        const inserted = pendingReference
            ? !!editor && executeSlashReference(editor, pendingReference, uri, label)
            : insertResourceReference(uri, label);
        if (inserted) {
            pendingReference = undefined;
            referenceAddress = "";
            referenceLabel = "";
            showReference = false;
            editor?.commands.focus();
        } else {
            failed = true;
        }
    }

    onMount(() => {
        const controller = new AbortController();
        const initial = untrack(() => content);
        const observer = new ResizeObserver(updateBlockTop);
        observer.observe(element);
        void connectEditor(options => {
            let instance: Editor | undefined;
            function mountDocument(document: RichDocument) {
                // Validate before destroying the current editor. Unknown
                // extension data is rejected, not silently stripped.
                const mount = untrack(() => mountCollectionEmbed);
                const mountReference = untrack(() => mountResourceReference);
                const mountAttachment = untrack(() => mountResourceAttachment);
                const extensions = [...editorKit(mount ? hostedCollectionEmbed(mount) : undefined, mountReference ? hostedResourceReference(mountReference) : undefined, {
                    taskLabel: () => labels.taskItem,
                    toggleLabel: () => labels.toggle,
                }, mountAttachment ? hostedResourceAttachment(mountAttachment) : undefined,
                    hostedBookmark(() => bookmarkLabels ?? { copy: "Copy link", copied: "Copied", copyFailed: "Copy failed" }, untrack(() => onOpenExternal)),
                    hostedTableOfContents(() => outlineLabels ?? { title: "Table of contents", empty: "No headings", untitled: "Untitled heading" }),
                    HostedMathInline, HostedMathBlock), boundedTransactions(() => { failed = true; })];
                if (untrack(() => blockLabels)) extensions.push(BlockClipboard);
                const json = checkedContent(document);
                instance?.destroy();
                blockMenu = false;
                colorMenu = false;
                endBlockDrag();
                pendingPicker = undefined;
                bookmarkEdit = undefined;
                mathEdit = undefined;
                transferError = undefined;
                pendingReference = undefined;
                showReference = false;
                dismissed = "";
                focused = false;
                instance = new Editor({
                    enableContentCheck: true,
                    element: options.element,
                    content: json,
                    editable: untrack(() => editable),
                    extensions,
                    editorProps: {
                        attributes: { class: "milo-rich-content", tabindex: "0", role: "textbox", "aria-multiline": "true", "aria-label": untrack(() => labels.editor), spellcheck: "true" },
                        handleClickOn: (_view, _pos, node, _nodePos, event, direct) => {
                            if (!direct || !onOpenReference || node.type.name !== "resourceReference" ||
                                (editable && !event.ctrlKey && !event.metaKey) ||
                                !validReference(node.attrs.uri, node.attrs.label)) return false;
                            if (event.target instanceof Element && event.target.closest('[data-resource-status="missing"], [data-resource-status="unavailable"]')) return true;
                            onOpenReference(node.attrs.uri as string);
                            return true;
                        },
                        handleKeyDown: (view, event) => {
                            if (view.composing) return false;
                            if (onOpenReference && event.key === "Enter" && (event.ctrlKey || event.metaKey) && selectedReference()) {
                                openSelectedReference();
                                return true;
                            }
                            if (blockLabels && editable && event.altKey && event.shiftKey && !event.ctrlKey && !event.metaKey) {
                                if (event.code === "KeyA") return selectBlock();
                                if (event.key === "ArrowUp") return performBlockAction("moveBlockUp");
                                if (event.key === "ArrowDown") return performBlockAction("moveBlockDown");
                            }
                            return slashKeyDown(event);
                        },
                    },
                    onFocus: () => { focused = true; },
                    onBlur: () => { focused = false; },
                    onTransaction: ({ transaction: tr }) => {
                        transaction++;
                        if (tr.docChanged || tr.selectionSet) {
                            updateSlash();
                            updateBlockTop();
                        }
                    },
                    onUpdate: ({ editor }) => {
                        const next: RichDocument = { version: 1, content: editor.getJSON() as RichDocument["content"] };
                        applied = serializeDocument(next);
                        failed = false;
                        options.onChange(next);
                    },
                    onContentError: ({ error }) => { throw error; },
                });
                editor = instance;
                updateBlockTop();
                applied = serializeDocument(document);
                failed = false;
            }
            mountDocument(options.document);
            return {
                getDocument: () => ({ version: 1, content: instance!.getJSON() as RichDocument["content"] }),
                setDocument: mountDocument,
                setEditable: value => instance?.setEditable(value),
                focus: () => { instance?.commands.focus(); },
                destroy: () => { instance?.destroy(); instance = undefined; editor = undefined; },
            };
        }, {
            element, document: initial, editable: untrack(() => editable), signal: controller.signal,
            onChange: next => { content = next; },
        }).then(value => {
            if (!controller.signal.aborted) { handle = value; onReady?.(); }
        }).catch(() => {
            if (!controller.signal.aborted) failed = true;
        });
        return () => { observer.disconnect(); controller.abort(); };
    });

    $effect(() => {
        if (!handle) return;
        const next = content;
        try {
            if (serializeDocument(next) !== applied) untrack(() => handle?.setDocument(next));
        } catch { failed = true; }
    });

    $effect(() => {
        handle?.setEditable(editable);
        if (!editable) {
            blockMenu = false;
            colorMenu = false;
            endBlockDrag();
            pendingPicker = undefined;
            bookmarkEdit = undefined;
            mathEdit = undefined;
            pendingReference = undefined;
            showReference = false;
        }
    });

    function active(name: string, attrs?: Record<string, unknown>) {
        // Selection changes update the toolbar even without content edits.
        void transaction;
        return editor?.isActive(name, attrs) ?? false;
    }
</script>

{#snippet formattingButtons()}
    <Button size="sm" variant={active("bold") ? "secondary" : "ghost"} aria-pressed={active("bold")} disabled={!editor}
        onmousedown={(event: MouseEvent) => event.preventDefault()} onclick={() => editor?.chain().focus().toggleBold().run()}>{labels.bold}</Button>
    <Button size="sm" variant={active("italic") ? "secondary" : "ghost"} aria-pressed={active("italic")} disabled={!editor}
        onmousedown={(event: MouseEvent) => event.preventDefault()} onclick={() => editor?.chain().focus().toggleItalic().run()}>{labels.italic}</Button>
    {#if colorLabels}
        <DropdownMenu bind:open={colorMenu}>
            <DropdownMenuTrigger>
                {#snippet child({ props })}<Button {...props} size="sm" variant="ghost" disabled={!editor}>{colorLabels.colors}</Button>{/snippet}
            </DropdownMenuTrigger>
            <DropdownMenuContent align="start" class="max-h-72 overflow-y-auto">
                {#each colorSections as section, index (section)}
                    {#if index > 0}<DropdownMenuSeparator />{/if}
                    <div role="group" aria-label={colorLabels[section]}>
                        <p class="slash-heading">{colorLabels[section]}</p>
                        {#each editorColors as color (color)}
                            <DropdownMenuItem disabled={section === "background" && !canColorBlocks} onSelect={() => setColor(section, color)}>
                                <span class="palette-swatch" data-milo-color={color} aria-hidden="true"></span>{colorLabels[color]}
                            </DropdownMenuItem>
                        {/each}
                        <DropdownMenuItem disabled={section === "background" && !canColorBlocks} onSelect={() => setColor(section, null)}>
                            {colorLabels.clear}
                        </DropdownMenuItem>
                    </div>
                {/each}
            </DropdownMenuContent>
        </DropdownMenu>
    {/if}
{/snippet}

<div class="rich-editor" class:document-surface={variant === "document"}>
    {#if editable}
        {#if variant === "compact" || active("table")}
        <Toolbar aria-label={labels.toolbar}>
            {#if variant === "compact"}
            {#if !formatPosition}{@render formattingButtons()}{/if}
            <Button size="sm" variant={active("heading", { level: 2 }) ? "secondary" : "ghost"} disabled={!editor} onclick={() => editor?.chain().focus().toggleHeading({ level: 2 }).run()}>{labels.heading}</Button>
            <Button size="sm" variant="ghost" disabled={!editor} onclick={() => editor?.chain().focus().toggleBulletList().run()}>{labels.bullets}</Button>
            <Button size="sm" variant="ghost" disabled={!editor} onclick={() => editor?.chain().focus().toggleOrderedList().run()}>{labels.ordered}</Button>
            <Button size="sm" variant="ghost" disabled={!editor} onclick={() => editor?.chain().focus().toggleBlockquote().run()}>{labels.quote}</Button>
            <Button size="sm" variant="ghost" disabled={!editor} onclick={() => editor?.chain().focus().toggleCodeBlock().run()}>{labels.code}</Button>
            {#if mathLabels}
                <Button size="sm" variant="ghost" disabled={!editor || !!pendingPicker || !!mathEdit || !!showReference}
                    onmousedown={(event: MouseEvent) => event.preventDefault()} onclick={openInlineMath}>{mathLabels.inline}</Button>
                <Button size="sm" variant="ghost" disabled={!canPickBlock() || !!pendingPicker || !!mathEdit || !!showReference}
                    onmousedown={(event: MouseEvent) => event.preventDefault()} onclick={() => openPicker("math")}>{mathLabels.block}</Button>
            {/if}
            <Button size="sm" variant="ghost" disabled={!editor} onclick={() => editor?.chain().focus().insertTable({ rows: 3, cols: 3, withHeaderRow: true }).run()}>{labels.table}</Button>
            {/if}
            {#if active("table")}
                <Button size="sm" variant="ghost" onclick={() => editor?.chain().focus().addRowAfter().run()}>{labels.addRow}</Button>
                {#if tableLabels}
                    <Button size="sm" variant="ghost" onclick={() => editor?.chain().focus().addColumnAfter().run()}>{tableLabels.addColumn}</Button>
                    <DropdownMenu>
                        <DropdownMenuTrigger>
                            {#snippet child({ props })}<Button {...props} size="sm" variant="ghost">{labels.table} ⋯</Button>{/snippet}
                        </DropdownMenuTrigger>
                        <DropdownMenuContent align="start">
                            <DropdownMenuItem onSelect={() => editor?.chain().focus().toggleHeaderRow().run()}>{tableLabels.toggleHeader}</DropdownMenuItem>
                            <DropdownMenuItem onSelect={() => editor?.chain().focus().deleteRow().run()}>{tableLabels.deleteRow}</DropdownMenuItem>
                            <DropdownMenuItem onSelect={() => editor?.chain().focus().deleteColumn().run()}>{tableLabels.deleteColumn}</DropdownMenuItem>
                            <DropdownMenuItem variant="destructive" onSelect={() => editor?.chain().focus().deleteTable().run()}>{labels.deleteTable}</DropdownMenuItem>
                        </DropdownMenuContent>
                    </DropdownMenu>
                {:else}
                    <Button size="sm" variant="ghost" onclick={() => editor?.chain().focus().deleteTable().run()}>{labels.deleteTable}</Button>
                {/if}
            {/if}
            {#if variant === "compact"}
            <Button size="sm" variant="ghost" disabled={!editor || !!pendingPicker} aria-expanded={showReference} onclick={() => { if (showReference) cancelReference(); else { pendingReference = undefined; showReference = true; } }}>{labels.reference}</Button>
            {#if collectionPicker && labels.collection}
                <Button size="sm" variant="ghost" disabled={!canPickBlock() || showReference || (!!pendingPicker && pendingPicker.kind !== "collection")}
                    aria-expanded={pendingPicker?.kind === "collection"}
                    onmousedown={(event: MouseEvent) => event.preventDefault()} onclick={() => pendingPicker ? cancelPicker() : openPicker("collection")}>{labels.collection}</Button>
            {/if}
            {#if attachmentPicker && labels.attachment}
                <Button size="sm" variant="ghost" disabled={!canPickBlock() || showReference || (!!pendingPicker && pendingPicker.kind !== "attachment")}
                    aria-expanded={pendingPicker?.kind === "attachment"}
                    onmousedown={(event: MouseEvent) => event.preventDefault()} onclick={() => pendingPicker ? cancelPicker() : openPicker("attachment")}>{labels.attachment}</Button>
            {/if}
            {#if onOpenReference && openReferenceLabel}
                <Button size="sm" variant="ghost" disabled={!selectedReference()} onclick={openSelectedReference}>{openReferenceLabel}</Button>
            {/if}
            <Button size="sm" variant="ghost" disabled={!editor} onclick={() => editor?.chain().focus().undo().run()}>{labels.undo}</Button>
            <Button size="sm" variant="ghost" disabled={!editor} onclick={() => editor?.chain().focus().redo().run()}>{labels.redo}</Button>
            {/if}
        </Toolbar>
        {/if}
        {#if mathLabels && selectedMath && !pendingPicker && !mathEdit}
            <Button size="sm" variant="outline" onmousedown={(event: MouseEvent) => event.preventDefault()} onclick={openInlineMath}>{mathLabels.edit}</Button>
        {/if}
        {#if mathLabels && (mathEdit || pendingPicker?.kind === "math")}
            <div class="math-fields">
                <label>{mathLabels.latex}<Input bind:value={mathDraft} maxlength={512} placeholder={"\\frac{a}{b}"} /></label>
                <small>{mathLabels.hint}</small>
                <Button size="sm" disabled={!validMathLatex(mathDraft)} onclick={saveMath}>{mathLabels.save}</Button>
                <Button size="sm" variant="ghost" onclick={cancelMath}>{labels.cancel}</Button>
            </div>
        {/if}
        {#if attachmentLabels && selectedAttachment && !pendingPicker}
            {@const selected = selectedAttachment}
            {#key selected.id ?? selected.position}
                <div class="attachment-layout">
                    <label>{attachmentLabels.width}
                        <input type="range" min="25" max="100" step="1" value={selected.width}
                            onchange={(event) => updateAttachment(selected, { width: event.currentTarget.valueAsNumber })} />
                        <small>{selected.width}%</small>
                    </label>
                    <div class="attachment-align" role="group" aria-label={attachmentLabels.align}>
                        {#each ["left", "center", "right"] as align}
                            <Button size="sm" variant={selected.align === align ? "secondary" : "outline"}
                                aria-pressed={selected.align === align}
                                onmousedown={(event: MouseEvent) => event.preventDefault()}
                                onclick={() => updateAttachment(selected, { align: align as AttachmentLayout["align"] })}>{attachmentLabels[align as AttachmentLayout["align"]]}</Button>
                        {/each}
                    </div>
                    <label>{attachmentLabels.caption}
                        <Input value={selected.caption} maxlength={512}
                            onchange={(event) => updateAttachment(selected, { caption: event.currentTarget.value })} />
                    </label>
                </div>
            {/key}
        {/if}
        {#if bookmarkLabels && selectedBookmark && !pendingPicker && !bookmarkEdit}
            <Button size="sm" variant="outline" onclick={editBookmark}>{labels.bookmark ?? bookmarkLabels.title}</Button>
        {/if}
        {#if bookmarkLabels && (pendingPicker?.kind === "bookmark" || bookmarkEdit)}
            <div class="reference-fields">
                <label>{bookmarkLabels.url}<Input bind:value={bookmarkDraft.url} placeholder="https://example.com" maxlength={2048} /></label>
                {#if onFetchBookmarkMetadata && bookmarkLabels.fetch}
                    <Button size="sm" variant="outline" disabled={metadataBusy || !bookmarkDraft.url.startsWith("https://") || !validBookmark(bookmarkDraft)} onclick={fetchBookmarkMetadata}>
                        {metadataBusy ? bookmarkLabels.fetching ?? bookmarkLabels.fetch : bookmarkLabels.fetch}
                    </Button>
                    {#if metadataFailed}<small role="alert">{bookmarkLabels.fetchFailed}</small>{/if}
                {/if}
                {#if bookmarkLabels.siteName}<label>{bookmarkLabels.siteName}<Input bind:value={bookmarkDraft.siteName} maxlength={128} /></label>{/if}
                <label>{bookmarkLabels.title}<Input bind:value={bookmarkDraft.title} maxlength={256} /></label>
                <label>{bookmarkLabels.description}<Input bind:value={bookmarkDraft.description} maxlength={1024} /></label>
                <Button size="sm" disabled={!validBookmark(bookmarkDraft)} onclick={saveBookmark}>{bookmarkLabels.save}</Button>
                <Button size="sm" variant="ghost" onclick={closeBookmark}>{labels.cancel}</Button>
            </div>
        {/if}
        {#if pendingPicker?.kind === "collection" && collectionPicker}
            {@render collectionPicker(chooseCollection, cancelPicker)}
        {:else if pendingPicker && pendingPicker.kind !== "collection" && pendingPicker.kind !== "bookmark" && pendingPicker.kind !== "math" && attachmentPicker}
            {@render attachmentPicker(chooseAttachment, cancelPicker, pendingPicker.kind, pendingPicker.file)}
        {/if}
        {#if transferError && labels[transferError]}<p role="alert">{labels[transferError]}</p>{/if}
        {#if showReference}
            <div class="reference-fields">
                <label>{labels.referenceAddress}<Input bind:value={referenceAddress} placeholder="milo://owner/type/id" maxlength={419} /></label>
                <label>{labels.referenceLabel}<Input bind:value={referenceLabel} maxlength={256} /></label>
                <Button size="sm" disabled={!editor || !validReference(referenceAddress.trim(), referenceLabel.trim())} onclick={insertReference}>{labels.insertReference}</Button>
                <Button size="sm" variant="ghost" onclick={cancelReference}>{labels.cancel}</Button>
            </div>
        {/if}
    {/if}
    {#if failed}<p role="alert" class="error">{labels.invalid}</p>{/if}
    <div class="editor-body" class:with-block-actions={editable && !!blockLabels} bind:this={body} role="group"
        onfocusin={() => { editingBodyFocused = true; }}
        onfocusout={(event) => { if (!(event.relatedTarget instanceof Node) || !body.contains(event.relatedTarget)) editingBodyFocused = false; }}>
        {#if editable && blockLabels && editor && blockRange}
            <div class="block-actions" style:top={`${blockTop}px`}>
                <Button variant="ghost" size="icon-xs" aria-label={blockLabels.addBlock} title={blockLabels.addBlock}
                    onclick={() => performBlockAction("addBlock")}><span aria-hidden="true">+</span></Button>
                <DropdownMenu bind:open={blockMenu}>
                    <DropdownMenuTrigger>
                        {#snippet child({ props })}
                            <Button {...props} variant="ghost" size="icon-xs" aria-label={blockLabels.blockActions} title={blockLabels.blockActions}
                                onpointerdown={undefined} onpointerup={undefined} onclick={() => { blockMenu = !blockMenu; }}
                                draggable="true" ondragstart={startBlockDrag} ondragend={endBlockDrag} class="block-handle">
                                <span aria-hidden="true">⠿</span>
                            </Button>
                        {/snippet}
                    </DropdownMenuTrigger>
                    <DropdownMenuContent align="start">
                        <DropdownMenuItem disabled={blockRange.first.index !== blockRange.last.index} onSelect={selectBlock}>
                            {blockLabels.selectBlock}
                        </DropdownMenuItem>
                        {#each menuActions as action (action)}
                            <DropdownMenuItem
                                disabled={action === "moveBlockUp" && blockRange.from === blockRange.parentStart || action === "moveBlockDown" && blockRange.to === blockRange.parentEnd}
                                variant={action === "deleteBlock" ? "destructive" : "default"}
                                onSelect={() => performBlockAction(action)}>{blockLabels[action]}</DropdownMenuItem>
                        {/each}
                        {#if moveToPage}
                            <DropdownMenuItem disabled={!moveToPage.enabled || !movableBlockID}
                                onSelect={() => { if (movableBlockID) moveToPage?.run(movableBlockID); }}>{moveToPage.label}</DropdownMenuItem>
                        {/if}
                        {#if variant === "document"}
                            <DropdownMenuSeparator />
                            <DropdownMenuItem disabled={!!pendingPicker} onSelect={() => { pendingReference = undefined; showReference = true; }}>{labels.reference}</DropdownMenuItem>
                            {#if onOpenReference && openReferenceLabel}<DropdownMenuItem disabled={!selectedReference()} onSelect={openSelectedReference}>{openReferenceLabel}</DropdownMenuItem>{/if}
                            {#if mathLabels}<DropdownMenuItem disabled={!!pendingPicker || !!mathEdit || !!showReference} onSelect={openInlineMath}>{mathLabels.inline}</DropdownMenuItem>{/if}
                            <DropdownMenuItem onSelect={() => editor?.chain().focus().undo().run()}>{labels.undo}</DropdownMenuItem>
                            <DropdownMenuItem onSelect={() => editor?.chain().focus().redo().run()}>{labels.redo}</DropdownMenuItem>
                        {/if}
                        {#if canTurnBlocks}
                            <DropdownMenuSeparator />
                            <DropdownMenuItem onSelect={() => turnSelectionInto("paragraph")}>{blockLabels.toParagraph}</DropdownMenuItem>
                            <DropdownMenuItem onSelect={() => turnSelectionInto("heading")}>{blockLabels.toHeading}</DropdownMenuItem>
                        {/if}
                    </DropdownMenuContent>
                </DropdownMenu>
            </div>
        {/if}
        {#if dropTop !== undefined}<div class="block-drop-line" style:top={`${dropTop}px`}></div>{/if}
        <div class="editor-surface" role="group" data-placeholder={showPlaceholder ? blockLabels?.placeholder : undefined} bind:this={element}
            ondragovercapture={overBlocks} ondropcapture={dropBlocks}
            onpastecapture={(event) => { captureFileTransfer(event, event.clipboardData); }}
            ondragleave={(event) => { if (!(event.relatedTarget instanceof Node) || !element.contains(event.relatedTarget)) dropTop = undefined; }}></div>
        {#if showFormatting && formatPosition}
            <div class="formatting-menu" style:--format-x={`${formatPosition.x}px`} style:top={`${formatPosition.y}px`}>
                <Toolbar aria-label={labels.toolbar}>
                    {@render formattingButtons()}
                </Toolbar>
            </div>
        {/if}
        {#if slashOpen}
            <div class="slash-menu" role="group" aria-label={labels.slashMenu} style:top={`${slashPosition.y}px`} style:--slash-x={`${slashPosition.x}px`} bind:this={slashMenuElement}>
                {#if !slashOptions.length}
                    <p role="status">{labels.slashEmpty}</p>
                {:else}
                    <span class="sr-only" role="status">{labels[slashOptions[selectionIndex]]}</span>
                    {#each groupedCommands as { group, commands } (group)}
                        {#if slashLabels}<p class="slash-heading">{slashLabels[group]}</p>{/if}
                        {#each commands as { id } (id)}
                            {@const Icon = commandIcons[id]}
                            {@const selected = id === slashOptions[selectionIndex]}
                            <Button size="sm" class="slash-command" variant={selected ? "secondary" : "ghost"} aria-current={selected ? "true" : undefined}
                                onmousedown={(event: MouseEvent) => event.preventDefault()} onclick={() => chooseSlash(id)}>
                                {#if variant === "document"}
                                    <span class="slash-command-icon"><Icon aria-hidden="true" /></span>
                                    <span class="slash-command-copy">
                                        <span class="slash-command-title">{labels[id]}</span>
                                        {#if slashDescriptions?.[id]}<span class="slash-command-hint">{slashDescriptions[id]}</span>{/if}
                                    </span>
                                {:else}<Icon aria-hidden="true" />{labels[id]}{/if}
                            </Button>
                        {/each}
                    {/each}
                {/if}
            </div>
        {/if}
    </div>
</div>

<style>
    .rich-editor { min-width: 0; border: 1px solid var(--border); border-radius: var(--radius); }
    .rich-editor :global([role="toolbar"]) { flex-wrap: wrap; }
    .document-surface { border: 0; border-radius: 0; }
    .document-surface .editor-body { padding-inline-start: 0; }
    .document-surface .block-actions { inset-inline-start: -2.5rem; }
    .document-surface .editor-surface { padding: 0; overflow: visible; }
    .document-surface .editor-surface[data-placeholder]::after { inset-inline-start: 0; inset-block-start: .35rem; }
    .document-surface .block-drop-line { inset-inline: 0; }
    .document-surface .editor-surface :global(.milo-rich-content) { font-size: var(--milo-document-font-size, 1rem); line-height: 1.6; min-height: 14rem; }
    .document-surface .editor-surface :global(.milo-rich-content:focus-visible) { outline: none; }
    .document-surface .editor-surface :global(h1) { font-size: 1.8em; margin-block: 1em .3em; }
    .document-surface .editor-surface :global(h2) { font-size: 1.5em; margin-block: .9em .3em; }
    .document-surface .editor-surface :global(h3) { font-size: 1.25em; margin-block: .75em .25em; }
    .document-surface .editor-surface :global(.milo-rich-content > :first-child) { margin-block-start: 0; }
    .editor-body { position: relative; }
    .with-block-actions { padding-inline-start: 2.5rem; }
    .block-actions { position: absolute; inset-inline-start: var(--milo-space-1); display: flex; z-index: 1; }
    .block-actions :global(.block-handle) { cursor: grab; }
    .math-fields { display: flex; flex-wrap: wrap; align-items: end; gap: var(--milo-space-2); padding: var(--milo-space-2); }
    .math-fields label { display: grid; gap: var(--milo-space-1); min-width: min(100%, 22rem); flex: 1; }
    .math-fields small { color: var(--muted-foreground); }
    .editor-surface :global(.milo-math-inline) { display: inline-flex; vertical-align: middle; max-width: 100%; }
    .editor-surface :global(.milo-math-block) { display: block; overflow-x: auto; padding: var(--milo-space-3); text-align: center; border: 1px solid var(--border); border-radius: var(--radius); }
    .editor-surface :global(.milo-math-inline code), .editor-surface :global(.milo-math-block code) { white-space: pre-wrap; overflow-wrap: anywhere; }
    .editor-surface :global(.milo-toc) { display: grid; gap: var(--milo-space-2); padding: var(--milo-space-3); border: 1px solid var(--border); border-radius: var(--radius); }
    .editor-surface :global(.milo-toc-list) { margin: 0; padding: 0; display: grid; list-style: none; gap: var(--milo-space-1); }
    .editor-surface :global(.milo-toc-level-2) { padding-inline-start: 1.25em; }
    .editor-surface :global(.milo-toc-level-3) { padding-inline-start: 2.5em; }
    .editor-surface :global(.milo-toc button) { width: 100%; padding: var(--milo-space-1); text-align: start; color: var(--foreground); border-radius: var(--radius); overflow-wrap: anywhere; }
    .editor-surface :global(.milo-toc button:hover) { background: var(--accent); }
    .editor-surface :global(.milo-toc-empty) { color: var(--muted-foreground); }
    .editor-surface :global(.milo-bookmark) { display: grid; gap: var(--milo-space-1); border: 1px solid var(--border); border-radius: var(--radius); padding: var(--milo-space-3); overflow-wrap: anywhere; }
    .editor-surface :global(.milo-bookmark-site) { color: var(--muted-foreground); font-size: .75em; font-weight: 500; }
    .editor-surface :global(.milo-bookmark-address) { color: var(--muted-foreground); font-size: .875em; }
    .editor-surface :global(.milo-bookmark-actions) { display: flex; flex-wrap: wrap; gap: var(--milo-space-2); }
    .editor-surface :global(.milo-bookmark-copy) { justify-self: start; color: var(--foreground); padding: var(--milo-space-1) var(--milo-space-2); border: 1px solid var(--border); border-radius: var(--radius); }
    .attachment-layout { display: flex; flex-wrap: wrap; align-items: end; gap: var(--milo-space-2); padding: var(--milo-space-2); }
    .attachment-layout label { display: grid; gap: var(--milo-space-1); min-width: 0; }
    .attachment-align { display: flex; gap: var(--milo-space-1); }
    .editor-surface :global(.milo-attachment-caption) { color: var(--muted-foreground); overflow-wrap: anywhere; white-space: pre-wrap; font-size: .875em; }
    .block-drop-line { position: absolute; inset-inline: 3.25rem .75rem; border-block-start: 2px solid var(--ring); pointer-events: none; z-index: 1; }
    .editor-surface[data-placeholder]::after { content: attr(data-placeholder); position: absolute; inset-block-start: 1.1rem; inset-inline-start: 3.25rem; color: var(--muted-foreground); pointer-events: none; }
    .editor-surface { padding: .75rem; overflow: auto; }
    .editor-surface :global(.milo-rich-content) { min-height: 8rem; outline: none; overflow-wrap: anywhere; }
    .editor-surface :global(.milo-rich-content:focus-visible) { outline: 1px solid var(--ring); outline-offset: 3px; }
    .editor-surface :global(p) { margin: .35rem 0; }
    .editor-surface :global(h1) { font-size: 1.6em; font-weight: 650; }
    .editor-surface :global(h2) { font-size: 1.35em; font-weight: 650; }
    .editor-surface :global(h3) { font-size: 1.15em; font-weight: 600; }
    .editor-surface :global(ul) { list-style: disc; padding-inline-start: 1.5rem; }
    .editor-surface :global(ul[data-type="taskList"]) { list-style: none; padding-inline-start: var(--milo-space-3); }
    .editor-surface :global(li[data-type="taskItem"]) { display: flex; gap: var(--milo-space-2); align-items: baseline; }
    .editor-surface :global(li[data-type="taskItem"] > label input) { accent-color: var(--primary); }
    .editor-surface :global(li[data-type="taskItem"][data-checked="true"] > div > p:first-child) { text-decoration: line-through; color: var(--muted-foreground); }
    .editor-surface :global(ol) { list-style: decimal; padding-inline-start: 1.5rem; }
    .editor-surface :global(blockquote) { border-inline-start: 3px solid var(--border); padding-inline-start: .75rem; }
    .editor-surface :global(details[data-type="details"]) { margin-block: .35rem; }
    .editor-surface :global(details[data-type="details"] > summary) { cursor: pointer; }
    .editor-surface :global(details[data-type="details"] > [data-type="detailsContent"]) { padding-inline-start: var(--milo-space-4); }
    .editor-surface :global([data-milo-columns]) { display: grid; grid-auto-flow: column; grid-auto-columns: minmax(0, 1fr); gap: var(--milo-space-3); margin-block: .5rem; }
    .editor-surface :global([data-milo-column]) { min-width: 0; }
    .editor-surface :global([contenteditable="true"] [data-milo-column]) { border-inline-start: 1px solid var(--border); padding-inline-start: var(--milo-space-2); }
    @media (max-width: 36rem) { .editor-surface :global([data-milo-columns]) { grid-auto-flow: row; } }
    .editor-surface :global([data-milo-callout]) { margin-block: .5rem; border-inline-start: 3px solid var(--status-info); border-radius: var(--radius); background: var(--muted); padding: .5rem .75rem; }
    .editor-surface :global(hr) { border: 0; border-top: 1px solid var(--border); margin-block: 1rem; }
    .editor-surface :global(hr.ProseMirror-selectednode) { border-color: var(--ring); }
    .editor-surface :global(pre) { background: var(--muted); padding: .75rem; white-space: pre-wrap; }
    .editor-surface :global(.tableWrapper) { overflow-x: auto; }
    .editor-surface :global(.milo-rich-content[contenteditable="true"].resize-cursor) { cursor: col-resize; }
    .editor-surface :global(.milo-rich-content[contenteditable="true"] .column-resize-handle) { position: absolute; inset-block: 0; right: -2px; width: 4px; background: var(--ring); pointer-events: none; z-index: 1; }
    .editor-surface :global(table) { border-collapse: collapse; table-layout: fixed; width: 100%; }
    .editor-surface :global(td), .editor-surface :global(th) { border: 1px solid var(--border); min-width: 4rem; padding: .35rem; position: relative; }
    .editor-surface :global(th) { background: var(--muted); font-weight: 600; }
    .editor-surface :global(.selectedCell::after) { content: ""; position: absolute; inset: 0; background: var(--accent); opacity: .35; pointer-events: none; }
    .formatting-menu, .slash-menu { position: absolute; z-index: 3; color: var(--popover-foreground); background: var(--popover); border: 1px solid var(--border); border-radius: var(--radius); box-shadow: var(--shadow-md); }
    .formatting-menu { left: clamp(5rem, var(--format-x), calc(100% - 5rem)); transform: translate(-50%, calc(-100% - .25rem)); }
    .slash-menu { left: clamp(.75rem, var(--slash-x), calc(100% - var(--slash-width) - .75rem)); margin-block-start: 1.65rem; --slash-width: min(17rem, calc(100% - 1.5rem)); width: var(--slash-width); display: grid; gap: var(--milo-space-1); max-height: 16rem; overflow: auto; padding: var(--milo-space-2); }
    .palette-swatch[data-milo-color="blue"], .editor-surface :global([data-milo-color="blue"]) { --milo-editor-color: var(--status-info); }
    .palette-swatch[data-milo-color="green"], .editor-surface :global([data-milo-color="green"]) { --milo-editor-color: var(--status-success); }
    .palette-swatch[data-milo-color="amber"], .editor-surface :global([data-milo-color="amber"]) { --milo-editor-color: var(--status-warning); }
    .palette-swatch[data-milo-color="red"], .editor-surface :global([data-milo-color="red"]) { --milo-editor-color: var(--status-error); }
    .palette-swatch { display: inline-block; width: .75rem; height: .75rem; border-radius: 50%; background: var(--milo-editor-color); }
    .editor-surface :global([data-text-color]) { color: var(--milo-editor-color); }
    .editor-surface :global([data-highlight]), .editor-surface :global([data-block-background]) {
        color: inherit; background: color-mix(in srgb, var(--milo-editor-color) 20%, var(--background));
    }
    .slash-heading { padding-inline: var(--milo-space-2); color: var(--muted-foreground); font-size: .85em; }
    .slash-menu :global([data-slot="button"]) { justify-content: flex-start; }
    .document-surface .slash-menu { --slash-width: min(20rem, calc(100% - 1.5rem)); max-height: min(21rem, 55vh); gap: 0; }
    .document-surface .slash-menu :global(.slash-command) { height: auto; min-height: var(--milo-control); padding: var(--milo-space-1) var(--milo-space-2); gap: var(--milo-space-2); text-align: start; }
    .slash-command-icon { display: grid; place-items: center; flex: none; width: 2rem; height: 2rem; border: 1px solid var(--border); border-radius: var(--radius); }
    .slash-command-copy { display: grid; min-width: 0; gap: 2px; }
    .slash-command-title, .slash-command-hint { overflow: hidden; text-overflow: ellipsis; white-space: nowrap; }
    .slash-command-hint { font-size: .75rem; font-weight: 400; color: var(--muted-foreground); }
    .sr-only { position: absolute; width: 1px; height: 1px; padding: 0; margin: -1px; overflow: hidden; clip: rect(0,0,0,0); white-space: nowrap; border: 0; }
    .reference-fields { display: grid; gap: var(--milo-space-2); padding: var(--milo-space-2); border-top: 1px solid var(--border); }
    .reference-fields label { display: grid; gap: var(--milo-space-1); }
    .editor-surface :global(.milo-resource-reference) { background: var(--muted); color: var(--foreground); border: 1px solid var(--border); border-radius: var(--radius); padding-inline: .25em; }
    .editor-surface :global([data-milo-attachment]) { margin-block: .5rem; border: 1px solid var(--border); border-radius: var(--radius); padding: var(--milo-space-3); background: var(--muted); min-width: 0; }
    .editor-surface :global([data-milo-attachment].ProseMirror-selectednode) { outline: 2px solid var(--ring); outline-offset: 2px; }
    .editor-surface :global(.milo-collection-node) { margin-block: .5rem; min-width: 0; max-width: 100%; }
    .editor-surface :global(.milo-collection-node.ProseMirror-selectednode) { outline: 2px solid var(--ring); outline-offset: 2px; }
    .error { color: var(--destructive); padding: .5rem; }
</style>
