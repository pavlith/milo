import type { Reference } from "@milo-platform/workbench/actions/registry";
import { BridgeError } from "@milo-platform/extension-ui";
import type { nativeExtensions } from "$lib/platform/extensions";
import { contactMail, type ContactMailRequest } from "@milo-platform/extension-ui/contact-mail";
import { withSignal } from "../backend-catalog";

type Server = Awaited<ReturnType<typeof nativeExtensions.connect>>;
type Invoke = (action: Reference, owner: string) => Promise<boolean>;

export async function resolveContactMail(
    server: Server, caller: string, operation: ContactMailRequest["operation"], result: unknown, signal: AbortSignal, invoke: Invoke
) {
    if (operation !== "open" && operation !== "add" && operation !== "compose") return result;
    const target = caller === "pavlith.mail" && operation !== "compose" ? "pavlith.contact"
        : caller === "pavlith.contact" && operation === "compose" ? "pavlith.mail" : undefined;
    const action = target === "pavlith.contact" ? "pavlith.contact.open" : "pavlith.mail.open-draft";
    if (!target || !result || typeof result !== "object") return false;
    const route = result as { target?: string; session?: string; action?: Reference };
    if (route.target !== target || !route.session || route.action?.id !== action) return false;
    const active = await withSignal(signal, () => server.Active(target));
    return !signal.aborted && active.session === route.session && invoke(route.action, target);
}

export function nativeContactMail(server: Server, caller: string, session: string, signal: AbortSignal, invoke: Invoke) {
    return contactMail(async (request) => {
        const reply = await withSignal(signal, () => server.Call(caller, session, "contact-mail", JSON.stringify(request)));
        if (reply.error) throw new BridgeError(reply.error.code, reply.error.message);
        return resolveContactMail(server, caller, request.operation, JSON.parse(reply.json), signal, invoke);
    });
}
