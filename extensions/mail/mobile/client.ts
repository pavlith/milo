import { withSignal } from "$lib/modules/backend-catalog";
import { nativeExtensions } from "$lib/platform/extensions";

export const owner = "pavlith.mail";

export async function connectMail(signal: AbortSignal) {
    const server = await nativeExtensions.connect();
    const { session } = await withSignal(signal, () => server.Active(owner));
    return async function query<T>(id: string, input: Record<string, unknown>): Promise<T> {
        const reply = await withSignal(signal, () =>
            server.Call(owner, session, "data.query", JSON.stringify({ id, input }))
        );
        if (reply.error) throw new Error(reply.error.message);
        return JSON.parse(reply.json) as T;
    };
}
