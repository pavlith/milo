export type RecordPagePlacement = "full" | "beside" | "center";

export function recordPageAction(placement: RecordPagePlacement): string {
    switch (placement) {
        case "full": return "open";
        case "beside": return "record-page-beside";
        case "center": return "record-page-center";
        default: throw Error("Invalid record page placement");
    }
}

const recordPattern = /^record:([0-9a-f]{32})$/;
export function recordPageID(resource: string): string | undefined {
    return recordPattern.exec(resource)?.[1];
}
export function recordPageResource(id: string): string {
    if (!/^[0-9a-f]{32}$/.test(id)) throw Error("Invalid record identity");
    return "record:" + id;
}
export const defaultRecordViewAnchor = "view:default";
export function recordViewAnchor(viewId?: string): string {
    if (viewId === undefined) return defaultRecordViewAnchor;
    if (!/^[0-9a-f]{32}$/.test(viewId)) throw Error("Invalid view identity");
    return "view:" + viewId;
}
export function recordViewID(anchor: string): string | undefined {
    return /^view:([0-9a-f]{32})$/.exec(anchor)?.[1];
}
export function pageResourceAddress(owner: string, document: string, record?: string): string {
    return record ? `milo://${owner}/record/${record}` : `milo://${owner}/document/${document}`;
}

/** Keep the localized copy title within the backend's UTF-8 byte limit. */
export function duplicateRecordTitle(title: string, suffix: string): string {
    const encoder = new TextEncoder();
    const limit = 220 - encoder.encode(suffix).length;
    if (limit < 1) throw Error("Invalid copy suffix");
    let prefix = "", bytes = 0;
    for (const point of title.trim()) {
        const size = encoder.encode(point).length;
        if (bytes + size > limit) break;
        prefix += point;
        bytes += size;
    }
    return (prefix.trimEnd() + suffix).trim();
}
