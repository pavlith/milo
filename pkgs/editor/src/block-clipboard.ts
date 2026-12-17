import { Extension } from "@tiptap/core";
import { Fragment, Node, type Schema } from "@tiptap/pm/model";
import { AllSelection, NodeSelection, Plugin, Selection, type EditorState } from "@tiptap/pm/state";
import { closeHistory } from "@tiptap/pm/history";
import type { EditorView } from "@tiptap/pm/view";
import { blockAction, draftCopy, selectedBlocks } from "./block-actions.ts";
import { parseDocument, serializeDocument } from "./document.ts";
import { checkedContent } from "./schema.ts";

const blockFormat = "application/x-milo-editor-blocks+json";

function wholeBlocks(state: EditorState) {
    const { selection } = state;
    return selection instanceof AllSelection || selection instanceof NodeSelection && state.schema.nodes.doc.validContent(Fragment.from(selection.node));
}

export function serializeBlocks(state: EditorState): string | undefined {
    if (!wholeBlocks(state)) return;
    const { from, to } = selectedBlocks(state);
    const doc = state.schema.nodes.doc.create(null, state.doc.slice(from, to).content);
    return serializeDocument({ version: 1, content: draftCopy(doc).toJSON() });
}

export function deserializeBlocks(source: string, schema: Schema): Fragment {
    const doc = Node.fromJSON(schema, checkedContent(parseDocument(source), schema));
    return draftCopy(doc).content;
}

export function pasteBlocks(state: EditorState, blocks: Fragment) {
    const { from, to, first, last, parent } = selectedBlocks(state);
    const replace = wholeBlocks(state) || state.selection.empty && first.node.type.name === "paragraph" &&
        first.node.content.size === 0 && first.node.attrs.blockId == null;
    const start = replace ? from : to;
    if (!parent.canReplace(replace ? first.index : last.index + 1, last.index + 1, blocks)) return;
    const tr = closeHistory(state.tr).replaceWith(start, to, blocks);
    tr.setSelection(Selection.near(tr.doc.resolve(start + blocks.size), -1));
    return tr.scrollIntoView();
}

function copyBlocks(view: EditorView, event: ClipboardEvent, cut: boolean) {
    if (!event.clipboardData || cut && !view.editable) return false;
    const source = serializeBlocks(view.state);
    if (!source) return false;
    const { dom, text } = view.serializeForClipboard(view.state.selection.content());
    event.clipboardData.setData("text/plain", text);
    event.clipboardData.setData("text/html", dom.innerHTML);
    event.clipboardData.setData(blockFormat, source);
    event.preventDefault();
    if (cut) {
        const tr = blockAction(view.state, "deleteBlock");
        if (tr) view.dispatch(tr);
    }
    return true;
}

export const BlockClipboard = Extension.create({
    name: "miloBlockClipboard",
    addProseMirrorPlugins() {
        return [new Plugin({ props: {
            handleDOMEvents: {
                copy: (view, event) => copyBlocks(view, event, false),
                cut: (view, event) => copyBlocks(view, event, true),
                paste(view, event) {
                    const source = event.clipboardData?.getData(blockFormat);
                    if (!view.editable || !source) return false;
                    let blocks: Fragment;
                    try { blocks = deserializeBlocks(source, view.state.schema); }
                    catch { return false; }
                    const tr = pasteBlocks(view.state, blocks);
                    if (tr) view.dispatch(tr);
                    event.preventDefault();
                    return true;
                },
            },
        } })];
    },
});
