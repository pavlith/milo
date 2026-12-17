import { actionJSON, ownedClient, resourceID, type OwnedTransport } from "@milo-platform/plugin-ui/workspace";
import { contactRecipients } from "./contact-recipients.ts";

export const owner = "pavlith.mail";
export const settingsId = owner + ".settings";
export const inboxId = owner + ".inbox";
export const messageId = owner + ".message-editor";
export const composerId = owner + ".composer";
export const unifiedInboxId = "milo-unified-inbox";

export type { Locale } from "@milo-platform/plugin-ui/i18n";
export type Density = "compact" | "comfortable";

export type OAuthProvider = "google" | "microsoft";
export interface Account {
    id: string;
    address: string;
    host?: string;
    port?: number;
    username?: string;
    lastSync?: number;
    provider?: OAuthProvider;
    reconnectRequired?: boolean;
}

export interface Folder {
    id: string;
    accountId: string;
    address: string;
    name: string;
    role?: "inbox" | "sent" | "trash" | "archive" | "drafts" | "junk" | "unified";
    remote: boolean;
    unread?: number;
    delimiter?: string;
    subscribed?: boolean;
}

export interface Summary {
    ID: number;
    FolderID: string;
    Subject: string;
    From: string;
    ReceivedAt: number;
    Unread: boolean;
    Flagged?: boolean;
    Preview?: string;
    AccountAddress?: string;
}

export interface MessageParticipant {role:"from"|"replyTo"|"to"|"cc";email:string;name?:string;}
export interface ParticipantPage {items:MessageParticipant[];partial:boolean;}
export interface Message extends Summary {
    TextBody: string;
    HTMLBody?: string;
    BlockedImages?: number;
    InlineImages?: string[];
    DisabledLinks?: number;
    BodyPartial?: boolean;
    ReplyHeadersAvailable?: boolean;
}

export interface Draft {
    id: string; account: string; to: string; cc: string; bcc: string; subject: string; body: string;
    state: "draft" | "sending" | "sent" | "uncertain"; updated: number; version: number;
    response?: {mode: "reply" | "reply-all" | "forward"; sourceId:number; quotePartial:boolean; attachmentsOmitted:boolean};
    delivery?: {messageId:string; state:"sending"|"accepted"|"failed"|"uncertain"; startedAt:number; finishedAt?:number; code?:number};
}
export interface DraftAttachment { id:string; name:string; media:string; size:number; }
export interface ForwardAttachment { section:string; name:string; size:number; digest:string; }
export interface DraftAttachmentStatus { items:DraftAttachment[]; original:ForwardAttachment[]; pending:boolean; }
export const maxDraftFileBytes = 1024 * 1024;
const draftFileChunk = 4096;
export interface DiscoveredServer {host:string; port:number; username:string; mode:"tls"|"starttls"; source:"registry"|"ispdb"|"dns"; auth:"oauth2"|"password"|"unknown";}
export interface AccountDiscovery {domain:string;provider?:OAuthProvider;imap?:DiscoveredServer;smtp?:DiscoveredServer;}
export interface SMTPSettings { host: string; port: number; username: string; mode: "tls" | "starttls"; }
export { resourceID as newDraftId };
export function blankDraft(id: string, account = ""): Draft {
    return { id, account, to:"", cc:"", bcc:"", subject:"", body:"", state:"draft", updated:0, version:0 };
}
export function draftArgs(draft: Draft): Record<string,string> {
    const encoder = new TextEncoder();
    if (encoder.encode(draft.body).length > 5000 || [draft.to,draft.cc,draft.bcc,draft.subject].some(value=>encoder.encode(value).length>512)) throw new Error("draft limit");
    const {delivery: _receipt, response: _response, ...editable} = draft;
    return actionJSON(editable, "part");
}

export interface SyncFailure {
    folderId?: string;
    channel: "account" | "sync" | "idle";
    state: "blocked" | "retrying" | "polling";
    errorKey?: string;
    attempts: number;
    retryAt?: number;
}
export interface AccountSyncHealth {
    accountId: string;
    lastSuccess?: number;
    idleState: "polling" | "connected" | "retrying" | "blocked";
    failures?: SyncFailure[];
}

export interface Attachment {
    section: string; name: string; mediaType: string; encodedSize: number; digest?: string; size?: number;
}
export interface ThreadMember {
    ID: number;
    FolderID: string;
    FolderName: string;
    Subject: string;
    From: string;
    ReceivedAt: number;
    Unread: boolean;
}
export interface ThreadPage {
    Messages: ThreadMember[];
    Count: number;
    Unread: number;
    LastActivity: number;
    NextBeforeID: number;
    Partial: boolean;
}
export interface ContentStatus {
    remote: boolean; hydrated: boolean; partial: boolean; attachments: Attachment[];
}
type AttachmentCopy = { name: string; mediaType: string; bytes: Uint8Array<ArrayBuffer> };
type NativeAttachmentSave = (copy: AttachmentCopy, signal: AbortSignal) => Promise<void>;
type HostAttachmentSave = (source: string, resource: string, options: Record<string, unknown>, signal: AbortSignal) => Promise<boolean>;

export interface Status {
    id?: string;
    kind?: "add" | "update" | "password" | "sync" | "seen" | "favorite" | "move" | "smtp" | "send" | "hydrate" | "attachment" | "folder" | "oauth";
    state: "" | "running" | "done" | "failed" | "cancelled";
    accountId?: string;
    error?: string;
    errorKey?: string;
    revision: number;
    folderId?: string;
    background?: { accountId: string; folderId?: string; state: "running" | "done" | "failed" | "cancelled"; errorKey?: string };
    syncHealth?: AccountSyncHealth[];
}

export type Operation = NonNullable<Status["kind"]>;

interface Transport extends OwnedTransport {
    subscribeVisible?: (listener: (visible: boolean) => void) => () => void;
    openSettings: (id: string, section?: string) => Promise<boolean>;
}

export type MailClient = ReturnType<typeof mailClient>;

export function mailClient(transport: Transport, hostSave?: HostAttachmentSave, mobileSave?: NativeAttachmentSave) {
    const { query, invoke, open } = ownedClient(owner, transport);
    return {
        subscribeVisible: transport.subscribeVisible,
        discoverAccount: (address:string,signal?:AbortSignal) => query<AccountDiscovery>("account-discovery",{address},signal),
        oauthProviders: (signal?:AbortSignal) => query<OAuthProvider[]>("oauth-providers",{},signal),
        contactMail: transport.integrations && contactRecipients(transport.integrations),
        draft: (id: string) => query<Draft | null>("draft", {id}),
        drafts: (after = "", signal?: AbortSignal) => query<Draft[]>("drafts", { after }, signal),
        saveDraft: (draft: Draft) => invoke("draft-save", draftArgs(draft)),
        draftAttachments: (id:string, signal?:AbortSignal) => query<DraftAttachmentStatus>("draft-attachments",{id},signal),
        async importDraftFile(id:string,version:number,file:File,signal:AbortSignal) {
            if(file.size > maxDraftFileBytes) throw new RangeError("attachment size");
            const token=Array.from(crypto.getRandomValues(new Uint8Array(16)),b=>b.toString(16).padStart(2,"0")).join("");
            const step=(phase:string,fields:Record<string,unknown>={})=>invoke("draft-attachment-import",actionJSON({draftId:id,version,file:{phase,token,...fields}},"part"));
            try {
                signal.throwIfAborted();
                await step("begin",{kind:"file",name:file.name,mime:file.type||"application/octet-stream",size:file.size});
                for(let offset=0;offset<file.size;offset+=draftFileChunk){
                    signal.throwIfAborted();
                    const bytes=new Uint8Array(await file.slice(offset,offset+draftFileChunk).arrayBuffer());
                    signal.throwIfAborted();
                    await step("write",{offset,data:btoa(String.fromCharCode(...bytes))});
                }
                signal.throwIfAborted();
                await step("finish");
            } catch(error) {
                try { await step("cancel"); } catch { /* Recoverable pending stage remains visible. */ }
                throw error;
            }
        },
        editDraftAttachment: (id:string,version:number,operation:"remove"|"forward"|"discard-pending",fields:Record<string,string>={}) =>
            invoke("draft-attachment-edit",actionJSON({draftId:id,version,operation,...fields},"part")),
        async responseDraft(resource: string | undefined, mode: "reply" | "reply-all" | "forward") {
            const ref = messageQuery(resource);
            const draftId = resourceID();
            await invoke("draft-response", {folderId:ref.folderId,id:String(ref.id),draftId,mode});
            await open("open-draft",draftId);
        },
        smtpSettings: (account: string) => query<SMTPSettings | null>("smtp-settings", {account}),
        openDraft: (id: string) => open("open-draft", id),
        newDraft: () => open("open-draft", resourceID()),
        accounts: (after: string, imapOnly: boolean, signal?: AbortSignal) =>
            query<{ accounts: Account[]; next: string; available: boolean }>(imapOnly ? "imap-accounts" : "mailboxes", {
                after,
            }, signal),
        folders: (account: string, after = "", signal?: AbortSignal) =>
            query<{ folders: Folder[]; next: string }>("folders", { account, after, limit: 20 }, signal),
        folder: (id: string, signal?: AbortSignal) => query<Folder | null>("folder", { id }, signal),
        async messages(folderId: string, search: string, beforeId: number, unreadOnly = false, favoriteOnly = false, signal?: AbortSignal) {
            const page = await query<{ Messages: Summary[]; NextBeforeID: number }>("messages", {
                folderId,
                search,
                ...(unreadOnly ? { unreadOnly } : {}),
                ...(favoriteOnly ? { favoriteOnly } : {}),
                beforeId,
                limit: 20,
            }, signal);
            return { items: page.Messages, next: page.NextBeforeID };
        },
        message: (resource: string | undefined, signal?: AbortSignal) => query<Message>("message", messageQuery(resource), signal),
        participants: (resource:string|undefined,signal?:AbortSignal) => query<ParticipantPage>("participants",messageQuery(resource),signal),
        contentStatus: (resource: string | undefined, signal?: AbortSignal) => query<ContentStatus>("content-status", messageQuery(resource), signal),
        thread: (resource: string | undefined, beforeId = 0, signal?: AbortSignal) => query<ThreadPage>("thread", {...messageQuery(resource), beforeId}, signal),
        async inlineImage(resource: string | undefined, section: string, signal?: AbortSignal) {
            if (!validInlineSection(section)) throw new Error("invalid inline section");
            const reply = await query<{section: string; data: string} | null>("inline-image", {...messageQuery(resource), section}, signal);
            if (!reply || reply.section !== section || !validInlinePNG(reply.data)) return undefined;
            return reply.data;
        },
        canSaveAttachment: !!(hostSave || mobileSave),
        async saveAttachment(resource: string, item: Attachment, signal: AbortSignal) {
            if (!item.digest) throw new Error("attachment not prepared");
            const options = { section: item.section, digest: item.digest };
            if (hostSave) return hostSave(owner + ".attachment-file", resource, options, signal);
            if (!mobileSave) throw new Error("export unavailable");
            const request = { resource, options };
            const info = await query<{name:string; size:number; mime?:string}>("attachment-info", {...request, offset:0}, signal);
            if (!Number.isSafeInteger(info.size) || info.size < 0 || info.size > 8 * 1024 * 1024) throw new Error("attachment limit");
            const bytes = new Uint8Array(info.size);
            for (let offset=0; offset<bytes.length;) {
                signal.throwIfAborted();
                const block = await query<{data:string; next:number}>("attachment-read", {...request, offset}, signal);
                const chunk = Uint8Array.from(atob(block.data), c=>c.charCodeAt(0));
                if (!chunk.length || block.next !== offset+chunk.length || block.next > bytes.length) throw new Error("invalid attachment block");
                bytes.set(chunk,offset);
                offset=block.next;
            }
            signal.throwIfAborted();
            await mobileSave({name:info.name,mediaType:info.mime || "application/octet-stream",bytes},signal);
            return true;
        },
        status: () => query<Status>("imap-status"),
        density: () => query<Density>("density"),
        setDensity: (density: Density) => invoke("density-set", { density }),
        async start(kind: Operation, args: Record<string, string>) {
            const job = Array.from(crypto.getRandomValues(new Uint32Array(4)), (word) => word.toString(36)).join("-");
            await invoke(kind === "seen" ? "seen-set" : kind === "favorite" ? "favorite-set" : kind === "move" ? "move-message" : kind === "smtp" ? "smtp-save" : kind === "send" ? "draft-send" : kind === "hydrate" ? "content-hydrate" : kind === "attachment" ? "attachment-prepare" : kind === "folder" ? "folder-manage" : kind === "oauth" ? "oauth-connect" : "imap-" + kind, { ...args, job });
            return job;
        },
        cancel: (job: string) => invoke("imap-cancel", { job }),
        demo: () => invoke("demo"),
        openFolder: (id: string) => open("open", id),
        openMessage: ({ FolderID, ID }: Pick<Summary, "FolderID" | "ID">) =>
            open("open-message", JSON.stringify([FolderID, ID])),
        async settings(section?: string) {
            if (!(await transport.openSettings(settingsId, section))) throw new Error("settings unavailable");
        },
    };
}

function messageQuery(resource: string | undefined) {
    const ref: unknown = JSON.parse(resource ?? "null");
    if (
        !Array.isArray(ref) ||
        ref.length !== 2 ||
        typeof ref[0] !== "string" ||
        !ref[0] ||
        !Number.isSafeInteger(ref[1]) ||
        ref[1] < 1
    ) {
        throw new Error("invalid message reference");
    }
    return { folderId: ref[0], id: ref[1] };
}

// Only the backend's re-encoded PNG is eligible for a generated data URL.
export function validInlineSection(value: string) {
    return typeof value === "string" && value.length <= 80 && /^[1-9][0-9]{0,2}(?:\\.[1-9][0-9]{0,2}){0,15}$/.test(value);
}
export function validInlinePNG(value: string) {
    return typeof value === "string" && value.length <= 54616 && value.length % 4 === 0 && value.startsWith("iVBORw0KGgo") && /^[A-Za-z0-9+/]+={0,2}$/.test(value);
}
export function embedInlinePreviews(fragment: string, sections: string[], previews: Record<string, string>) {
    for (const section of sections.slice(0, 4)) {
        const data = previews[section];
        if (!validInlineSection(section) || !validInlinePNG(data)) continue;
        const marker = '<span data-mail-inline="' + section + '"></span>';
        fragment = fragment.replaceAll(marker, '<img alt="" src="data:image/png;base64,' + data + '">');
    }
    return fragment;
}
