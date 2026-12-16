import { ownedClient, type OwnedTransport } from "@milo-platform/plugin-ui/workspace";

export const owner = "pavlith.contact";
export type CardDAVStatus = {
    account?: { endpoint: string; username: string };
    job?: string; operation?: "connect" | "sync" | "disconnect"; state: "idle" | "running" | "done" | "failed";
    error?: "keyring" | "remote"; total: number; added: number; updated: number; conflicts: number; missing: number;
};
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
export type View = { search: string; kind: "" | Kind; favorite: boolean; group: string; organization?: string; sort: "name" | "reverse" | "updated" };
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

const compose = { id: "mail.compose", version: 1 };

export function contactClient(bridge: OwnedTransport, dataChanged?: () => void) {
    const integrations = bridge.integrations;
    const { query, mutate: write, open, invoke } = ownedClient(owner, bridge);
    async function mutate(operation: string, value: object) {
        await write(operation, value);
        dataChanged?.();
    }
    const ref = ({ id, revision }: Ref) => ({ id, revision });
    return {
        cardDAV: (input: { command: "status" | "connect" | "sync" | "disconnect"; endpoint?: string; username?: string; password?: string }, signal?: AbortSignal) =>
            query<CardDAVStatus>("carddav", input, signal),
        vcardImport: (input: { command: "begin" | "write" | "preview" | "commit" | "cancel"; token: string; offset?: number; data?: string }, signal?: AbortSignal) =>
            query<{ count: number; next: number }>("vcard-import", input, signal),
        prepareVCard: (signal?: AbortSignal) => query<{ token: string; count: number }>("vcard-prepare", {}, signal),
        list: (view: View, after = "", signal?: AbortSignal) =>
            query<{ items: Summary[]; next: string }>("list", { ...view, after }, signal),
        get: (id: string, signal?: AbortSignal) => query<Contact | null>("get", { id }, signal),
        groups: (signal?: AbortSignal) => query<Group[]>("groups", {}, signal),
        duplicates: (id: string, signal?: AbortSignal) => query<Summary[]>("duplicates", { id }, signal),
        async saveDraft({ avatar: _avatar, ...contact }: Contact, image?: string) {
            let avatarToken: string | undefined;
            if (image !== undefined) {
                avatarToken = newID();
                await write("stage-avatar", { ...ref(contact), token: avatarToken, image });
            }
            await mutate("save", { ...contact, avatarToken });
        },
        save: ({ avatar: _avatar, ...contact }: Contact) => mutate("save", contact),
        avatar: (contact: Ref, image: string) => mutate("avatar", { ...ref(contact), image }),
        batch: (operation: BatchOperation, entries: Ref[], group?: string) =>
            mutate("batch", { operation, entries: entries.map(ref), group }),
        saveGroup: (group: Group) => mutate("group-save", group),
        deleteGroup: (group: Group) => mutate("group-delete", ref(group)),
        merge: (keep: Ref, remove: Ref) => mutate("merge", { keep: ref(keep), remove: ref(remove) }),
        browse: (resource = "all") => open("browse", resource),
        open: (resource: string) => open("open", resource),
        create: (kind: Kind) => dataChanged ? invoke(kind === "person" ? "new-contact" : "new-organization")
            : open("open", kind + ":" + newID()),
        edit: (kind: Kind, id: string) => open(kind === "person" ? "edit-contact" : "edit-organization", id),
        createGroup: () => invoke("new-group"),
        editGroup: (id: string) => open("edit-group", id),
        contactMail: integrations && {
            available: () => integrations.available(compose, "draft"),
            compose: (email: string) => integrations.open(compose, "draft", { email }),
        },
    };
}

export type ContactClient = ReturnType<typeof contactClient>;
export const sections = ["all", "favorites", "persons", "organizations", "groups"] as const;

export function validContactID(value: unknown): value is string {
    return typeof value === "string" && uuid.test(value);
}

export function sectionResource(value: unknown): value is string {
    return typeof value === "string" && (sections.some((section) => section === value) ||
        (value.startsWith("group:") && uuid.test(value.slice(6))));
}

export function contactTitle(name: string) {
    const text = name.replace(/[\u0000-\u001f\u007f]/g, " ").slice(0, 160).replace(/[\uD800-\uDBFF]$/u, "").trim();
    return { en: text, ru: text };
}

export function viewFor(resource: string): View {
    return {
        search: "", kind: resource === "persons" ? "person" : resource === "organizations" ? "organization" : "",
        favorite: resource === "favorites", group: resource.startsWith("group:") && uuid.test(resource.slice(6)) ? resource.slice(6) : "",
        sort: "name",
    };
}
