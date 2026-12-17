import { parseResourceRef, resourceURI, validResourceExcerpt, resourceContentVersion, maxResourceContentDependencies, maxResourceContentFragments, type ResourceProjection, type ResourceExcerpt } from "@milo-platform/plugin-ui/resource";
import { aiContextVersion, parseAIContext, type AIContextRequest, type AIContextResult } from "../graph/ai-context.ts";
import { decodeReply, type Completion, type Message } from "./protocol.ts";
import { contextBudget, estimateContextTokens, type ContextBudgetUsage } from "./context-budget.ts";

export type ContextReceipt = {
    callId: string; graph: AIContextResult; bytes: number; estimatedTokens: number; budget: ContextBudgetUsage;
    content?: { fragments: ResourceExcerpt[]; truncated: boolean; incomplete: boolean };
};
type FragmentCitation = { excerpt: ResourceExcerpt; key: string; receiptIndex: number; title: string };
type ContextSource = {
    address: string;
    resource: ResourceProjection;
    number: number;
    ambiguousRevision: boolean;
    fragments: ReadonlyMap<string, FragmentCitation>;
};
type CitationTarget =
    | { kind: "resource"; source: ContextSource }
    | { kind: "fragment"; fragment: FragmentCitation };
export type CitationPart = { text: string; target?: CitationTarget };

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
        receipt.estimatedTokens !== estimateContextTokens(receipt.bytes as number) ||
        (receipt.bytes as number) > contextBudget.bytes || (receipt.estimatedTokens as number) > contextBudget.estimatedTokens) throw Error("Invalid context receipt");
    const q: AIContextRequest = { version: aiContextVersion, seed, depth: approval.relations ? contextBudget.depth : 0, direction: approval.relations ? "both" : "outgoing", maxNodes: contextBudget.resources, maxEdges: contextBudget.relations, maxBytes: contextBudget.bytes };
    let graphRaw = receipt.json;
    let content: ContextReceipt["content"];
    if (approval.content) {
        const value: unknown = JSON.parse(receipt.json);
        if (!object(value) || !exact(value, ["graph", "contents", "truncated", "incomplete"]) ||
            !Array.isArray(value.contents) || value.contents.length > contextBudget.fragments || typeof value.truncated !== "boolean" || typeof value.incomplete !== "boolean") throw Error("Invalid content receipt");
        graphRaw = JSON.stringify(value.graph);
        content = { fragments: value.contents, truncated: value.truncated, incomplete: value.incomplete };
    }
    const graph = parseAIContext(graphRaw, q);
    const allowed = new Set(approval.scope.map(item => item.address));
    if (!graph || graph.nodes.some(node => !allowed.has(resourceURI(node.resource.ref)))) throw Error("Invalid context sources");
    if (content) {
        const nodes = new Map(graph.nodes.map(({ resource }) => [resourceURI(resource.ref), resource]));
        const seen = new Set<string>();
        const totals = new Map<string, { bytes: number; count: number }>();
        for (const item of content.fragments) {
            const address = resourceURI(item?.ref);
            const resource = nodes.get(address);
            if (!resource || !object(item)) throw Error("Invalid content source");
            const outgoing = new Set(graph.edges
                .filter(edge => resourceURI(edge.source) === address && edge.target.owner === resource.ref.owner)
                .map(edge => resourceURI(edge.target)));
            const dependencies = [...outgoing].sort().flatMap(target => {
                const dependency = nodes.get(target);
                return dependency?.revision ? [{ ref: dependency.ref, revision: dependency.revision }] : [];
            }).slice(0, maxResourceContentDependencies);
            if (!validResourceExcerpt(item, {
                version: resourceContentVersion, ref: resource.ref, revision: resource.revision, maxBytes: contextBudget.excerptBytes, dependencies,
            })) throw Error("Invalid content excerpt");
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
            const fragments = new Map(previous?.fragments);
            for (const excerpt of receipt.content?.fragments ?? []) {
                if (resourceURI(excerpt.ref) !== address) continue;
                const key = address + "#" + excerpt.fragmentId;
                const earlier = fragments.get(key);
                // A marker carries neither a revision nor the window sent to the model.
                if (earlier && JSON.stringify(earlier.excerpt) !== JSON.stringify(excerpt)) {
                    ambiguous.add(key);
                    fragments.delete(key);
                }
                if (!ambiguous.has(key)) fragments.set(key, { excerpt, key, receiptIndex: i, title: resource.title });
            }
            sources.set(address, {
                address, resource, number: previous?.number ?? sources.size + 1, fragments,
                ambiguousRevision: previous !== undefined && (previous.ambiguousRevision || previous.resource.revision !== resource.revision),
            });
        }
    }
    return [...sources.values()];
}

/** Unknown or malformed model references remain inert, ordinary text. */
export function citationParts(text: string, sources: readonly ContextSource[]): CitationPart[] {
    const known = new Map(sources.filter(source => !source.ambiguousRevision).map(source => [source.address, source]));
    const fragments = new Map(sources.flatMap(source => [...source.fragments.values()]
        .map((fragment, index) => [fragment.key, { source, fragment, number: index + 1 }] as const)));
    const parts: CitationPart[] = [];
    let cursor = 0;
    for (const match of text.matchAll(/\[\[(source|fragment):(milo:\/\/[^\s\[\]]{1,485})\]\]/g)) {
        const cited = match[1] === "fragment" ? fragments.get(match[2]) : undefined;
        const source = match[1] === "fragment" ? cited?.source : known.get(match[2]);
        if (!source || match.index === undefined) continue;
        if (match.index > cursor) parts.push({ text: text.slice(cursor, match.index) });
        parts.push(cited ? {
            text: "[" + source.number + "." + cited.number + "]",
            target: { kind: "fragment", fragment: cited.fragment },
        } : {
            text: "[" + source.number + "]",
            target: { kind: "resource", source },
        });
        cursor = match.index + match[0].length;
    }
    if (cursor < text.length) parts.push({ text: text.slice(cursor) });
    return parts;
}

/** Display only delivered data. Admission order is not a numeric relevance score. */
export function receiptSourceGroups(receipt: ContextReceipt) {
    const passages = receipt.content?.fragments ?? [];
    return receipt.graph.nodes.map(node => {
        const address = resourceURI(node.resource.ref);
        return { ...node, address, passages: passages.flatMap((excerpt, index) =>
            resourceURI(excerpt.ref) === address ? [{ excerpt, order: index + 1, key: address + "#" + excerpt.fragmentId }] : []) };
    });
}

/** A page passage may point to a separately verified block revision.
 * An arbitrary provider fragment ID is not a resource address. */
export function fragmentNavigationAddress(receipt: ContextReceipt, excerpt: ResourceExcerpt): string {
    const address = resourceURI(excerpt.ref);
    if (!receipt.content?.fragments.includes(excerpt) || !["document","record"].includes(excerpt.ref.type)) return address;
    const target = receipt.graph.nodes.find(({ resource }) => resource.ref.owner === excerpt.ref.owner &&
        resource.ref.type === "block" && resource.ref.id === excerpt.fragmentId &&
        ((excerpt.ref.type === "document" && resource.revision === excerpt.revision) ||
            excerpt.dependencies?.some(dependency => resourceURI(dependency.ref) === resourceURI(resource.ref) && dependency.revision === resource.revision)));
    if (target && receipt.graph.edges.some(edge => edge.kind === "contains" &&
        resourceURI(edge.source) === address && resourceURI(edge.target) === resourceURI(target.resource.ref))) {
        return resourceURI(target.resource.ref);
    }
    return address;
}
