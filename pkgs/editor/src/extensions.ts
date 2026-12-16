import { Extension, Node } from "@tiptap/core";
import { addressableBlockTypes, validBlockID } from "@milo-platform/editor/blocks";
import { parseResourceRef } from "@milo-platform/plugin-ui/resource";

// IDs are a JSON/storage contract, not HTML identity. Pasted HTML must
// never import an ID belonging to the source document.
export const BlockIdentity = Extension.create({
    name: "miloBlockIdentity",
    addGlobalAttributes() {
        return [{
            types: [...addressableBlockTypes],
            attributes: {
                blockId: {
                    default: null,
                    rendered: false,
                    keepOnSplit: false,
                    parseHTML: () => null,
                },
            },
        }];
    },
});

export function validReference(uri: unknown, label: unknown): boolean {
    return typeof uri === "string" && !!parseResourceRef(uri) &&
        typeof label === "string" && label.length > 0 && label.length <= 256 &&
        label.trim() === label && !/[\u0000-\u001f\u007f-\u009f]/.test(label);
}

// Reference atoms carry an address and a display label. The label is text,
// never HTML. No href, DOM URL, network request, or host action is emitted.
// HTML clipboard import deliberately treats copied labels as plain text.
export const ResourceReference = Node.create({
    name: "resourceReference",
    group: "inline",
    inline: true,
    atom: true,
    selectable: true,
    addAttributes() {
        return {
            uri: { default: null, rendered: false },
            label: { default: null, rendered: false },
        };
    },
    parseHTML() { return []; },
    renderHTML({ node }) {
        return ["span", { class: "milo-resource-reference" }, node.attrs.label as string];
    },
    renderText({ node }) {
        return node.attrs.label as string;
    },
});

// Embedded collections reference the domain store; they never contain records
// or view configuration. The host resolves these IDs, not the editor.
export function validCollectionEmbed(collectionId: unknown, viewId: unknown): boolean {
    return validBlockID(collectionId) && (viewId === undefined || viewId === null || validBlockID(viewId));
}

export const CollectionEmbed = Node.create({
    name: "collectionEmbed",
    group: "block",
    atom: true,
    selectable: true,
    marks: "",
    addAttributes() {
        return {
            collectionId: { default: null, rendered: false },
            viewId: { default: null, rendered: false },
        };
    },
    // Like resource references, HTML is not a trusted identity transport.
    parseHTML() { return []; },
    renderHTML() {
        return ["div", { class: "milo-collection-embed", contenteditable: "false" }, "[Collection]"];
    },
    renderText() { return "[Collection]"; },
});
