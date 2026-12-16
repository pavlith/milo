import { parseResourceRef, resourceURI, validResourceRef, type ResourceProjection, type ResourceRef } from "@milo-platform/plugin-ui/resource";
import { parseAIContext, type AIContextRequest, type AIContextResult } from "../knowledge/ai-context.ts";
import { decodeReply, type Completion, type Message } from "./protocol.ts";

export type ContentExcerpt = { version: 1; ref: ResourceRef; revision: string; supported: true; text: string; partial: boolean };
export type ContextReceipt = {
    callId: string; graph: AIContextResult; bytes: number; estimatedTokens: number;
    content?: { excerpts: ContentExcerpt[]; truncated: boolean; incomplete: boolean };
};
export type ContextSource = { address: string; resource: ResourceProjection; number: number; excerpt?: ContentExcerpt };
export type CitationPart = { text: string; source?: ContextSource };

const object = (v: unknown): v is Record<string, unknown> => !!v && typeof v === "object" && !Array.isArray(v);
const exact = (v: Record<string, unknown>, keys: string[]) =>
    Object.keys(v).length === keys.length && keys.every(k => Object.hasOwn(v, k));

/** Receipt is a native response sidecar, never a field of model history. */
export function decodeCompletion(raw: string, request: Completion): { reply: Message; receipt?: ContextReceipt } {
    if (!request.resourceContext) return { reply: decodeReply(raw, request.mode) };
    const envelope: unknown = JSON.parse(raw);
    const approval = request.resourceContext;
    if (!object(envelope) || !exact(envelope, ["reply", "context"]) || !object(envelope.context) ||
        !exact(envelope.context, ["callId", "json", "bytes", "estimatedTokens"])) throw Error("Invalid context receipt");
    const receipt = envelope.context;
    const seedAddress = approval.scope.find(item => item.handle === approval.handle)?.address;
    const seed = seedAddress && parseResourceRef(seedAddress);
    if (!seed || receipt.callId !== approval.callId || typeof receipt.json !== "string" ||
        receipt.bytes !== new TextEncoder().encode(receipt.json).length ||
        receipt.estimatedTokens !== Math.ceil((receipt.bytes as number) / 3) + 32 ||
        (receipt.bytes as number) > 6000 || (receipt.estimatedTokens as number) > 2048) throw Error("Invalid context receipt");
    const q: AIContextRequest = { version: 1, seed, depth: 2, direction: "both", maxNodes: 12, maxEdges: 24, maxBytes: 6000 };
    let graphRaw = receipt.json;
    let content: ContextReceipt["content"];
    if (approval.content) {
        const value: unknown = JSON.parse(receipt.json);
        if (!object(value) || !exact(value, ["graph", "contents", "truncated", "incomplete"]) ||
            !Array.isArray(value.contents) || value.contents.length > 4 || typeof value.truncated !== "boolean" || typeof value.incomplete !== "boolean") throw Error("Invalid content receipt");
        graphRaw = JSON.stringify(value.graph);
        content = { excerpts: value.contents, truncated: value.truncated, incomplete: value.incomplete };
    }
    const graph = parseAIContext(graphRaw, q);
    const allowed = new Set(approval.scope.map(item => item.address));
    if (!graph || graph.nodes.some(node => !allowed.has(resourceURI(node.resource.ref)))) throw Error("Invalid context sources");
    if (content) {
        const seen = new Set<string>();
        for (const item of content.excerpts) {
            if (!object(item) || !exact(item, ["version", "ref", "revision", "supported", "text", "partial"]) ||
                item.version !== 1 || item.supported !== true || !object(item.ref) || !exact(item.ref, ["owner", "type", "id"]) || !validResourceRef(item.ref) ||
                typeof item.text !== "string" || new TextEncoder().encode(item.text).length > 1024 || /[\u0000-\u0008\u000b-\u001f\u007f-\u009f]/.test(item.text) || /\p{Cs}/u.test(item.text) ||
                typeof item.partial !== "boolean" || typeof item.revision !== "string" || !item.revision) throw Error("Invalid content excerpt");
            const address = resourceURI(item.ref);
            const node = graph.nodes.find(n => resourceURI(n.resource.ref) === address);
            if (!node || node.resource.revision !== item.revision || seen.has(address)) throw Error("Invalid content source");
            seen.add(address);
        }
    }
    return { reply: decodeReply(JSON.stringify(envelope.reply), request.mode),
        receipt: { callId: approval.callId, graph, bytes: receipt.bytes as number, estimatedTokens: receipt.estimatedTokens as number, ...(content ? { content } : {}) } };
}

/** Only receipts delivered during this user turn can resolve a citation.
 * Preserve first occurrence numbering and latest delivered metadata. */
export function turnSources(messages: readonly Message[], receipts: Readonly<Record<number, ContextReceipt>>, index: number): ContextSource[] {
    const sources = new Map<string, ContextSource>();
    let start = index;
    while (start >= 0 && messages[start]?.role !== "user") start--;
    for (let i = start + 1; i <= index; i++) {
        const receipt = receipts[i];
        if (!receipt) continue;
        for (const { resource } of receipt.graph.nodes) {
            const address = resourceURI(resource.ref);
            const previous = sources.get(address);
            const excerpt = receipt.content?.excerpts.find(item => resourceURI(item.ref) === address) ??
                (previous && previous.resource.revision === resource.revision ? previous.excerpt : undefined);
            sources.set(address, { address, resource, number: previous?.number ?? sources.size + 1, ...(excerpt ? { excerpt } : {}) });
        }
    }
    return [...sources.values()];
}

/** Unknown or malformed model references remain inert, ordinary text. */
export function citationParts(text: string, sources: readonly ContextSource[]): CitationPart[] {
    const known = new Map(sources.map(source => [source.address, source]));
    const parts: CitationPart[] = [];
    let cursor = 0;
    for (const match of text.matchAll(/\[\[(source|content):(milo:\/\/[^\s\[\]]{1,420})\]\]/g)) {
        const source = known.get(match[2]);
        if (!source || (match[1] === "content" && !source.excerpt) || match.index === undefined) continue;
        if (match.index > cursor) parts.push({ text: text.slice(cursor, match.index) });
        parts.push({ text: "[" + source.number + "]", source });
        cursor = match.index + match[0].length;
    }
    if (cursor < text.length) parts.push({ text: text.slice(cursor) });
    return parts;
}
