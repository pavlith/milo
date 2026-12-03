import { Events, Flags } from "@wailsio/runtime";
import { MiloCloseRequested } from "../../bindings/events";
import type { EditorManager } from "./editors/manager";

export function connectDesktop(
    manager: EditorManager,
    onReady: (customTitlebar: boolean) => void,
    beforeClose: () => void
): () => void {
    let disposed = false;
    let pending: number | undefined;
    let unsubscribe: (() => void) | undefined;
    const report = (error: unknown) => console.error("Could not connect the workbench to the desktop host", error);

    void import("../../bindings/github.com/pavlith/milo/app/host")
        .then(async ({ WorkbenchReady, ResolveWindowClose }) => {
            if (disposed) return;
            unsubscribe = Events.On(MiloCloseRequested, ({ data }) => {
                if (pending === data) return;
                pending = data;
                const resolve = (approved: boolean) => ResolveWindowClose(data, approved);
                void manager
                    .requestShutdown(() => {
                        beforeClose();
                        return resolve(true);
                    })
                    .then((approved) => (approved ? undefined : resolve(false)))
                    .catch(async (error: unknown) => {
                        report(error);
                        await resolve(false).catch(report);
                    })
                    .finally(() => {
                        if (pending === data) pending = undefined;
                    });
            });
            await WorkbenchReady();
            if (!disposed) onReady(Flags.GetFlag("milo.customTitlebar") === true);
        })
        .catch(report);

    return () => {
        disposed = true;
        unsubscribe?.();
    };
}
