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

export function blockAt(doc: Node, pos: number, bias: -1 | 1 = 1, depth = 0): BlockBoundary {
    const $pos = doc.resolve(pos);
    let index = $pos.index(depth);
    if ($pos.depth === depth && (bias < 0 && index > 0 || index === $pos.node(depth).childCount)) index--;
    return { index, start: $pos.posAtIndex(index, depth), node: $pos.node(depth).child(index) };
}

/** Resolve the hovered block, including atoms at nested child boundaries. */
export function blockAtPointer(doc: Node, pos: number): BlockBoundary {
    const $pos = doc.resolve(pos);
    const depth = $pos.parent.inlineContent ? Math.max(0, $pos.depth - 1) : $pos.depth;
    return blockAt(doc, pos, 1, depth);
}

export function selectedBlocks(state: EditorState) {
    const { doc, selection } = state;
    const range = selection.$from.blockRange(selection.$to);
    const depth = range?.depth ?? 0;
    const parent = doc.resolve(selection.from).node(depth);
    const parentStart = selection.$from.start(depth);
    const first = blockAt(doc, selection.from, 1, depth);
    const last = selection.empty ? first : blockAt(doc, selection.to, -1, depth);
    return { first, last, parent, depth, parentStart, parentEnd: parentStart + parent.content.size,
        from: first.start, to: last.start + last.node.nodeSize };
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
    const { schema, selection } = state;
    const { first, last, from, to, parent, parentStart, parentEnd } = selectedBlocks(state);
    if (["table", "tableRow"].includes(parent.type.name)) return;
    const tr = closeHistory(state.tr);
    if (action === "addBlock") {
        const paragraph = schema.nodes.paragraph.create(null, schema.text("/"));
        if (!parent.canReplace(last.index + 1, last.index + 1, Fragment.from(paragraph))) return;
        tr.insert(to, paragraph);
        tr.setSelection(TextSelection.create(tr.doc, to + 2));
    } else if (action === "duplicateBlock") {
        const copies: Node[] = [];
        for (let i = first.index; i <= last.index; i++) copies.push(draftCopy(parent.child(i)));
        const content = Fragment.fromArray(copies);
        if (!parent.canReplace(last.index + 1, last.index + 1, content)) return;
        tr.insert(to, content);
        selectMovedBlocks(tr, selection, to - from);
    } else if (action === "deleteBlock") {
        const replacement = from === parentStart && to === parentEnd ? schema.nodes.paragraph.create() : Fragment.empty;
        if (!parent.canReplace(first.index, last.index + 1, Fragment.from(replacement))) return;
        tr.replaceWith(from, to, replacement);
        tr.setSelection(Selection.near(tr.doc.resolve(from)));
    } else {
        const up = action === "moveBlockUp";
        const adjacent = parent.maybeChild(up ? first.index - 1 : last.index + 1);
        if (!adjacent) return;
        return moveBlocks(state, up ? from - adjacent.nodeSize : to + adjacent.nodeSize);
    }
    return tr.scrollIntoView();
}

export function moveBlocks(state: EditorState, target: number): Transaction | undefined {
    const { doc, selection } = state;
    const { first, last, from, to, parent, parentStart, depth } = selectedBlocks(state);
    if (!Number.isInteger(target) || target < 0 || target > doc.content.size || target >= from && target <= to ||
        ["table", "tableRow"].includes(parent.type.name)) return;
    const $target = doc.resolve(target);
    if (["table", "tableRow"].includes($target.parent.type.name) || $target.textOffset) return;
    if ($target.depth !== depth || $target.start() !== parentStart) {
        const moved = doc.slice(from, to).content;
        const index = $target.index();
        if (!$target.parent.canReplace(index, index, moved)) return;
        let replacement = Fragment.empty;
        if (!parent.canReplace(first.index, last.index + 1, replacement)) {
            replacement = Fragment.from(state.schema.nodes.paragraph.create());
            if (!parent.canReplace(first.index, last.index + 1, replacement)) return;
        }
        const tr = closeHistory(state.tr).replaceWith(from, to, replacement);
        const destination = tr.mapping.map(target);
        tr.insert(destination, moved);
        selectMovedBlocks(tr, selection, destination - from);
        return tr.scrollIntoView();
    }
    const localFrom = from - parentStart, localTo = to - parentStart;
    const destination = target > to ? target - (to - from) : target;
    const remaining = parent.content.cut(0, localFrom).append(parent.content.cut(localTo));
    const at = destination - parentStart;
    const content = remaining.cut(0, at).append(parent.content.cut(localFrom, localTo)).append(remaining.cut(at));
    if (!parent.type.validContent(content)) return;
    const start = Math.min(from, target), end = Math.max(to, target);
    const tr = closeHistory(state.tr).replaceWith(start, end, content.cut(start - parentStart, end - parentStart));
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
    const { schema } = state;
    const { first, last, parent } = selectedBlocks(state);
    for (let index = first.index; index <= last.index; index++) {
        const name = parent.child(index).type.name;
        if (name !== "paragraph" && name !== "heading" ||
            !parent.canReplaceWith(index, index + 1, schema.nodes[type])) return;
    }
    const tr = closeHistory(state.tr);
    let position = first.start;
    for (let index = first.index; index <= last.index; index++) {
        const node = parent.child(index);
        if (node.type.name !== type) {
            tr.setNodeMarkup(position, schema.nodes[type], { blockId: node.attrs.blockId, background: node.attrs.background });
        }
        position += node.nodeSize;
    }
    if (tr.docChanged) return tr.scrollIntoView();
}

export function setBlockBackground(state: EditorState, background: EditorColor | null): Transaction | undefined {
    const { first, last, parent } = selectedBlocks(state);
    const tr = closeHistory(state.tr);
    let position = first.start;
    for (let index = first.index; index <= last.index; index++) {
        const node = parent.child(index);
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
