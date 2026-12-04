import type { Reference } from "@milo-platform/workbench/actions/registry";
import { BridgeError } from "@milo-platform/extension-ui";
import type { OwnedTransport } from "@milo-platform/extension-ui/workspace";
import type { ContactMail } from "@milo-platform/extension-ui/contact-mail";
import { get, type Readable } from "svelte/store";
import { withSignal } from "$lib/modules/backend-catalog";
import { nativeContactMail } from "$lib/modules/extensions/contact-mail";
import { nativeExtensions } from "$lib/platform/extensions";
import type { getMobileContext } from "./context";

export interface MobileExtensionConnection extends OwnedTransport {
    session: string;
    subscribeVisible: Readable<boolean>["subscribe"];
    contactMail?: ContactMail;
    openSettings: (id: string, section?: string) => Promise<boolean>;
}

export async function connectMobileExtension(
    { runtime, visible, openSettingsPage }: ReturnType<typeof getMobileContext>,
    owner: string,
    signal: AbortSignal
): Promise<MobileExtensionConnection> {
    const server = await nativeExtensions.connect();
    const { session } = await withSignal(signal, () => server.Active(owner));
    signal.throwIfAborted();

    const invoke = (reference: Reference, caller: string) => runtime.actions.invoke(reference, caller, { signal });
    async function call<T>(method: "data.query" | "action.invoke" | "settings.open", args: object, request = signal) {
        const reply = await withSignal(request, () => server.Call(owner, session, method, JSON.stringify(args)));
        request.throwIfAborted();
        if (reply.error) throw new BridgeError(reply.error.code, reply.error.message);
        return JSON.parse(reply.json) as T;
    }
    const contactMail = owner === "pavlith.mail" || owner === "pavlith.contact"
        ? nativeContactMail(server, owner, session, signal, invoke)
        : undefined;

    return {
        session,
        subscribeVisible: visible.subscribe,
        contactMail,
        async invoke(reference) {
            return await call<boolean>("action.invoke", reference) && invoke(reference, owner);
        },
        query<T>(id: string, input: Record<string, unknown>, request?: AbortSignal) {
            return call<T>("data.query", { id, input }, request ? AbortSignal.any([signal, request]) : signal);
        },
        async openSettings(id, section) {
            if (!await call<boolean>("settings.open", { id, args: section ? { section } : undefined }) || signal.aborted ||
                !get(runtime.contributions.settingsPages).some((page) => page.id === id && page.owner === owner)) return false;
            openSettingsPage(id, section);
            return true;
        },
    };
}
