import type { Reference } from "@milo-platform/workbench/actions/registry";
import type { nativePlugins } from "$lib/platform/plugins";
import { withSignal } from "../backend-catalog.ts";

type Server = Awaited<ReturnType<typeof nativePlugins.connect>>;
type Invoke = (action: Reference, owner: string) => Promise<boolean>;

// The trusted host supplies routes out of band from provider JSON. Only the
// return value and dispatch status cross the isolated frame boundary.
export async function resolveIntegration(server: Server, reply: unknown, signal: AbortSignal, invoke: Invoke) {
    const { value, route } = reply as {
        value: unknown;
        route?: { target: string; session: string; action: Reference };
    };
    if (!route) return { value };
    const { target, session, action } = route;
    const active = await withSignal(signal, () => server.Active(target)).catch(() => undefined);
    const opened = !signal.aborted && active?.session === session && active.manifest.id === target &&
        action.id.startsWith(target + ".") && await invoke(action, target);
    return { value, opened };
}
