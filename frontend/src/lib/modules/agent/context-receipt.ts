import { parseResourceRef, resourceURI, validResourceContent, maxResourceContentDependencies, maxResourceContentFragments, type ResourceProjection, type ResourceContent } from "@milo-platform/plugin-ui/resource";
import { parseAIContext, type AIContextRequest, type AIContextResult } from "../knowledge/ai-context.ts";
import { decodeReply, type Completion, type Message } from "./protocol.ts";
import { contextBudget, type ContextBudgetUsage } from "./context-budget.ts";

export type ContentExcerpt = Extract<ResourceContent, { supported: true }>;
export type ContextReceipt = {
    callId: string; graph: AIContextResult; bytes: number; estimatedTokens: number; budget: ContextBudgetUsage;
    content?: { excerpts: ContentExcerpt[]; truncated: boolean; incomplete: boolean };
};
export type ContextSource = { address: string; resource: ResourceProjection; number: number; excerpt?: ContentExcerpt; excerpts?: ContentExcerpt[]; fragmentReceipts?: ReadonlyMap<string, number> };
export type CitationPart = { text: string; source?: ContextSource; receiptIndex?: number };

const object = (v: unknown): v is Record<string, unknown> => !!v && typeof v === "object" && !Array.isArray(v);
const exact = (v: Record<string, unknown>, keys: string[]) =>
    Object.keys(v).length === keys.length && keys.every(k => Object.hasOwn(v, k));

/** Receipt is a native response sidecar, never a field of model history. */
export function decodeCompletion(raw: string, request: Completion): { reply: Message; receipt?: ContextReceipt } {
    if (!request.resourceContext) return { reply: decodeReply(raw, request.mode) };
    const envelope: unknown = JSON.parse(raw);
    const approval = request.resourceContext;
    if (!object(envelope) || !exact(envelope, ["reply", "context"]) || !object(envelope.context) ||
        !exact(envelope.context, ["callId", "json", "bytes", "estimatedTokens", "budget"])) throw Error("Invalid context receipt");
    const receipt = envelope.context;
    const budget = receipt.budget;
    const bounded = (v: unknown, limit: number): v is number => typeof v === "number" && Number.isInteger(v) && v >= 0 && v <= limit;
    if (!object(budget) || !exact(budget, ["providerCalls", "contentReads", "elapsedMillis"]) ||
        !bounded(budget.providerCalls, contextBudget.providerCalls) || !bounded(budget.contentReads, contextBudget.contentSources) ||
        budget.contentReads > budget.providerCalls || !bounded(budget.elapsedMillis, contextBudget.retrievalMillis) ||
        (!approval.content && budget.contentReads !== 0)) throw Error("Invalid context budget");
    const seedAddress = approval.scope.find(item => item.handle === approval.handle)?.address;
    const seed = seedAddress && parseResourceRef(seedAddress);
    if (!seed || receipt.callId !== approval.callId || typeof receipt.json !== "string" ||
        receipt.bytes !== new TextEncoder().encode(receipt.json).length ||
        receipt.estimatedTokens !== Math.ceil((receipt.bytes as number) / 3) + 32 ||
        (receipt.bytes as number) > contextBudget.bytes || (receipt.estimatedTokens as number) > contextBudget.estimatedTokens) throw Error("Invalid context receipt");
    const q: AIContextRequest = { version: 1, seed, depth: approval.relations ? contextBudget.depth : 0, direction: approval.relations ? "both" : "outgoing", maxNodes: contextBudget.resources, maxEdges: contextBudget.relations, maxBytes: contextBudget.bytes };
    let graphRaw = receipt.json;
    let content: ContextReceipt["content"];
    if (approval.content) {
        const value: unknown = JSON.parse(receipt.json);
        if (!object(value) || !exact(value, ["graph", "contents", "truncated", "incomplete"]) ||
            !Array.isArray(value.contents) || value.contents.length > contextBudget.fragments || typeof value.truncated !== "boolean" || typeof value.incomplete !== "boolean") throw Error("Invalid content receipt");
        graphRaw = JSON.stringify(value.graph);
        content = { excerpts: value.contents, truncated: value.truncated, incomplete: value.incomplete };
    }
    const graph = parseAIContext(graphRaw, q);
    const allowed = new Set(approval.scope.map(item => item.address));
    if (!graph || graph.nodes.some(node => !allowed.has(resourceURI(node.resource.ref)))) throw Error("Invalid context sources");
    if (content) {
        const nodes = new Map(graph.nodes.map(({ resource }) => [resourceURI(resource.ref), resource]));
        const seen = new Set<string>();
        const totals = new Map<string, { bytes: number; count: number }>();
        for (const item of content.excerpts) {
            const address = resourceURI(item?.ref);
            const resource = nodes.get(address);
            if (!resource || !object(item) || Object.hasOwn(item, "additional")) throw Error("Invalid content source");
            const outgoing = new Set(graph.edges
                .filter(edge => resourceURI(edge.source) === address && edge.target.owner === resource.ref.owner)
                .map(edge => resourceURI(edge.target)));
            const dependencies = [...outgoing].sort().flatMap(target => {
                const dependency = nodes.get(target);
                return dependency?.revision ? [{ ref: dependency.ref, revision: dependency.revision }] : [];
            }).slice(0, maxResourceContentDependencies);
            if (!validResourceContent(item, {
                version: 1, ref: resource.ref, revision: resource.revision, maxBytes: contextBudget.excerptBytes, dependencies,
            }) || !item.supported) throw Error("Invalid content excerpt");
            const key = address + "#" + item.fragmentId;
            const total = totals.get(address) ?? { bytes: 0, count: 0 };
            total.bytes += new TextEncoder().encode(item.text).length;
            total.count++;
            if (seen.has(key) || total.bytes > contextBudget.excerptBytes || total.count > maxResourceContentFragments) throw Error("Invalid content source");
            seen.add(key);
            totals.set(address, total);
            if (totals.size > budget.contentReads) throw Error("Invalid content source");
        }
    }
    return { reply: decodeReply(JSON.stringify(envelope.reply), request.mode),
        receipt: { callId: approval.callId, graph, bytes: receipt.bytes as number, estimatedTokens: receipt.estimatedTokens as number, budget: { providerCalls: budget.providerCalls, contentReads: budget.contentReads, elapsedMillis: budget.elapsedMillis }, ...(content ? { content } : {}) } };
}

/** Only receipts delivered during this user turn can resolve a citation.
 * Preserve first occurrence numbering and latest delivered metadata. */
export function turnSources(messages: readonly Message[], receipts: Readonly<Record<number, ContextReceipt>>, index: number): ContextSource[] {
    const sources = new Map<string, ContextSource>();
    const delivered = new Map<string, string>();
    const ambiguous = new Set<string>();
    let start = index;
    while (start >= 0 && messages[start]?.role !== "user") start--;
    if (start < 0 || index >= messages.length) return [];
    for (let i = start + 1; i <= index; i++) {
        const receipt = receipts[i];
        if (!receipt) continue;
        for (const { resource } of receipt.graph.nodes) {
            const address = resourceURI(resource.ref);
            const previous = sources.get(address);
            const fragments = new Map<string, ContentExcerpt>();
            const fragmentReceipts = new Map<string, number>();
            if (previous?.resource.revision === resource.revision) {
                for (const excerpt of previous.excerpts ?? []) fragments.set(excerpt.fragmentId, excerpt);
                for (const [id, at] of previous.fragmentReceipts ?? []) fragmentReceipts.set(id, at);
            }
            for (const excerpt of receipt.content?.excerpts ?? []) {
                if (resourceURI(excerpt.ref) !== address) continue;
                const key = address + "#" + excerpt.fragmentId;
                const signature = JSON.stringify(excerpt);
                // The model marker has no revision or window identifier. Never
                // resolve it to a different historical text when reused in a turn.
                if (delivered.has(key) && delivered.get(key) !== signature) ambiguous.add(key);
                delivered.set(key, signature);
                fragments.set(excerpt.fragmentId, excerpt);
                fragmentReceipts.set(excerpt.fragmentId, i);
            }
            const excerpts = [...fragments.values()].filter(excerpt => !ambiguous.has(address + "#" + excerpt.fragmentId));
            sources.set(address, { address, resource, number: previous?.number ?? sources.size + 1,
                ...(excerpts.length ? { excerpt: excerpts[0], excerpts, fragmentReceipts } : {}) });
        }
    }
    return [...sources.values()];
}

/** Unknown or malformed model references remain inert, ordinary text. */
export function citationParts(text: string, sources: readonly ContextSource[]): CitationPart[] {
    const known = new Map(sources.map(source => [source.address, source]));
    const fragments = new Map(sources.flatMap(source => (source.excerpts ?? [])
        .map((excerpt, index) => [source.address + "#" + excerpt.fragmentId, {
            source: { ...source, excerpt }, receiptIndex: source.fragmentReceipts?.get(excerpt.fragmentId), index,
        }] as const)));
    const parts: CitationPart[] = [];
    let cursor = 0;
    for (const match of text.matchAll(/\[\[(source|fragment):(milo:\/\/[^\s\[\]]{1,485})\]\]/g)) {
        const fragment = match[1] === "fragment" ? fragments.get(match[2]) : undefined;
        const source = match[1] === "fragment" ? fragment?.source : known.get(match[2]);
        if (!source || match.index === undefined || (fragment && fragment.receiptIndex === undefined)) continue;
        if (match.index > cursor) parts.push({ text: text.slice(cursor, match.index) });
        parts.push(fragment ? { text: "[" + source.number + "." + (fragment.index + 1) + "]", source, receiptIndex: fragment.receiptIndex }
            : { text: "[" + source.number + "]", source });
        cursor = match.index + match[0].length;
    }
    if (cursor < text.length) parts.push({ text: text.slice(cursor) });
    return parts;
}

/** Display only delivered data. Admission order is not a numeric relevance score. */
export function receiptSourceGroups(receipt: ContextReceipt) {
    const passages = receipt.content?.excerpts ?? [];
    return receipt.graph.nodes.map(node => {
        const address = resourceURI(node.resource.ref);
        return { ...node, address, passages: passages.flatMap((excerpt, index) =>
            resourceURI(excerpt.ref) === address ? [{ excerpt, order: index + 1, key: address + "#" + excerpt.fragmentId }] : []) };
    });
}

/** A document passage may point to a separately verified, same-revision block.
 * An arbitrary provider fragment ID is not a resource address. */
export function fragmentNavigationAddress(receipt: ContextReceipt, excerpt: ContentExcerpt): string {
    const address = resourceURI(excerpt.ref);
    if (!receipt.content?.excerpts.includes(excerpt) || excerpt.ref.type !== "document") return address;
    const target = receipt.graph.nodes.find(({ resource }) => resource.ref.owner === excerpt.ref.owner &&
        resource.ref.type === "block" && resource.ref.id === excerpt.fragmentId && resource.revision === excerpt.revision);
    if (target && receipt.graph.edges.some(edge => edge.kind === "contains" &&
        resourceURI(edge.source) === address && resourceURI(edge.target) === resourceURI(target.resource.ref))) {
        return resourceURI(target.resource.ref);
    }
    return address;
}
