import type { RegisterContribution } from "@milo-platform/workbench/contributions";
import type { EditorInput } from "@milo-platform/workbench/editors/model";
import { nativeExtensions } from "$lib/platform/extensions";
import type { Activation } from "../../../../bindings/github.com/pavlith/milo/services/plugins/models";
import { withSignal } from "../backend-catalog";
import { extensionText } from "./localization.ts";
import { nativeCommandIcon } from "../command-icons";

const encoder = new TextEncoder();
export const validEditorResource = (resource: string) => resource.length > 0 && encoder.encode(resource).length <= 512;

export function registerExtensionEditorActions(
    add: RegisterContribution,
    { manifest, session, dictionaries }: Activation,
    open: (input: EditorInput, beside: boolean) => void | Promise<void>
) {
    for (const { id, title, titleKey, order, icon, editor, editorPlacement, acceptsArguments } of manifest.contributes.actions ??
        []) {
        if (!editor) continue; // Backend actions arrive through the native catalog.
        add(
            "action",
            { id, title: extensionText(dictionaries, titleKey, title), order, listed: !acceptsArguments },
            {
                icon: icon ? nativeCommandIcon(icon) : undefined,
                available: ({ layer }) => layer !== "modal",
                validate: acceptsArguments ? (args) => Object.keys(args).length === 1 && !!args.resource : undefined,
                run: async (args, signal) => {
                    const resource = acceptsArguments ? args.resource : undefined;
                    const server = await nativeExtensions.connect();
                    const result = await withSignal(signal, () =>
                        server.Call(manifest.id, session, "surface.open", JSON.stringify({ id: editor, args }))
                    );
                    if (result.error) throw new Error(result.error.message);
                    if (!signal.aborted) await open({ editorTypeId: editor, resource }, editorPlacement === "beside");
                },
            }
        );
    }
}
