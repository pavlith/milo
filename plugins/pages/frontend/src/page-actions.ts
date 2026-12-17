import { resourceID } from "@milo-platform/plugin-ui/workspace";
import type { DocumentClient, TreeEntry } from "./client";
import { duplicateRecordTitle } from "./record-page-navigation.ts";

/** Page actions use content, tree and metadata revisions independently. */
export function pageActions(client: DocumentClient, changed: () => void, beforeOpen: () => void | Promise<void> = () => {}) {
    const duplicates = new Map<string,string>();
    const creating = new Map<string, { id: string; committed: boolean }>();
    let inFlight = false;
    return {
        async create(parent: string, title: string) {
            if (inFlight) return;
            inFlight = true;
            const pending = creating.get(parent) ?? { id: resourceID(), committed: false };
            creating.set(parent, pending);
            try {
                if (!pending.committed) {
                    const existing = await client.pageHeader(pending.id);
                    if (!existing) await client.createTreeEntry("page", parent, title, pending.id);
                    pending.committed = true;
                    changed();
                }
                await beforeOpen();
                await client.open(pending.id, true);
                creating.delete(parent);
                return pending.id;
            } finally {
                inFlight = false;
            }
        },
        async folder(parent: string, title: string) {
            const id = await client.createTreeEntry("folder", parent, title);
            changed(); return id;
        },
        async rename(entry: TreeEntry, title: string) {
            if (entry.kind === "page")
                await client.renamePage({ id: entry.id, revision: entry.documentRevision }, title);
            else await client.renameFolder(entry, title);
            changed();
        },
        async duplicate(entry: TreeEntry, suffix: string, cleanEditor = false) {
            let id = duplicates.get(entry.id);
            if (!id) {
                id = await client.duplicatePage(
                    { id: entry.id, revision: entry.documentRevision },
                    duplicateRecordTitle(entry.title, suffix), cleanEditor
                );
                duplicates.set(entry.id, id);
                changed();
            }
            await beforeOpen();
            await client.open(id, true);
            duplicates.delete(entry.id);
        },
        async favorite(id: string, favorite: boolean) {
            const context = await client.pageContext(id);
            if (!context) throw Error("Page unavailable");
            await client.setPageOptions(id, { ...context.options, favorite });
            changed();
        },
        async page(id: string): Promise<TreeEntry> {
            const [header, context] = await Promise.all([client.pageHeader(id), client.pageContext(id)]);
            if (!header || !context) throw Error("Page unavailable");
            return {
                ...header,
                revision: context.treeRevision,
                documentRevision: header.revision,
                parent: context.parent,
                kind: "page",
                hasChildren: true,
                icon: context.options.icon,
                favorite: context.options.favorite,
                locked: context.options.locked,
                recordId: context.recordId,
            };
        },
        async trash(entry: TreeEntry) {
            await client.trashEntry({
                id: entry.id,
                revision: entry.kind === "page" ? entry.documentRevision : entry.revision,
                kind: entry.kind,
            });
            changed();
        },
    };
}
