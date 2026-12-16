import { Extension, getSchema } from "@tiptap/core";
import StarterKit from "@tiptap/starter-kit";
import { TaskItem, TaskList } from "@tiptap/extension-list";
import { Table, TableRow, TableHeader, TableCell } from "@tiptap/extension-table";
import { Node as PMNode, type Schema } from "@tiptap/pm/model";
import { Plugin } from "@tiptap/pm/state";
import { columnResizing } from "@tiptap/pm/tables";
import { blockIDs } from "@milo-platform/editor/blocks";
import { MathInline, MathBlock, validMathLatex } from "./math.ts";
import { BlockIdentity, ResourceReference, ResourceAttachment, Bookmark, TableOfContents, CollectionEmbed, Callout, Column, ColumnLayout, Details, DetailsContent, DetailsSummary, TextColor, Highlight, BlockBackground, validEditorColor, validReference, validCollectionEmbed, validAttachmentLayout, validBookmark } from "./extensions.ts";
import { parseDocument, serializeDocument, type Node, type RichDocument, type Attributes } from "@milo-platform/editor/document";

const cellMinWidth = 64;
const ResizableTable = Table.extend({
    addProseMirrorPlugins() {
        // The same plugin handles editable-state changes after the editor mounts.
        // ProseMirror checks view.editable before showing or moving a handle.
        return [columnResizing({ cellMinWidth, defaultCellMinWidth: cellMinWidth, View: null }), ...(this.parent?.() ?? [])];
    },
}).configure({ cellMinWidth, resizable: false });

export function editorKit(collectionEmbed = CollectionEmbed, resourceReference = ResourceReference, ui?: { taskLabel: () => string; toggleLabel: () => string }, resourceAttachment = ResourceAttachment, bookmark = Bookmark, tableOfContents = TableOfContents, mathInline = MathInline, mathBlock = MathBlock) {
    return [
        StarterKit.configure({
            heading: { levels: [1, 2, 3] },
            link: false,
            underline: false,
            trailingNode: false,
            listKeymap: false,
        }),
        ResizableTable, TaskList,
        TaskItem.configure({
            nested: true,
            HTMLAttributes: { "data-type": "taskItem" },
            a11y: { checkboxLabel: node => node.firstChild?.textContent.trim() || ui?.taskLabel() || "Task" },
        }),
        Details, DetailsSummary.configure({ label: ui?.toggleLabel }), DetailsContent,
        TableRow, TableHeader, TableCell, BlockIdentity, Callout, ColumnLayout, Column, BlockBackground, TextColor, Highlight, resourceReference, resourceAttachment, bookmark, tableOfContents, mathInline, mathBlock, collectionEmbed,
    ];
}

function invalid(): never { throw new Error("Unsupported editor content"); }

function attrsAllowed(attrs: Attributes | undefined, allowed: Record<string, unknown> | undefined) {
    for (const key of Object.keys(attrs ?? {})) {
        if (!allowed || !Object.hasOwn(allowed, key)) invalid();
    }
}

function inspect(node: Node, schema: Schema) {
    const type = schema.nodes[node.type];
    if (!type) invalid();
    attrsAllowed(node.attrs, type.spec.attrs);
    const attrs = node.attrs ?? {};
    if (attrs.background != null && !validEditorColor(attrs.background)) invalid();
    if (node.type === "resourceReference" && !validReference(attrs.uri, attrs.label)) invalid();
    if (["callout", "horizontalRule", "columnLayout", "column", "details", "detailsSummary", "detailsContent", "resourceAttachment"].includes(node.type) && node.marks !== undefined) invalid();
    if (node.type === "resourceAttachment" &&
        (!validAttachmentLayout(attrs) || node.content?.length !== 1 || node.content[0].type !== "resourceReference" ||
            node.content[0].marks !== undefined)) invalid();
    if (node.type === "bookmark" && (!validBookmark(attrs) || node.content !== undefined || node.marks !== undefined)) invalid();
    if (node.type === "tableOfContents" && (node.content !== undefined || node.marks !== undefined)) invalid();
    if ((node.type === "inlineMath" || node.type === "blockMath") &&
        (!validMathLatex(attrs.latex) || node.content !== undefined || node.marks !== undefined)) invalid();
    if (node.type === "horizontalRule" && node.content !== undefined) invalid();
    if (node.type === "collectionEmbed" &&
        (!validCollectionEmbed(attrs.collectionId, attrs.viewId) || node.content !== undefined || node.marks !== undefined)) invalid();
    // Prevent arbitrary CSS/DOM values in table widths and numeric attributes.
    if (node.type === "taskItem" && attrs.checked !== undefined && typeof attrs.checked !== "boolean") invalid();
    if ((node.type === "taskItem" || node.type === "taskList") && node.marks !== undefined) invalid();
    if (node.type === "heading" && attrs.level !== undefined && ![1, 2, 3].includes(attrs.level as number)) invalid();
    if (node.type === "orderedList") {
        if (attrs.start !== undefined && (typeof attrs.start !== "number" || !Number.isSafeInteger(attrs.start) ||
            attrs.start < 1 || attrs.start > 1000000)) invalid();
        if (attrs.type != null && !["1", "a", "A", "i", "I"].includes(attrs.type as string)) invalid();
    }
    if (node.type === "tableCell" || node.type === "tableHeader") {
        if (attrs.align != null && !["left", "center", "right"].includes(attrs.align as string)) invalid();
        for (const key of ["colspan", "rowspan"]) {
            const value = attrs[key];
            if (value !== undefined && (typeof value !== "number" || !Number.isInteger(value) || value < 1 || value > 64)) invalid();
        }
        const widths = attrs.colwidth;
        if (widths !== undefined && widths !== null &&
            (!Array.isArray(widths) || widths.length > 64 || widths.some(w => typeof w !== "number" || !Number.isInteger(w) || w < 0 || w > 10000))) invalid();
    }
    if (node.type === "codeBlock" && attrs.language !== undefined && attrs.language !== null &&
        (typeof attrs.language !== "string" || !/^[a-zA-Z0-9_+-]{1,32}$/.test(attrs.language))) invalid();
    for (const mark of node.marks ?? []) {
        const type = schema.marks[mark.type];
        if (!type) invalid();
        attrsAllowed(mark.attrs, type.spec.attrs);
        if ((mark.type === "textColor" || mark.type === "highlight") && !validEditorColor(mark.attrs?.color)) invalid();
    }
    for (const child of node.content ?? []) inspect(child, schema);
}

let contentSchema: Schema | undefined;

export function checkedContent(document: RichDocument, schema = (contentSchema ??= getSchema(editorKit()))) {
    const normalized = parseDocument(serializeDocument(document));
    blockIDs(normalized);
    inspect(normalized.content, schema);
    const node = PMNode.fromJSON(schema, normalized.content);
    node.check();
    return node.toJSON();
}

export function boundedTransactions(onError: () => void) {
    return Extension.create({
        name: "miloDocumentBounds",
        addProseMirrorPlugins() {
            return [new Plugin({
                filterTransaction(transaction) {
                    if (!transaction.docChanged) return true;
                    try {
                        checkedContent({ version: 1, content: transaction.doc.toJSON() }, transaction.doc.type.schema);
                        return true;
                    } catch {
                        onError();
                        return false;
                    }
                },
            })];
        },
    });
}
