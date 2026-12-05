import type { MobilePluginConnection } from "$lib/workbench/mobile/plugin-client";
import type { getMobileContext } from "$lib/workbench/mobile/context";
import type { InboxView } from "../shared/inbox.svelte";

export interface MailView {
    account: string;
    folder: string;
    list?: InboxView;
}

const views = new WeakMap<ReturnType<typeof getMobileContext>["runtime"], { session: string; view: MailView }>();

export function mailView(runtime: ReturnType<typeof getMobileContext>["runtime"], { session }: MobilePluginConnection) {
    let entry = views.get(runtime);
    if (!entry || entry.session !== session) {
        entry = { session, view: { account: "", folder: "" } };
        views.set(runtime, entry);
    }
    return entry.view;
}
