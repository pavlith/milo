import type { ContactMail } from "../../../sdk/typescript/contact-mail";
import type { ActionReference } from "../../../sdk/typescript/index";

export const owner = "pavlith.mail";
export const settingsId = owner + ".settings";
export const inboxId = owner + ".inbox";
export const messageId = owner + ".message-editor";
export const composerId = owner + ".composer";
export const unifiedInboxId = "milo-unified-inbox";

export type { Locale } from "../../../sdk/typescript/i18n";
export type Density = "compact" | "comfortable";

export interface Account {
    id: string;
    address: string;
    host?: string;
    port?: number;
    username?: string;
    lastSync?: number;
}

export interface Folder {
    id: string;
    accountId: string;
    address: string;
    name: string;
    role?: "inbox" | "sent" | "trash" | "archive" | "drafts" | "junk" | "unified";
    remote: boolean;
    unread?: number;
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

export interface Message extends Summary {
    TextBody: string;
}

export interface Draft {
    id: string; account: string; to: string; cc: string; bcc: string; subject: string; body: string;
    state: "draft" | "sending" | "sent" | "uncertain"; updated: number; version: number;
}
export interface SMTPSettings { host: string; port: number; username: string; mode: "tls" | "starttls"; }
export function newDraftId(): string { return Array.from(crypto.getRandomValues(new Uint32Array(4)), word=>word.toString(16).padStart(8,"0")).join(""); }
export function blankDraft(id: string, account = ""): Draft {
    return { id, account, to:"", cc:"", bcc:"", subject:"", body:"", state:"draft", updated:0, version:0 };
}
export function draftArgs(draft: Draft): Record<string,string> {
    const encoder = new TextEncoder();
    if (encoder.encode(draft.body).length > 5000 || [draft.to,draft.cc,draft.bcc,draft.subject].some(value=>encoder.encode(value).length>512)) throw new Error("draft limit");
    const result: Record<string,string> = {};
    let part = "", size = 0, index = 0;
    for (const char of JSON.stringify(draft)) {
        const length = encoder.encode(char).length;
        if (size + length > 512) { result["part" + index++] = part; part = ""; size = 0; }
        part += char; size += length;
    }
    if (part) result["part" + index++] = part;
    if (index > 16) throw new Error("draft limit");
    return result;
}

export interface Status {
    id?: string;
    kind?: "add" | "update" | "password" | "sync" | "seen" | "favorite" | "move" | "smtp" | "send";
    state: "" | "running" | "done" | "failed" | "cancelled";
    accountId?: string;
    error?: string;
    errorKey?: string;
    revision: number;
    folderId?: string;
}

export type Operation = NonNullable<Status["kind"]>;

interface Transport {
    contactMail?: ContactMail;
    subscribeVisible?: (listener: (visible: boolean) => void) => () => void;
    query: <T>(id: string, input: Record<string, unknown>) => Promise<T>;
    invoke: (reference: ActionReference) => Promise<boolean>;
    openSettings: (id: string, section?: string) => Promise<boolean>;
}

export type MailClient = ReturnType<typeof mailClient>;

export function mailClient(transport: Transport) {
    const query = <T>(method: string, input: Record<string, unknown> = {}) =>
        transport.query<T>(owner + "." + method, input);
    async function invoke(method: string, args?: Record<string, string>) {
        if (!(await transport.invoke({ id: owner + "." + method, args }))) throw new Error("action rejected");
    }
    return {
        subscribeVisible: transport.subscribeVisible,
        contactMail: transport.contactMail,
        draft: (id: string) => query<Draft | null>("draft", {id}),
        drafts: (after = "") => query<Draft[]>("drafts", {after}),
        saveDraft: (draft: Draft) => invoke("draft-save", draftArgs(draft)),
        smtpSettings: (account: string) => query<SMTPSettings | null>("smtp-settings", {account}),
        openDraft: (id: string) => invoke("open-draft", {resource:id}),
        newDraft: () => invoke("open-draft", {resource:newDraftId()}),
        accounts: (after: string, imapOnly: boolean) =>
            query<{ accounts: Account[]; next: string; available: boolean }>(imapOnly ? "imap-accounts" : "mailboxes", {
                after,
            }),
        folders: (account: string, after = "") =>
            query<{ folders: Folder[]; next: string }>("folders", { account, after, limit: 20 }),
        folder: (id: string) => query<Folder | null>("folder", { id }),
        async messages(folderId: string, search: string, beforeId: number, unreadOnly = false, favoriteOnly = false) {
            const page = await query<{ Messages: Summary[]; NextBeforeID: number }>("messages", {
                folderId,
                search,
                ...(unreadOnly ? { unreadOnly } : {}),
                ...(favoriteOnly ? { favoriteOnly } : {}),
                beforeId,
                limit: 20,
            });
            return { items: page.Messages, next: page.NextBeforeID };
        },
        message: (resource: string | undefined) => query<Message>("message", messageQuery(resource)),
        status: () => query<Status>("imap-status"),
        density: () => query<Density>("density"),
        setDensity: (density: Density) => invoke("density-set", { density }),
        async start(kind: Operation, args: Record<string, string>) {
            const job = Array.from(crypto.getRandomValues(new Uint32Array(4)), (word) => word.toString(36)).join("-");
            await invoke(kind === "seen" ? "seen-set" : kind === "favorite" ? "favorite-set" : kind === "move" ? "move-message" : kind === "smtp" ? "smtp-save" : kind === "send" ? "draft-send" : "imap-" + kind, { ...args, job });
            return job;
        },
        cancel: (job: string) => invoke("imap-cancel", { job }),
        demo: () => invoke("demo"),
        openFolder: (id: string) => invoke("open", { resource: id }),
        openMessage: ({ FolderID, ID }: Summary) =>
            invoke("open-message", { resource: JSON.stringify([FolderID, ID]) }),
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
