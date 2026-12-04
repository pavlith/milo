import type { ActionReference } from "../../../sdk/typescript/index";
import type { ContactMail } from "../../../sdk/typescript/contact-mail";

export const owner = "pavlith.contact";
export const channelKinds = ["email", "phone", "website", "social"] as const;
export type Channel = { kind: typeof channelKinds[number]; value: string };
export type Kind = "person" | "organization";
export type Ref = { id: string; revision: number };
export type Group = Ref & { name: string };
export type Contact = Ref & {
    kind: Kind; name: string; organization: string; jobTitle: string; address: string;
    birthday: string; notes: string; favorite: boolean; channels: Channel[]; groups: string[]; avatar?: string;
};
export type Summary = Ref & {
    name: string; kind: Kind; organization: string; jobTitle: string;
    email: string; phone: string; favorite: boolean;
};
export type View = { search: string; kind: "" | Kind; favorite: boolean; group: string; sort: "name" | "reverse" | "updated" };
export type BatchOperation = "delete" | "favorite" | "unfavorite" | "group" | "ungroup";

export function blank(id: string, kind: Kind): Contact {
    return { id, kind, revision: 0, name: "", organization: "", jobTitle: "", address: "", birthday: "",
        notes: "", favorite: false, channels: [], groups: [] };
}

export function newID() {
    const bytes = crypto.getRandomValues(new Uint8Array(16));
    bytes[6] = (bytes[6] & 15) | 64;
    bytes[8] = (bytes[8] & 63) | 128;
    const hex = Array.from(bytes, (byte) => byte.toString(16).padStart(2, "0")).join("");
    return [hex.slice(0, 8), hex.slice(8, 12), hex.slice(12, 16), hex.slice(16, 20), hex.slice(20)].join("-");
}

const uuid = /^[0-9a-f]{8}-(?:[0-9a-f]{4}-){3}[0-9a-f]{12}$/;
export function resourceContact(resource: string): { id: string; fresh?: Kind } | undefined {
    if (uuid.test(resource)) return { id: resource };
    const [kind, id] = resource.split(":");
    if (resource === kind + ":" + id && (kind === "person" || kind === "organization") && uuid.test(id))
        return { id, fresh: kind };
}

export function actionPayload(payload: unknown) {
    const text = JSON.stringify(payload);
    const encoder = new TextEncoder();
    const result: Record<string, string> = {};
    let block = "", bytes = 0, index = 0;
    for (const point of text) {
        const size = encoder.encode(point).length;
        if (bytes + size > 512) {
            result["p" + index++] = block;
            block = "";
            bytes = 0;
        }
        block += point;
        bytes += size;
    }
    if (index >= 16) throw new Error("Contact data exceeds the action limit");
    result["p" + index] = block;
    return result;
}

export type ContactTransport = {
    query: <T>(id: string, input: Record<string, unknown>) => Promise<T>;
    invoke: (reference: ActionReference) => Promise<boolean>;
    contactMail?: ContactMail;
};

export function contactClient(bridge: ContactTransport) {
    function query<T>(op: string, args: Record<string, unknown> = {}) {
        return bridge.query<T>(owner + "." + op, args);
    }
    async function perform(op: string, args: Record<string, string>) {
        if (!await bridge.invoke({ id: owner + "." + op, args })) throw new Error("Contact action unavailable");
    }
    const write = (op: string, value: unknown) => perform(op, actionPayload(value));
    const ref = ({ id, revision }: Ref) => ({ id, revision });
    return {
        list: (view: View, after = "") => query<{ items: Summary[]; next: string }>("list", { ...view, after }),
        get: (id: string) => query<Contact | null>("get", { id }),
        groups: () => query<Group[]>("groups"),
        duplicates: (id: string) => query<Summary[]>("duplicates", { id }),
        save: ({ avatar: _avatar, ...contact }: Contact) => write("save", contact),
        avatar: (contact: Ref, image: string) => write("avatar", { ...ref(contact), image }),
        batch: (operation: BatchOperation, entries: Ref[], group?: string) =>
            write("batch", { operation, entries: entries.map(ref), group }),
        saveGroup: (group: Group) => write("group-save", group),
        deleteGroup: (group: Group) => write("group-delete", ref(group)),
        merge: (keep: Ref, remove: Ref) => write("merge", { keep: ref(keep), remove: ref(remove) }),
        browse: (resource = "all") => perform("browse", { resource }),
        open: (resource: string) => perform("open", { resource }),
        create: (kind: Kind) => perform("open", { resource: kind + ":" + newID() }),
        contactMail: bridge.contactMail,
    };
}

export type ContactClient = ReturnType<typeof contactClient>;
export const sections = ["all", "favorites", "persons", "organizations", "groups"] as const;
export function viewFor(resource: string): View {
    return {
        search: "", kind: resource === "persons" ? "person" : resource === "organizations" ? "organization" : "",
        favorite: resource === "favorites", group: resource.startsWith("group:") && uuid.test(resource.slice(6)) ? resource.slice(6) : "",
        sort: "name",
    };
}
