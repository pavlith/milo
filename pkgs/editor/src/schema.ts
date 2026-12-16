import { Extension, getSchema } from "@tiptap/core";
import StarterKit from "@tiptap/starter-kit";
import { Table, TableRow, TableHeader, TableCell } from "@tiptap/extension-table";
import { OrderedList } from "@tiptap/extension-list";
import { Node as PMNode, type Schema } from "@tiptap/pm/model";
import { Plugin } from "@tiptap/pm/state";
import { blockIDs } from "@milo-platform/editor/blocks";
import { BlockIdentity, ResourceReference, CollectionEmbed, validReference, validCollectionEmbed } from "./extensions.ts";
import { parseDocument, serializeDocument, type Node, type RichDocument, type Attributes } from "@milo-platform/editor/document";

// The v3 ordered-list extension adds a list-style attribute. Keep the v1
// persisted document schema compatible with the original v2 editor.
const CompatibleOrderedList = OrderedList.extend({
    addAttributes() {
        const attributes = { ...this.parent?.() };
        delete attributes.type;
        return attributes;
    },
});

// Tiptap 3 also adds an alignment attribute to table cells. Keep the
// existing schema closed until alignment receives explicit validation.
const CompatibleTableCell = TableCell.extend({
    addAttributes() {
        const attributes = { ...this.parent?.() };
        delete attributes.align;
        return attributes;
    },
});
const CompatibleTableHeader = TableHeader.extend({
    addAttributes() {
        const attributes = { ...this.parent?.() };
        delete attributes.align;
        return attributes;
    },
});

export function editorKit(collectionEmbed = CollectionEmbed, resourceReference = ResourceReference) {
    return [
        StarterKit.configure({
            heading: { levels: [1, 2, 3] },
            orderedList: false,
            link: false,
            underline: false,
            trailingNode: false,
            listKeymap: false,
        }),
        CompatibleOrderedList,
        Table.configure({ resizable: false }),
        TableRow, CompatibleTableHeader, CompatibleTableCell, BlockIdentity, resourceReference, collectionEmbed,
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
    if (node.type === "resourceReference" && !validReference(attrs.uri, attrs.label)) invalid();
    if (node.type === "collectionEmbed" &&
        (!validCollectionEmbed(attrs.collectionId, attrs.viewId) || node.content !== undefined || node.marks !== undefined)) invalid();
    // Prevent arbitrary CSS/DOM values in table widths and numeric attributes.
    if (node.type === "heading" && attrs.level !== undefined && ![1, 2, 3].includes(attrs.level as number)) invalid();
    if (node.type === "orderedList" && attrs.start !== undefined &&
        (typeof attrs.start !== "number" || !Number.isSafeInteger(attrs.start) || attrs.start < 1 || attrs.start > 1000000)) invalid();
    if (node.type === "tableCell" || node.type === "tableHeader") {
        for (const key of ["colspan", "rowspan"]) {
            const value = attrs[key];
            if (value !== undefined && (typeof value !== "number" || !Number.isInteger(value) || value < 1 || value > 64)) invalid();
        }
        const widths = attrs.colwidth;
        if (widths !== undefined && widths !== null &&
            (!Array.isArray(widths) || widths.length > 64 || widths.some(w => typeof w !== "number" || !Number.isInteger(w) || w < 1 || w > 10000))) invalid();
    }
    if (node.type === "codeBlock" && attrs.language !== undefined && attrs.language !== null &&
        (typeof attrs.language !== "string" || !/^[a-zA-Z0-9_+-]{1,32}$/.test(attrs.language))) invalid();
    for (const mark of node.marks ?? []) {
        const type = schema.marks[mark.type];
        if (!type) invalid();
        attrsAllowed(mark.attrs, type.spec.attrs);
    }
    for (const child of node.content ?? []) inspect(child, schema);
}

export function checkedContent(document: RichDocument, schema = getSchema(editorKit())) {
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
