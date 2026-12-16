import { backgroundBlockTypes, attachmentLayout, validAttachmentLayout, validBookmark, type BookmarkData, type AttachmentLayout, type EditorColor } from "./extensions.ts";
import { Fragment, type Node } from "@tiptap/pm/model";
import { blockIDs, isAddressableBlock, validBlockID } from "./blocks.ts";
import type { RichDocument } from "./document.ts";
import { closeHistory } from "@tiptap/pm/history";
import { NodeSelection, Selection, TextSelection, type EditorState, type Transaction } from "@tiptap/pm/state";

interface BlockBoundary {
    index: number;
    start: number;
    node: Node;
}

export function blockAt(doc: Node, pos: number, bias: -1 | 1 = 1): BlockBoundary {
    const $pos = doc.resolve(pos);
    let index = $pos.index(0);
    if (!$pos.depth && (bias < 0 && index > 0 || index === doc.childCount)) index--;
    return { index, start: $pos.posAtIndex(index, 0), node: doc.child(index) };
}

export function selectedBlocks(state: EditorState) {
    const { doc, selection } = state;
    const first = blockAt(doc, selection.from, 1);
    const last = selection.empty ? first : blockAt(doc, selection.to, -1);
    return { first, last, from: first.start, to: last.start + last.node.nodeSize };
}

export function draftCopy(node: Node): Node {
    if (node.isText) return node;
    const attrs = Object.hasOwn(node.attrs, "blockId") ? { ...node.attrs, blockId: null } : node.attrs;
    const children: Node[] = [];
    node.forEach(child => children.push(draftCopy(child)));
    return node.type.create(attrs, children, node.marks);
}

export type BlockAction = "addBlock" | "duplicateBlock" | "deleteBlock" | "moveBlockUp" | "moveBlockDown";

export function blockAction(state: EditorState, action: BlockAction): Transaction | undefined {
    const { doc, schema, selection } = state;
    const { first, last, from, to } = selectedBlocks(state);
    const tr = closeHistory(state.tr);
    if (action === "addBlock") {
        tr.insert(to, schema.nodes.paragraph.create(null, schema.text("/")));
        tr.setSelection(TextSelection.create(tr.doc, to + 2));
    } else if (action === "duplicateBlock") {
        const copies: Node[] = [];
        for (let i = first.index; i <= last.index; i++) copies.push(draftCopy(doc.child(i)));
        tr.insert(to, Fragment.fromArray(copies));
        selectMovedBlocks(tr, selection, to - from);
    } else if (action === "deleteBlock") {
        const replacement = from === 0 && to === doc.content.size ? schema.nodes.paragraph.create() : Fragment.empty;
        tr.replaceWith(from, to, replacement);
        tr.setSelection(Selection.near(tr.doc.resolve(from)));
    } else {
        const up = action === "moveBlockUp";
        const adjacent = doc.maybeChild(up ? first.index - 1 : last.index + 1);
        if (!adjacent) return;
        return moveBlocks(state, up ? from - adjacent.nodeSize : to + adjacent.nodeSize);
    }
    return tr.scrollIntoView();
}

export function moveBlocks(state: EditorState, target: number): Transaction | undefined {
    const { doc, selection } = state;
    const { from, to } = selectedBlocks(state);
    if (target < 0 || target > doc.content.size || target >= from && target <= to || doc.resolve(target).depth !== 0) return;
    const tr = closeHistory(state.tr).delete(from, to);
    const destination = tr.mapping.map(target);
    tr.insert(destination, doc.slice(from, to).content);
    selectMovedBlocks(tr, selection, destination - from);
    return tr.scrollIntoView();
}

function selectMovedBlocks(tr: Transaction, selection: Selection, offset: number) {
    if (selection instanceof TextSelection) {
        tr.setSelection(TextSelection.create(tr.doc, selection.anchor + offset, selection.head + offset));
    } else if (selection instanceof NodeSelection) {
        tr.setSelection(NodeSelection.create(tr.doc, selection.from + offset));
    } else {
        tr.setSelection(Selection.near(tr.doc.resolve(selection.from + offset)));
    }
}

export type BlockType = "paragraph" | "heading";

export function turnBlocksInto(state: EditorState, type: BlockType): Transaction | undefined {
    const { doc, schema } = state;
    const { first, last } = selectedBlocks(state);
    for (let index = first.index; index <= last.index; index++) {
        const name = doc.child(index).type.name;
        if (name !== "paragraph" && name !== "heading") return;
    }
    const tr = closeHistory(state.tr);
    let position = first.start;
    for (let index = first.index; index <= last.index; index++) {
        const node = doc.child(index);
        if (node.type.name !== type) {
            tr.setNodeMarkup(position, schema.nodes[type], { blockId: node.attrs.blockId, background: node.attrs.background });
        }
        position += node.nodeSize;
    }
    if (tr.docChanged) return tr.scrollIntoView();
}

export function setBlockBackground(state: EditorState, background: EditorColor | null): Transaction | undefined {
    const { first, last } = selectedBlocks(state);
    const tr = closeHistory(state.tr);
    let position = first.start;
    for (let index = first.index; index <= last.index; index++) {
        const node = state.doc.child(index);
        if (backgroundBlockTypes.includes(node.type.name) && node.attrs.background !== background) {
            tr.setNodeMarkup(position, undefined, { ...node.attrs, background });
        }
        position += node.nodeSize;
    }
    if (tr.docChanged) return tr;
}

/** Change only presentation attributes on a selected attachment. */
export function setAttachmentLayout(state: EditorState, changes: Partial<AttachmentLayout>): Transaction | undefined {
    const { selection } = state;
    if (!(selection instanceof NodeSelection) || selection.node.type.name !== "resourceAttachment" ||
        Object.keys(changes).some(key => !["width", "align", "caption"].includes(key))) return;
    const attrs = { ...attachmentLayout(selection.node.attrs), ...changes };
    if (!validAttachmentLayout(attrs)) return;
    const previous = attachmentLayout(selection.node.attrs);
    if (previous.width === attrs.width && previous.align === attrs.align && previous.caption === attrs.caption) return;
    const tr = closeHistory(state.tr).setNodeMarkup(selection.from, undefined, { ...selection.node.attrs, ...attrs });
    tr.setSelection(NodeSelection.create(tr.doc, selection.from));
    return tr;
}

export function updateBookmark(state: EditorState, data: BookmarkData): Transaction | undefined {
    const { selection } = state;
    if (!(selection instanceof NodeSelection) || selection.node.type.name !== "bookmark" || !validBookmark(data)) return;
    const next = { url: data.url, title: data.title, description: data.description, siteName: data.siteName ?? "" };
    if (Object.entries(next).every(([key, value]) => selection.node.attrs[key] === value)) return;
    const tr = closeHistory(state.tr).setNodeMarkup(selection.from, undefined, {
        ...selection.node.attrs, ...next,
    });
    tr.setSelection(NodeSelection.create(tr.doc, selection.from));
    return tr;
}

// Assign identities at the save boundary without replacing the editor or
// adding an undo event. Attribute steps preserve positions and selection.
export function identifyBlocks(state: EditorState, allocate: () => string): Transaction | undefined {
    const reserved = blockIDs({ version: 1, content: state.doc.toJSON() as RichDocument["content"] });
    const tr = state.tr.setMeta("addToHistory", false);
    state.doc.descendants((node, pos) => {
        if (!isAddressableBlock(node.type.name) || node.attrs.blockId != null) return;
        const id = allocate();
        if (!validBlockID(id) || reserved.has(id)) throw Error("Invalid or duplicate allocated block ID");
        reserved.add(id);
        tr.setNodeAttribute(pos, "blockId", id);
    });
    return tr.docChanged ? tr : undefined;
}
