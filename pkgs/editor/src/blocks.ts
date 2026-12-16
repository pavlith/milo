import { parseDocument, serializeDocument, type Node, type RichDocument } from "./document.ts";

// Structural list/table containers remain unaddressed. Collection embeds
// share the persistent identity namespace of text blocks.
export const addressableBlockTypes = ["paragraph", "heading", "codeBlock", "collectionEmbed", "horizontalRule", "callout", "taskList", "taskItem", "columnLayout", "column", "details", "resourceAttachment", "bookmark", "tableOfContents", "blockMath"] as const;

export function isAddressableBlock(type: string): boolean {
    return addressableBlockTypes.some(name => name === type);
}

export function validBlockID(value: unknown): value is string {
    return typeof value === "string" && value.length === 32 && /^[0-9a-f]{32}$/.test(value);
}

function visit(node: Node, fn: (node: Node) => void) {
    fn(node);
    for (const child of node.content ?? []) visit(child, fn);
}

// Missing/null IDs are allowed in drafts. Existing IDs must be unique
// within the document, and must occur only on addressable blocks.
export function blockIDs(document: RichDocument): Set<string> {
    const ids = new Set<string>();
    visit(document.content, node => {
        const id = node.attrs?.blockId;
        if (id === undefined || id === null) return;
        if (!isAddressableBlock(node.type) || !validBlockID(id) || ids.has(id)) {
            throw new Error("Invalid or duplicate block ID");
        }
        ids.add(id);
    });
    return ids;
}

// Whether an explicit save can assign identities to a legacy/draft body.
export function hasUnassignedBlocks(document: RichDocument): boolean {
    let missing = false;
    visit(document.content, node => {
        if (isAddressableBlock(node.type) && node.attrs?.blockId == null) missing = true;
    });
    return missing;
}

// Explicit allocation at the storage/import boundary, not on editor mount.
// The domain owns the allocator and persists the returned document atomically.
// Never silently repair duplicate IDs from a persisted document.
export function assignBlockIDs(document: RichDocument, allocate: () => string): RichDocument {
    const next = parseDocument(serializeDocument(document));
    const reserved = blockIDs(next);
    visit(next.content, node => {
        if (!isAddressableBlock(node.type) || node.attrs?.blockId != null) return;
        const id = allocate();
        if (!validBlockID(id) || reserved.has(id)) throw new Error("Invalid or duplicate allocated block ID");
        reserved.add(id);
        node.attrs = { ...node.attrs, blockId: id };
    });
    // Allocation itself can increase the document beyond the transport limit.
    return parseDocument(serializeDocument(next));
}
