/** Presentation-only contract: no domain SDK, host transport or permissions. */
export type RelationDirection = "incoming" | "outgoing";
export type RelationRow = {
    key: string;
    address: string;
    title: string;
    kind: string;
    sourceOwner: string;
    resourceType: string;
};
export type RelationRequest = { address: string; direction: RelationDirection; after: number; kind?: string; snapshot?: string };
export type RelationResult = {
    items: RelationRow[];
    next: number;
    snapshot: string;
    indexed: boolean;
    supported: boolean;
    incomplete: boolean;
};
export type RelationLoader = (request: RelationRequest, signal: AbortSignal) => Promise<RelationResult>;
export type RelationOptions = {
    load: RelationLoader;
    label?: (item: RelationRow, direction: RelationDirection, locale: "en" | "ru") => string;
    icon?: (item: RelationRow) => string | undefined;
    open?: (address: string, signal: AbortSignal) => void | Promise<void>;
    graph?: (address: string, signal: AbortSignal) => void | Promise<void>;
};
