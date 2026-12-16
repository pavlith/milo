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
    return matches(ref.owner, ownerPattern, 90) &&
        matches(ref.type, typePattern, 64) &&
        matches(ref.id, idPattern, 256);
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
