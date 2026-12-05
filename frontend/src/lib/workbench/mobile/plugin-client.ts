import type { Reference } from "@milo-platform/workbench/actions/registry";
import { BridgeError } from "@milo-platform/plugin-ui";
import type { OwnedTransport } from "@milo-platform/plugin-ui/workspace";
import { pluginIntegrations } from "@milo-platform/plugin-ui/integrations";
import { get, type Readable } from "svelte/store";
import { withSignal } from "$lib/modules/backend-catalog";
import { resolveIntegration } from "$lib/modules/plugins/integrations";
import { nativePlugins } from "$lib/platform/plugins";
import type { getMobileContext } from "./context";

export interface MobilePluginConnection extends OwnedTransport {
    session: string;
    subscribeVisible: Readable<boolean>["subscribe"];
    openSettings: (id: string, section?: string) => Promise<boolean>;
}

export async function connectMobilePlugin(
    { runtime, visible, openSettingsPage }: ReturnType<typeof getMobileContext>,
    owner: string,
    signal: AbortSignal
): Promise<MobilePluginConnection> {
    const server = await nativePlugins.connect();
    const { session } = await withSignal(signal, () => server.Active(owner));
    signal.throwIfAborted();

    const invoke = (reference: Reference, caller: string, request = signal) => runtime.actions.invoke(reference, caller, { signal: request });
    async function call<T>(method: string, args: object, request = signal) {
        const reply = await withSignal(request, () => server.Call(owner, session, method, JSON.stringify(args)));
        request.throwIfAborted();
        if (reply.error) throw new BridgeError(reply.error.code, reply.error.message);
        return JSON.parse(reply.json) as T;
    }
    const integrations = pluginIntegrations(async <T>(method: string, params: object, request?: AbortSignal) => {
        const scope = request ? AbortSignal.any([signal, request]) : signal;
        const result = await call<T>(method, params, scope);
        return (method === "integration.call"
            ? await resolveIntegration(server, result, scope, (ref, target) => invoke(ref, target, scope))
            : result) as T;
    });

    return {
        session,
        subscribeVisible: visible.subscribe,
        integrations,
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
