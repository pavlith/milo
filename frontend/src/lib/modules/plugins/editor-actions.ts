import type { RegisterContribution } from "@milo-platform/workbench/contributions";
import type { EditorInput } from "@milo-platform/workbench/editors/model";
import { nativePlugins } from "$lib/platform/plugins";
import type { Activation } from "../../../../bindings/github.com/pavlith/milo/services/plugins/models";
import { withSignal } from "../backend-catalog";
import { pluginText } from "./localization.ts";
import { nativeCommandIcon } from "../command-icons";

const encoder = new TextEncoder();
export const validEditorResource = (resource: string) => resource.length > 0 && encoder.encode(resource).length <= 512;

export function registerPluginEditorActions(
    add: RegisterContribution,
    { manifest, session, dictionaries }: Activation,
    open: (input: EditorInput, beside: boolean, activity?: string) => void | Promise<void>,
    openDialog?: (id: string, resource?: string) => boolean
) {
    for (const { id, title, titleKey, order, icon, editor, dialog, activity, editorPlacement, acceptsArguments } of manifest.contributes.actions ??
        []) {
        const surface = editor || (openDialog && dialog);
        if (!surface) continue; // Backend actions arrive through the native catalog.
        add(
            "action",
            { id, title: pluginText(dictionaries, titleKey, title), order, listed: !acceptsArguments, dialogHandoff: !!editor },
            {
                icon: icon ? nativeCommandIcon(icon) : undefined,
                available: ({ layer }) => layer !== "modal",
                validate: acceptsArguments ? (args) => Object.keys(args).length === 1 && !!args.resource : undefined,
                run: async (args, signal) => {
                    const resource = acceptsArguments ? args.resource : undefined;
                    const server = await nativePlugins.connect();
                    const result = await withSignal(signal, () =>
                        server.Call(manifest.id, session, "surface.open", JSON.stringify({ id: surface, args }))
                    );
                    if (result.error) throw new Error(result.error.message);
                    if (signal.aborted) return;
                    if (editor) await open({ editorTypeId: editor, resource }, editorPlacement === "beside", activity || undefined);
                    else if (!openDialog?.(surface, resource)) throw new Error("Plugin dialog unavailable");
                },
            }
        );
    }
}
