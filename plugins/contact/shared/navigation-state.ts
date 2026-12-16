import { sectionResource, validContactID, viewFor } from "./client.ts";

export type PresentationState = { initial: string | undefined; save: (value: string) => void };

export function readPresentationState(initial?: string) {
    try {
        const value: unknown = JSON.parse(initial ?? "null");
        if (value && typeof value === "object" && !Array.isArray(value)) return value as Record<string, unknown>;
    } catch { /* Older hosts and new surfaces start with defaults. */ }
    return {};
}

export function directoryState(resource: string, mobile: boolean, initial?: string) {
    const saved = readPresentationState(initial);
    const section = mobile && sectionResource(saved.section) ? saved.section : resource;
    const sameSection = saved.section === section;
    const view = viewFor(section);
    if (sameSection) {
        if (typeof saved.search === "string") view.search = saved.search.slice(0, mobile ? 64 : 192);
        if (!view.kind && (saved.kind === "person" || saved.kind === "organization")) view.kind = saved.kind;
        if (!mobile && validContactID(saved.organization)) view.organization = saved.organization;
        if (saved.favorite === true) view.favorite = true;
        if (!view.group && typeof saved.group === "string") view.group = viewFor("group:" + saved.group).group;
        if (saved.sort === "reverse" || saved.sort === "updated") view.sort = saved.sort;
    }
    return {
        section,
        view,
        layout: saved.layout === "list" ? "list" as const : "table" as const,
        grouped: saved.grouped === true,
        scroll: sameSection ? scrollPosition(saved.scroll) : 0,
        pages: sameSection && typeof saved.pages === "number" && Number.isSafeInteger(saved.pages)
            ? Math.max(1, saved.pages) : 1,
    };
}

export function scrollPosition(value: unknown) {
    return typeof value === "number" && Number.isFinite(value) ? Math.max(0, value) : 0;
}
