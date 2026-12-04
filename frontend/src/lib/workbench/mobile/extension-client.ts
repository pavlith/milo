import type { Reference } from "@milo-platform/workbench/actions/registry";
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

    const invoke = (reference: Reference, caller = owner) => runtime.actions.invoke(reference, caller, { signal });
    const contactMail = owner === "pavlith.mail" || owner === "pavlith.contact"
        ? nativeContactMail(server, owner, session, signal, invoke)
        : undefined;

    return {
        session,
        subscribeVisible: visible.subscribe,
        contactMail,
        invoke,
        async query<T>(id: string, input: Record<string, unknown>) {
            const payload = JSON.stringify({ id, input });
            const reply = await withSignal(signal, () => server.Call(owner, session, "data.query", payload));
            if (reply.error) throw new Error(reply.error.message);
            return JSON.parse(reply.json) as T;
        },
        async openSettings(id, section) {
            const payload = JSON.stringify({ id, args: section ? { section } : undefined });
            const reply = await withSignal(signal, () => server.Call(owner, session, "settings.open", payload));
            if (reply.error || signal.aborted ||
                !get(runtime.contributions.settingsPages).some((page) => page.id === id && page.owner === owner)) return false;
            openSettingsPage(id, section);
            return true;
        },
    };
}
