import { withSignal } from "$lib/modules/backend-catalog";
import { nativeContactMail } from "$lib/modules/extensions/contact-mail";
import { nativeExtensions } from "$lib/platform/extensions";
import type { getMobileContext } from "$lib/workbench/mobile/context";
import { get } from "svelte/store";
import { mailClient, owner } from "../shared/client";
import type { InboxView } from "../shared/inbox.svelte";

export interface MailView {
    account: string;
    folder: string;
    list?: InboxView;
}

type Context = ReturnType<typeof getMobileContext>;
const views = new WeakMap<Context["runtime"], { session: string; view: MailView }>();

export async function connectMail({ runtime, visible, openSettingsPage }: Context, signal: AbortSignal) {
    const server = await nativeExtensions.connect();
    const { session } = await withSignal(signal, () => server.Active(owner));
    let entry = views.get(runtime);
    if (!entry || entry.session !== session) {
        entry = { session, view: { account: "", folder: "" } };
        views.set(runtime, entry);
    }
    const client = mailClient({
        subscribeVisible: visible.subscribe,
        contactMail: nativeContactMail(server, owner, session, signal, (ref, target) => runtime.actions.invoke(ref, target, { signal })),
        async query<T>(id: string, input: Record<string, unknown>) {
            const reply = await withSignal(signal, () =>
                server.Call(owner, session, "data.query", JSON.stringify({ id, input }))
            );
            if (reply.error) throw new Error(reply.error.message);
            return JSON.parse(reply.json) as T;
        },
        invoke: (reference) => runtime.actions.invoke(reference, owner, { signal }),
        async openSettings(id, section) {
            const payload = JSON.stringify({ id, args: section ? { section } : undefined });
            const reply = await withSignal(signal, () => server.Call(owner, session, "settings.open", payload));
            if (
                reply.error ||
                signal.aborted ||
                !get(runtime.contributions.settingsPages).some((page) => page.id === id && page.owner === owner)
            )
                return false;
            openSettingsPage(id, section);
            return true;
        },
    });
    return { client, view: entry.view };
}
