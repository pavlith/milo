/** Stable object identity, independent of actions, editors and sessions. */
export interface ResourceRef {
    owner: string;
    type: string;
    id: string;
}

const ownerPattern = /^[a-z][a-z0-9-]*(\.[a-z][a-z0-9-]*)+$/;
const typePattern = /^[a-z][a-z0-9-]*$/;
const idPattern = /^[A-Za-z0-9][A-Za-z0-9._~:-]*$/;

// Match the entire input, including rejecting a trailing newline (JS $ can match before it).
function matches(value: unknown, pattern: RegExp, limit: number): value is string {
    return typeof value === "string" && value.length <= limit && pattern.exec(value)?.[0] === value;
}

/** Syntax validation only. A reference never grants access to the object. */
export function validResourceRef(value: unknown): value is ResourceRef {
    if (!value || typeof value !== "object" || Array.isArray(value)) return false;
    const ref = value as Partial<ResourceRef>;
    return (
        matches(ref.owner, ownerPattern, 90) && matches(ref.type, typePattern, 64) && matches(ref.id, idPattern, 256)
    );
}

/** Return a canonical address, or an empty string for invalid input. */
export function resourceURI(ref: ResourceRef): string {
    return validResourceRef(ref) ? `milo://${ref.owner}/${ref.type}/${ref.id}` : "";
}

/** Parse canonical addresses without URL normalization. */
export function parseResourceRef(uri: string): ResourceRef | undefined {
    const prefix = "milo://";
    if (typeof uri !== "string" || uri.length > prefix.length + 90 + 64 + 256 + 2 || !uri.startsWith(prefix)) return;
    const parts = uri.slice(prefix.length).split("/");
    if (parts.length !== 3) return;
    const ref = { owner: parts[0], type: parts[1], id: parts[2] };
    return validResourceRef(ref) ? ref : undefined;
}

/** Minimal live metadata, shared with the host-only Knowledge projection. */
export interface ResourceProjection {
    ref: ResourceRef;
    title: string;
    revision: string;
    indexExcluded?: boolean;
}

export type ResourceStatus = "available" | "missing" | "unavailable";
export type ResourceDescriptor =
    | { ref: ResourceRef; status: "available"; resource: ResourceProjection }
    | { ref: ResourceRef; status: "missing" | "unavailable"; resource?: never };

export const maxResourceTitleBytes = 512;
export const maxResourceRevisionBytes = 128;

function projectionText(value: unknown, limit: number): value is string {
    return (
        typeof value === "string" &&
        !/\p{Cs}/u.test(value) &&
        !/\p{Cc}/u.test(value.replace(/[\n\t]/g, "")) &&
        new TextEncoder().encode(value).length <= limit
    );
}

function object(value: unknown): value is Record<string, unknown> {
    return !!value && typeof value === "object" && !Array.isArray(value);
}

function onlyKeys(value: Record<string, unknown>, keys: readonly string[]): boolean {
    return Object.keys(value).every((key) => keys.includes(key));
}

function sameRef(a: ResourceRef, b: ResourceRef): boolean {
    return a.owner === b.owner && a.type === b.type && a.id === b.id;
}

function projectionRef(value: unknown): value is ResourceRef {
    return object(value) && onlyKeys(value, ["owner", "type", "id"]) && validResourceRef(value);
}

export function validResourceProjection(value: unknown): value is ResourceProjection {
    return (
        object(value) &&
        onlyKeys(value, ["ref", "title", "revision", "indexExcluded"]) &&
        projectionRef(value.ref) &&
        (value.indexExcluded === undefined || typeof value.indexExcluded === "boolean") &&
        projectionText(value.title, maxResourceTitleBytes) &&
        /[^\p{White_Space}]/u.test(value.title) &&
        projectionText(value.revision, maxResourceRevisionBytes)
    );
}

/** Parse a live metadata result without trusting cached labels or foreign identities. */
export function parseResourceDescriptor(value: unknown, expected?: ResourceRef): ResourceDescriptor | undefined {
    if (
        !object(value) ||
        !onlyKeys(value, ["ref", "status", "resource"]) ||
        !projectionRef(value.ref) ||
        (expected !== undefined && (!validResourceRef(expected) || !sameRef(value.ref, expected)))
    )
        return;
    const { owner, type, id } = value.ref;
    const ref = { owner, type, id };
    if (value.status === "available" && validResourceProjection(value.resource) && sameRef(ref, value.resource.ref)) {
        return { ref, status: "available", resource: { ...value.resource, ref: { ...ref } } };
    }
    if ((value.status === "missing" || value.status === "unavailable") && value.resource == null) {
        return { ref, status: value.status };
    }
}

export const resourceContentVersion = 1;
export const maxResourceContentBytes = 8192;
export const maxResourceContentDependencies = 8;
export const maxResourceContentFragments = 4;
const maxResourceContentQueryBytes = 192;
const maxResourceContentHeadingBytes = 256;
const maxResourceContentPosition = 1000000;
const maxResourceFragmentIDBytes = 64;

/** Host-only, revision-bound disclosure contract. Search results confer no access. */
export type ResourceContentDependency = { ref: ResourceRef; revision: string };
export type ResourceContentRequest = {
    version: typeof resourceContentVersion;
    ref: ResourceRef;
    revision: string;
    maxBytes: number;
    maxFragments?: number;
    query?: string;
    dependencies?: ResourceContentDependency[];
};
type ResourceContentIdentity = { version: typeof resourceContentVersion; ref: ResourceRef; revision: string };
export type ResourceFragment = {
    fragmentId: string;
    kind: "text";
    text: string;
    partial: boolean;
    position?: number;
    heading?: string;
    dependencies?: ResourceContentDependency[];
};
export type ResourceContent = ResourceContentIdentity &
    ({ supported: true; fragments: ResourceFragment[] } | { supported: false; fragments: [] });
/** One admitted, revision-bound fragment in the model context and local receipt. */
export type ResourceExcerpt = ResourceContentIdentity & ResourceFragment & { supported: true };

const fragmentIdPattern = /^[a-z0-9][a-z0-9_-]*$/;

function validContentRevision(value: unknown): value is string {
    return projectionText(value, maxResourceRevisionBytes) && /[^\p{White_Space}]/u.test(value);
}

function validContentDependencies(
    value: unknown,
    source: ResourceRef,
): value is ResourceContentDependency[] | undefined {
    if (value === undefined) return true;
    if (!Array.isArray(value) || value.length > maxResourceContentDependencies) return false;
    const seen = new Set([resourceURI(source)]);
    for (const dependency of value) {
        if (
            !object(dependency) ||
            !onlyKeys(dependency, ["ref", "revision"]) ||
            !projectionRef(dependency.ref) ||
            dependency.ref.owner !== source.owner ||
            !validContentRevision(dependency.revision)
        )
            return false;
        const address = resourceURI(dependency.ref);
        if (seen.has(address)) return false;
        seen.add(address);
    }
    return true;
}

export function validResourceContentRequest(value: unknown): value is ResourceContentRequest {
    return (
        object(value) &&
        onlyKeys(value, ["version", "ref", "revision", "maxBytes", "maxFragments", "query", "dependencies"]) &&
        value.version === resourceContentVersion &&
        projectionRef(value.ref) &&
        validContentRevision(value.revision) &&
        typeof value.maxBytes === "number" &&
        Number.isInteger(value.maxBytes) &&
        value.maxBytes > 0 &&
        value.maxBytes <= maxResourceContentBytes &&
        (value.maxFragments === undefined ||
            (typeof value.maxFragments === "number" &&
                Number.isInteger(value.maxFragments) &&
                value.maxFragments >= 0 &&
                value.maxFragments <= maxResourceContentFragments)) &&
        (value.query === undefined || projectionText(value.query, maxResourceContentQueryBytes)) &&
        validContentDependencies(value.dependencies, value.ref)
    );
}

export function validResourceContent(value: unknown, request: ResourceContentRequest): value is ResourceContent {
    if (
        !validResourceContentRequest(request) ||
        !object(value) ||
        !onlyKeys(value, ["version", "ref", "revision", "supported", "fragments"]) ||
        !validContentIdentity(value, request) ||
        !Array.isArray(value.fragments)
    )
        return false;
    if (value.supported === false) return value.fragments.length === 0;
    if (
        value.supported !== true ||
        value.fragments.length === 0 ||
        value.fragments.length > Math.max(1, request.maxFragments ?? 0)
    )
        return false;
    const seen = new Set<string>();
    const encoder = new TextEncoder();
    let remaining = request.maxBytes;
    for (const fragment of value.fragments) {
        if (!validContentFragment(fragment, request) || seen.has(fragment.fragmentId)) return false;
        seen.add(fragment.fragmentId);
        remaining -= encoder.encode(fragment.text).length;
        if (remaining < 0) return false;
    }
    return true;
}

export function validResourceExcerpt(value: unknown, request: ResourceContentRequest): value is ResourceExcerpt {
    if (
        !validResourceContentRequest(request) ||
        !object(value) ||
        !validContentIdentity(value, request) ||
        value.supported !== true
    )
        return false;
    const { version, ref, revision, supported, ...fragment } = value;
    return validContentFragment(fragment, request);
}

function validContentIdentity(value: Record<string, unknown>, request: ResourceContentRequest): boolean {
    return (
        value.version === request.version &&
        projectionRef(value.ref) &&
        sameRef(value.ref, request.ref) &&
        value.revision === request.revision
    );
}

function validContentFragment(value: unknown, request: ResourceContentRequest): value is ResourceFragment {
    return (
        object(value) &&
        onlyKeys(value, ["fragmentId", "kind", "text", "partial", "position", "heading", "dependencies"]) &&
        matches(value.fragmentId, fragmentIdPattern, maxResourceFragmentIDBytes) &&
        value.kind === "text" &&
        projectionText(value.text, request.maxBytes) &&
        typeof value.partial === "boolean" &&
        (value.position === undefined ||
            (typeof value.position === "number" &&
                Number.isInteger(value.position) &&
                value.position >= 0 &&
                value.position <= maxResourceContentPosition)) &&
        (value.heading === undefined || projectionText(value.heading, maxResourceContentHeadingBytes)) &&
        validContentDependencies(value.dependencies, request.ref) &&
        (value.dependencies?.every((dependency) =>
            request.dependencies?.some(
                (pinned) => sameRef(dependency.ref, pinned.ref) && dependency.revision === pinned.revision,
            ),
        ) ??
            true)
    );
}

/** Directed, source-owner-published edge. Its identity is (source, target, kind).
 * Kind semantics belong to the source owner. No access is granted by an edge. */
export interface ResourceRelation {
    source: ResourceRef;
    target: ResourceRef;
    kind: string;
}

export const maxRelationKindLength = 64;
const relationKindPattern = /^[a-z][a-z0-9-]*$/;

export function validRelationKind(value: unknown): value is string {
    return matches(value, relationKindPattern, maxRelationKindLength);
}

/** Strict wire validation only; optional expected source binds the complete identity. */
export function validResourceRelation(value: unknown, source?: ResourceRef): value is ResourceRelation {
    return (
        object(value) &&
        onlyKeys(value, ["source", "target", "kind"]) &&
        projectionRef(value.source) &&
        projectionRef(value.target) &&
        validRelationKind(value.kind) &&
        !sameRef(value.source, value.target) &&
        (source === undefined || (validResourceRef(source) && sameRef(value.source, source)))
    );
}

/** Collision-free stable key. Never infer reverse edges or collapse different predicates. */
export function resourceRelationKey(relation: ResourceRelation): string {
    return validResourceRelation(relation)
        ? JSON.stringify([resourceURI(relation.source), resourceURI(relation.target), relation.kind])
        : "";
}

export const resourceRelationsMethod = "resource.relations";
export const resourceNeighborPageSize = 8;
export type ResourceNeighborDirection = "incoming" | "outgoing";
export type ResourceNeighborQuery = {
    ref: ResourceRef;
    direction: ResourceNeighborDirection;
    kind?: string;
    after: number;
    snapshot?: string;
};
export type ResourceNeighbor = { relation: ResourceRelation; resource: ResourceProjection };
export type ResourceNeighborPage = {
    ref: ResourceRef;
    direction: ResourceNeighborDirection;
    items: ResourceNeighbor[];
    next: number;
    snapshot: string;
    indexed: boolean;
    supported: boolean;
    incomplete: boolean;
};
const snapshotPattern = /^[a-f0-9]{64}$/;
function validSnapshot(value: unknown): value is string {
    return matches(value, snapshotPattern, 64);
}
export function validResourceNeighborQuery(q: unknown): q is ResourceNeighborQuery {
    if (
        !object(q) ||
        !onlyKeys(q, ["ref", "direction", "after", "snapshot", "kind"]) ||
        (q.kind !== undefined && !validRelationKind(q.kind)) ||
        !projectionRef(q.ref) ||
        typeof q.after !== "number" ||
        !Number.isSafeInteger(q.after) ||
        q.after < 0
    )
        return false;
    const empty = q.snapshot === undefined || q.snapshot === "";
    return q.direction === "incoming"
        ? empty
        : q.direction === "outgoing" &&
              q.after < 1024 &&
              (q.after === 0 ? empty : q.after % resourceNeighborPageSize === 0 && validSnapshot(q.snapshot));
}
export function parseResourceNeighborPage(value: unknown, q: ResourceNeighborQuery): ResourceNeighborPage | undefined {
    if (
        !validResourceNeighborQuery(q) ||
        !object(value) ||
        !onlyKeys(value, ["ref", "direction", "items", "next", "snapshot", "indexed", "supported", "incomplete"]) ||
        !projectionRef(value.ref) ||
        !sameRef(value.ref, q.ref) ||
        value.direction !== q.direction ||
        value.indexed !== (q.direction === "incoming") ||
        typeof value.supported !== "boolean" ||
        typeof value.incomplete !== "boolean" ||
        !Array.isArray(value.items) ||
        value.items.length > resourceNeighborPageSize ||
        typeof value.next !== "number" ||
        !Number.isSafeInteger(value.next) ||
        value.next < 0 ||
        (value.next !== 0 && value.next <= q.after)
    )
        return;
    if (value.indexed) {
        if (!value.supported || value.snapshot !== "") return;
    } else if (
        !validSnapshot(value.snapshot) ||
        (q.after !== 0 && value.snapshot !== q.snapshot) ||
        (value.next !== 0 && (value.next !== q.after + resourceNeighborPageSize || value.next >= 1024))
    )
        return;
    if (!value.supported && (value.items.length || value.next || value.incomplete)) return;
    const seen = new Set<string>();
    for (const item of value.items) {
        if (
            !object(item) ||
            !onlyKeys(item, ["relation", "resource"]) ||
            !validResourceRelation(item.relation) ||
            !validResourceProjection(item.resource)
        )
            return;
        const r = item.relation;
        if (q.kind && q.kind !== r.kind) return;
        if (
            value.indexed
                ? !sameRef(r.target, q.ref) || !sameRef(r.source, item.resource.ref)
                : !sameRef(r.source, q.ref) || !sameRef(r.target, item.resource.ref)
        )
            return;
        const key = resourceRelationKey(r);
        if (seen.has(key)) return;
        seen.add(key);
    }
    return value as unknown as ResourceNeighborPage;
}
