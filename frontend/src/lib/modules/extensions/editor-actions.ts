import type { RegisterContribution } from "$lib/contributions";
import { nativeExtensions } from "$lib/platform/extensions";
import type { Activation } from "../../../../bindings/github.com/pavlith/milo/modules/extensions/models";
import { withSignal } from "../backend-catalog";
import { nativeCommandIcon } from "../command-icons";

export function registerExtensionEditorActions(
    add: RegisterContribution,
    { manifest, session }: Activation,
    open: (id: string) => void | Promise<void>
) {
    for (const { id, title, order, icon, editor } of manifest.contributes.actions ?? []) {
        if (!editor) continue; // Backend actions arrive through the native catalog.
        add(
            "action",
            { id, title, order },
            {
                icon: icon ? nativeCommandIcon(icon) : undefined,
                available: ({ layer }) => layer !== "modal",
                run: async (_args, signal) => {
                    const server = await nativeExtensions.connect();
                    const result = await withSignal(signal, () =>
                        server.Call(manifest.id, session, "surface.open", JSON.stringify({ id: editor }))
                    );
                    if (result.error) throw new Error(result.error.message);
                    if (!signal.aborted) await open(editor);
                },
            }
        );
    }
}
