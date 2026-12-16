// A transport envelope for ProseMirror/Tiptap JSON, independent of a UI
// engine. Structural checks are not a renderer's schema or HTML sanitizer.
export type JSONValue = null | boolean | number | string | JSONValue[] | { [key: string]: JSONValue };
export type Attributes = { [key: string]: JSONValue };
export interface Mark {
    type: string;
    attrs?: Attributes;
}
export interface Node {
    type: string;
    attrs?: Attributes;
    content?: Node[];
    marks?: Mark[];
    text?: string;
}
export interface RichDocument {
    version: 1;
    content: Node & { type: "doc" };
}

export const maxDocumentBytes = 1 << 20;
const maxDepth = 64;
const maxValues = 50000;
const encoder = new TextEncoder();
const typeName = /^[A-Za-z][A-Za-z0-9_-]{0,95}$/;

function invalid(): never {
    throw new Error("Invalid rich document");
}

function record(value: unknown): value is Record<string, unknown> {
    return !!value && typeof value === "object" && !Array.isArray(value) &&
        Object.getPrototypeOf(value) === Object.prototype;
}

function name(value: unknown): value is string {
    return typeof value === "string" && typeName.exec(value)?.[0] === value;
}

function only(value: Record<string, unknown>, keys: readonly string[]) {
    return Object.keys(value).every(key => keys.includes(key));
}

// Input has already passed through JSON.parse. Bound all nested data, not
// only editor nodes, and reject prototype-sensitive attribute keys.
function validateTree(root: unknown) {
    const stack: { value: unknown; depth: number }[] = [{ value: root, depth: 0 }];
    let count = 0;
    while (stack.length) {
        const { value, depth } = stack.pop()!;
        if (++count > maxValues || depth > maxDepth) invalid();
        if (typeof value === "number" && !Number.isFinite(value)) invalid();
        if (Array.isArray(value)) {
            for (const child of value) stack.push({ value: child, depth: depth + 1 });
        } else if (record(value)) {
            for (const [key, child] of Object.entries(value)) {
                if (key === "__proto__" || key === "prototype" || key === "constructor") invalid();
                stack.push({ value: child, depth: depth + 1 });
            }
        }
    }
}

function mark(value: unknown) {
    if (!record(value) || !only(value, ["type", "attrs"]) || !name(value.type) ||
        (value.attrs !== undefined && !record(value.attrs))) invalid();
}

function node(value: unknown, root = false) {
    if (!record(value) || !only(value, ["type", "attrs", "content", "marks", "text"]) ||
        !name(value.type) || (root ? value.type !== "doc" : value.type === "doc") ||
        (value.attrs !== undefined && !record(value.attrs))) invalid();
    if (value.marks !== undefined) {
        if (!Array.isArray(value.marks) || root) invalid();
        for (const item of value.marks) mark(item);
    }
    if (value.type === "text") {
        if (typeof value.text !== "string" || !value.text.length || value.content !== undefined) invalid();
    } else if (value.text !== undefined) {
        invalid();
    }
    if (value.content !== undefined) {
        if (!Array.isArray(value.content)) invalid();
        for (const child of value.content) node(child);
    }
}

export function parseDocument(serialized: string): RichDocument {
    if (typeof serialized !== "string" || serialized.length > maxDocumentBytes ||
        encoder.encode(serialized).length > maxDocumentBytes) invalid();
    const value: unknown = JSON.parse(serialized);
    validateTree(value);
    if (!record(value) || !only(value, ["version", "content"]) || value.version !== 1) invalid();
    node(value.content, true);
    return value as unknown as RichDocument;
}

// Clone through JSON at ownership boundaries so a caller cannot mutate a
// previously accepted snapshot. Engine-specific schemas must be checked
// before mounting; unknown node and mark types are intentionally preserved.
export function serializeDocument(value: RichDocument): string {
    const serialized = JSON.stringify(value);
    parseDocument(serialized);
    return serialized;
}

export function emptyDocument(): RichDocument {
    return { version: 1, content: { type: "doc", content: [{ type: "paragraph" }] } };
}
