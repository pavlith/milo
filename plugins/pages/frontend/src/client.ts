import { ownedClient, resourceID, validResourceID, type OwnedTransport } from "@milo-platform/plugin-ui/workspace";
import { parseDocument, serializeDocument, maxDocumentBytes, type RichDocument } from "@milo-platform/editor/document";
import { templateClient } from "./templates.ts";
import { sendTransfer } from "./transfer.ts";
import { owner } from "./identity.ts";
import { parseResourceRef } from "@milo-platform/plugin-ui/resource";
import { previewResource, readResourceMedia, liveResourceLinks, referenceMatches, searchResourceFiles, importResourceFile, type ResourceFileFilter, searchResourceReferences, openResourceReference, discoverResourceReferences, type ReferenceProvider } from "@milo-platform/plugin-ui/integrations";

export {owner};
export type Ref = { id: string; revision: number };
export type Summary = Ref & { title: string; created: number; updated: number };
export type Document = Summary & { content: RichDocument };
type Header = Summary & { size: number };
type Chunk = Ref & { offset: number; size: number; data: string };
export type TreeKind = "page" | "folder";
export type TreeEntry = Ref & { parent: string; kind: TreeKind; title: string; hasChildren: boolean; icon: string; documentRevision: number; favorite: boolean; locked: boolean; recordId?: string };
export type TreePage = { items: TreeEntry[]; next: string };
export type PageOptions = { revision: number; icon: string; cover: string; favorite: boolean; wide: boolean; small: boolean; locked: boolean };
export type RecordPageNeighbor = { id: string; title: string };
export type RecordPageNavigation = { collectionId: string; collectionTitle: string; collectionRevision: number; viewId?: string; previous: RecordPageNeighbor | null; next: RecordPageNeighbor | null };
export type PageContext = { options: PageOptions; path: { id: string; kind: TreeKind; title: string }[]; treeRevision: number; parent: string; recordId: string; recordNavigation?: RecordPageNavigation };
export type PageShortcut = { id: string; title: string; icon: string; revision: number; recordId?: string };
export type ShortcutPage = { items: PageShortcut[]; next: string };
export type TrashEntry = Ref & { kind: TreeKind; title: string };
export type RecoveryRef = { id: string; token: string };
export type RecoveryDraft = Ref & RecoveryRef & { title: string; content: RichDocument };
type RecoveryHeader = Ref & RecoveryRef & { title: string; size: number };
type RecoveryChunk = RecoveryRef & { offset: number; size: number; data: string };
const readBytes = 32768;

export type ReferenceMatch = { uri: string; label: string };

export function validTreeTitle(title: string) {
    const trimmed = title.trim();
    return !!trimmed && new TextEncoder().encode(trimmed).length <= 220 && !/[\x00-\x1f\x7f-\x9f]/.test(title);
}

export function documentResource(value: string) {
    const fresh = value.startsWith("new:");
    const id = fresh ? value.slice(4) : value;
    return validResourceID(id) && id.length === 32 ? { id, fresh } : undefined;
}

function decode(value: string, expected: number) {
    if (typeof value !== "string" || value.length !== Math.ceil(expected / 3) * 4) throw new Error("Invalid chunk");
    const binary = atob(value);
    if (binary.length !== expected || btoa(binary) !== value) throw new Error("Invalid chunk");
    return Uint8Array.from(binary, c => c.charCodeAt(0));
}

import { recordPageAction, recordPageResource, recordPageID, recordViewAnchor, pageResourceAddress, type RecordPagePlacement } from "./record-page-navigation.ts";
export type { RecordPagePlacement } from "./record-page-navigation.ts";

export function documentClient(transport: OwnedTransport, dialog = false, template?: {collectionId:string;templateId:string}) {
    const storage=ownedClient(owner,transport);
    const {open}=storage;
    async function clean(id: string) {
        const status = await transport.resourceStatus?.(owner + ".editor", id);
        if (status?.dirty) throw Error("Save or discard the open page first");
    }
    let templateCollection: Ref | undefined;
    async function collectionSnapshot(signal?:AbortSignal) {
        const value=await storage.query<Summary|null>("collection-get",{id:template!.collectionId},signal);
        if (!value) throw Error("Collection unavailable");
        return {id:value.id,revision:value.revision};
    }
    async function query<T>(name:string,args:Record<string,unknown>,signal?:AbortSignal):Promise<T> {
        if (template) {
            if (name==="read-header") {
                templateCollection=await collectionSnapshot(signal);
                return storage.query<T>("template-read-header",{...templateCollection,templateId:template.templateId},signal);
            }
            if (name==="read-chunk") return storage.query<T>("template-read-chunk",args,signal);
            if (name==="page-context") {
                const collection=await collectionSnapshot(signal);
                const t=await storage.query<import("./templates").RecordTemplate|null>("template-get",{...collection,templateId:template.templateId},signal);
                if (!t) return null as T;
                return {options:{revision:t.revision,icon:t.icon,cover:t.cover,wide:t.wide,small:t.small,favorite:false,locked:false},path:[],treeRevision:0,parent:"",recordId:""} as T;
            }
            if (name==="draft-header"||name==="draft-chunk") {
                const value=await storage.query<Record<string,unknown>|null>(name,{...args,id:"template:"+args.id},signal);
                return (value?{...value,id:args.id}:null) as T;
            }
        }
        return storage.query<T>(name,args,signal);
    }
    async function mutate(name:string,args:Record<string,unknown>) {
        if (template) {
            if (name==="page-visit") return;
            if (name==="draft-discard") return storage.mutate(name,{...args,id:"template:"+args.id});
            if (name==="write-begin") {
                if (args.id!==template.templateId||Number(args.revision)<1||!templateCollection) throw Error("Invalid template write");
                args=args.recovery?{...args,id:"template:"+args.id}:{...args,templateCollection:template.collectionId,collectionRevision:templateCollection.revision};
            }
            if (name==="page-options") {
                const collection=await collectionSnapshot();
                const t=await storage.query<import("./templates").RecordTemplate|null>("template-get",{...collection,templateId:template.templateId});
                if (!t||t.revision!==args.revision) throw Error("Template changed");
                await templateClient(transport).save(collection,{...t,icon:args.icon as string,cover:args.cover as string,wide:args.wide as boolean,small:args.small as boolean});
                templateCollection=await collectionSnapshot();
                return;
            }
            if (["trash-entry","page-rename","favorite-move","trash-restore","trash-purge","page-duplicate","block-move","tree-create","tree-move"].includes(name)) throw Error("Unavailable for templates");
        }
        return storage.mutate(name,args);
    }
    const editorResource = async (id: string, signal?: AbortSignal) => {
        if (recordPageID(id) || id.startsWith("new:")) return id;
        if (!validResourceID(id)) throw Error("Invalid page identity");
        const resource = await query<string>("document-editor-resource", {id}, signal);
        if (resource !== id && !recordPageID(resource)) throw Error("Invalid editor route");
        return resource;
    };
    const pageHeader = (id: string, signal?: AbortSignal) => query<Header | null>("read-header", { id }, signal);
    const subscribeResource = liveResourceLinks(transport.integrations);
    async function write(ref: Ref, title: string, content: RichDocument, signal?: AbortSignal, recovery = false, previous = "") {
        const bytes = new TextEncoder().encode(serializeDocument(content));
        return sendTransfer(mutate,{...ref,title,recovery,previous},bytes,signal);
    }
    return {
        subscribeResource,
        dialog,
        async copyTemplateDraft(draft:RecoveryDraft,title:string) {
            if(!template||draft.id!==template.templateId)throw Error("Invalid template draft");
            const collection=await collectionSnapshot();
            const current=await storage.query<Summary|null>("template-get",{...collection,templateId:template.templateId});
            const id=resourceID();
            await storage.mutate("template-draft-copy",{...collection,templateId:template.templateId,templateRevision:current?.revision??0,newTemplateId:id,title,token:draft.token});
            return id;
        },
        pageContext: (id: string, signal?: AbortSignal, viewId?: string) => query<PageContext | null>("page-context", { id, viewId }, signal),
        pageParents: (id: string, search: string, after: string, signal?: AbortSignal) => query<{items: PageContext["path"]; next: string}>("page-parents", { id, search, after }, signal),
        favoriteList: (after = "", signal?: AbortSignal) => query<ShortcutPage>("favorite-list", { after }, signal),
        moveFavorite: (ref: Ref, beforeId = "", afterId = "") => mutate("favorite-move", { ...ref, beforeId, afterId }),
        trashList: (after = "", signal?: AbortSignal) =>
            query<{ items: TrashEntry[]; next: string }>("trash-list", { after }, signal),
        restoreTrash: (ref: Ref) => mutate("trash-restore", ref),
        purgeTrash: (ref: Ref) => mutate("trash-purge", ref),
        async trashEntry(entry: Ref & { kind: TreeKind }) {
            if (entry.kind === "page") {
                await clean(entry.id);
                if (transport.closeResource && !(await transport.closeResource(owner + ".editor", entry.id)))
                    throw Error("Page close cancelled");
            }
            await mutate("trash-entry", entry);
        },
        renamePage: async (ref: Ref, title: string) => {
            await clean(ref.id);
            await mutate("page-rename", { ...ref, title });
        },
        openGraph: async (id: string, recordId?: string) => {
            if (
                !(await transport.openResourceGraph?.(
                    pageResourceAddress(owner,id,recordId)
                ))
            )
                throw Error("Graph unavailable");
        },
        openBeside: async (id: string) => storage.invoke("record-page-beside", { resource: await editorResource(id) }),
        pageShortcuts: (kind: "favorite" | "recent" | "draft", signal?: AbortSignal) => query<PageShortcut[]>("page-shortcuts", { kind }, signal),
        setPageOptions: (id: string, options: PageOptions) => mutate("page-options", { id, ...options }),
        visitPage: (id: string) => mutate("page-visit", { id }),
        async duplicatePage(ref: Ref, title: string, cleanEditor = false) {
            // A clean editor already guards its own body; busy is reported as dirty
            // to other surfaces until the handoff is committed.
            if (!cleanEditor) await clean(ref.id);
            const newId = resourceID();
            await mutate("page-duplicate", { ...ref, newId, title });
            return newId;
        },
        checkpoint: (ref: Ref, title: string, content: RichDocument, previous: string, signal?: AbortSignal) =>
            write(ref, title, content, signal, true, previous),
        discardDraft: (ref: RecoveryRef) => mutate("draft-discard", ref),
        async recoverDraft(id: string, signal?: AbortSignal): Promise<RecoveryDraft | null> {
            const h = await query<RecoveryHeader | null>("draft-header", { id }, signal);
            if (!h) return null;
            if (h.id !== id || !validResourceID(h.token) || !Number.isSafeInteger(h.revision) || h.revision < 0 ||
                !Number.isSafeInteger(h.size) || h.size < 1 || h.size > maxDocumentBytes) throw Error("Invalid recovery header");
            const bytes = new Uint8Array(h.size);
            for (let offset = 0; offset < h.size; offset += readBytes) {
                signal?.throwIfAborted();
                const part = await query<RecoveryChunk>("draft-chunk", { id, token: h.token, offset }, signal);
                if (part.id !== id || part.token !== h.token || part.offset !== offset || part.size !== h.size) throw Error("Recovery draft changed");
                bytes.set(decode(part.data, Math.min(readBytes, h.size - offset)), offset);
            }
            return { id, token: h.token, revision: h.revision, title: h.title,
                content: parseDocument(new TextDecoder("utf-8", { fatal: true }).decode(bytes)) };
        },
        openExternal: (url: string, signal?: AbortSignal) => transport.openExternal?.(url, signal) ?? Promise.resolve(false),
        linkMetadata: (url: string, signal?: AbortSignal) => transport.linkMetadata?.(url, signal) ?? Promise.resolve(null),
        readResourceMedia: (uri: string, signal?: AbortSignal) => readResourceMedia(transport.integrations, uri, signal),
        previewResource: (uri: string, signal?: AbortSignal) => previewResource(transport.integrations, uri, signal),
        listPages: (search: string, after: string, signal?: AbortSignal) => query<{items: Summary[]; next: string}>("list", { search, after }, signal),
        pageHeader,
        moveBlock: (source: Ref, destination: Ref, blockId: string, placement?: import("./block-transfer").BlockPlacement) => mutate("block-move", { source, destination, blockId, placement }),
        tree: (parent = "", after = "", signal?: AbortSignal) => query<TreePage>("tree-list", { parent, after }, signal),
        treePath: (id: string, signal?: AbortSignal) => query<string[]>("tree-path", { id }, signal),
        async createTreeEntry(kind: TreeKind, parent: string, title: string, id = resourceID()) {
            await mutate("tree-create", { id, kind, parent, title });
            return id;
        },
        renameFolder: ({ id, revision }: Ref, title: string) => mutate("tree-rename", { id, revision, title }),
        moveTreeEntry: ({ id, revision }: Ref, parent: string, placement: {beforeId?: string; afterId?: string; neighborRevision?: number} = {}) => mutate("tree-move", { id, revision, parent, ...placement }),
        async open(id: string, focusTitle = false) {
            if(template) {if(!validResourceID(id))throw Error("Invalid template identity");return templateClient(transport).open(template.collectionId,id);}
            if (dialog) {
                const record = recordPageID(id);
                return openResourceReference(transport.integrations, {owner, type:record ? "record" : "document", id:record ?? id});
            }
            return focusTitle ? storage.invoke("open",{resource:await editorResource(id),anchor:"page-title"}) : open("open", await editorResource(id));
        },
        async openRecordPage(id: string, placement: RecordPagePlacement = "full", viewId?: string) {
            const resource = recordPageResource(id);
            const anchor = recordViewAnchor(viewId);
            if (dialog) {
                return openResourceReference(transport.integrations, { owner, type: "record", id }, undefined,
                    viewId ? { owner, type: "view", id: viewId } : undefined);
            }
            return storage.invoke(recordPageAction(placement), {resource, anchor});
        },
        async openBlock(documentId: string, blockId: string) {
            if (!validResourceID(documentId) || !validResourceID(blockId)) throw Error("Invalid block");
            if (!await transport.invoke({ id: owner + ".open", args: { resource: await editorResource(documentId), anchor: blockId } })) throw Error("Block unavailable");
        },
        create: () => open("open", "new:" + resourceID()),
        locateBlock: (id: string, signal?: AbortSignal) =>
            query<{ id: string; documentId: string; revision: number } | null>("block-location", { id }, signal),
        referenceProviders: (signal?: AbortSignal) => discoverResourceReferences(transport.integrations, signal),
        importFile: (provider: ReferenceProvider, kind: ResourceFileFilter, file: File, signal?: AbortSignal, progress?: (received: number) => void) =>
            importResourceFile(transport.integrations, provider, kind, file, signal, progress),
        findFiles: (provider: ReferenceProvider, kind: ResourceFileFilter, search: string, cursor: string, signal?: AbortSignal) =>
            searchResourceFiles(transport.integrations, provider, kind, search, cursor, signal),
        async findReferences(provider: ReferenceProvider, search: string, signal?: AbortSignal): Promise<ReferenceMatch[]> {
            const term = search.trim();
            if (!term || new TextEncoder().encode(term).length > 192) throw Error("Invalid search");
            if (provider.owner === owner) {
                const items = await query<{ id: string; name: string }[]>("reference-matches", { type: provider.type, search: term }, signal);
                return referenceMatches(owner, provider.type, items);
            }
            return searchResourceReferences(transport.integrations, provider, term, signal);
        },
        async openReference(uri: string, signal?: AbortSignal) {
            const ref = parseResourceRef(uri);
            if (!ref) throw Error("Invalid reference");
            if (dialog) {
                await openResourceReference(transport.integrations, ref, signal);
                return;
            }
            if (ref.owner === owner && ref.type === "document" && validResourceID(ref.id)) {
                const item = await storage.query<Header | null>("read-header", { id: ref.id }, signal);
                if (!item || item.id !== ref.id) throw Error("Document unavailable");
                signal?.throwIfAborted();
                await open("open", await editorResource(ref.id, signal));
                return;
            }
            if (ref.owner === owner && validResourceID(ref.id)) {
                if (ref.type === "block") {
                    const item = await query<{ id: string; documentId: string } | null>("block-location", { id: ref.id }, signal);
                    if (!item || item.id !== ref.id || !validResourceID(item.documentId)) throw Error("Block unavailable");
                    signal?.throwIfAborted();
                    if (!await transport.invoke({ id: owner + ".open", args: { resource: await editorResource(item.documentId, signal), anchor: ref.id } })) throw Error("Block unavailable");
                    return;
                }
                if (ref.type === "collection") {
                    const item = await query<Summary | null>("collection-get", { id: ref.id }, signal);
                    if (!item || item.id !== ref.id) throw Error("Collection unavailable");
                    signal?.throwIfAborted();
                    await open("collection-open", ref.id);
                    return;
                }
                if (ref.type === "record") {
                    const item = await query<{ id: string; collectionId: string } | null>("record-get", { id: ref.id }, signal);
                    if (!item || item.id !== ref.id || !validResourceID(item.collectionId)) throw Error("Record unavailable");
                    signal?.throwIfAborted();
                    await open("open", recordPageResource(ref.id));
                    return;
                }
            }
            await openResourceReference(transport.integrations, ref, signal);
        },
        async read(id: string, signal?: AbortSignal): Promise<Document | null> {
            const header = await pageHeader(id, signal);
            if (!header) return null;
            if (header.id !== id || !Number.isSafeInteger(header.revision) || header.revision < 1 ||
                !Number.isSafeInteger(header.size) || header.size < 1 || header.size > maxDocumentBytes) throw new Error("Invalid header");
            const bytes = new Uint8Array(header.size);
            for (let offset = 0; offset < header.size; offset += readBytes) {
                signal?.throwIfAborted();
                const part = await query<Chunk>("read-chunk", { id, revision: header.revision, offset }, signal);
                if (part.id !== id || part.revision !== header.revision || part.offset !== offset || part.size !== header.size) throw new Error("Document changed");
                bytes.set(decode(part.data, Math.min(readBytes, header.size - offset)), offset);
            }
            signal?.throwIfAborted();
            return { id, revision: header.revision, title: header.title, created: header.created, updated: header.updated,
                content: parseDocument(new TextDecoder("utf-8", { fatal: true }).decode(bytes)) };
        },
        async save(ref: Ref, title: string, content: RichDocument, signal?: AbortSignal): Promise<void> {
            await write(ref, title, content, signal);
        },
        remove: ({ id, revision }: Ref) => mutate("trash-entry", { id, revision, kind: "page" }),
    };
}
export type DocumentClient = ReturnType<typeof documentClient>;
