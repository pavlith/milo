import type { ContributionComponent, MobileDestination, SettingsPageProps } from "@milo-platform/workbench/contributions";
import type { EditorRenderer } from "@milo-platform/workbench/editors/registry";
import { openObjectEditor } from "@milo-platform/workbench/editors/object-editor";
import { workbenchOwner } from "@milo-platform/workbench/actions/ids";
import { nativeCommandIcon } from "$lib/modules/command-icons";
import { registerPluginEditorActions, validEditorResource } from "$lib/modules/plugins/editor-actions";
import { pluginName, pluginText } from "$lib/modules/plugins/localization";
import { connectPluginSessions } from "$lib/modules/plugins/sessions";
import Puzzle from "@lucide/svelte/icons/puzzle";
import { writable, type Readable } from "svelte/store";
import type { WorkbenchRuntime } from "@milo-platform/workbench/shared/runtime";

export const pluginsId = "milo.plugins.mobile";
export const pluginsAction = "milo.plugins.manage";
const owner = "milo.plugins";

export interface BundledUI {
    editors?: Readonly<Record<string, () => Promise<{ default: EditorRenderer }>>>;
    settingsPages?: Readonly<Record<string, NonNullable<ContributionComponent<SettingsPageProps>["load"]>>>;
    headerTargets?: Readonly<Record<string, string>>;
    destination: { order: number; icon: string; load: NonNullable<MobileDestination["load"]> };
}

export function connectMobilePlugins(
    { contributions, manager, lifetime }: WorkbenchRuntime,
    bundledUI: Readonly<Record<string, BundledUI>>,
    openScreen: (id: string) => void,
    openResource: () => void,
    visible?: Readable<boolean>
) {
    const open = writable(false);
    const sessions = connectPluginSessions(
        (lease) => {
            const { manifest, session, dictionaries } = lease;
            const name = pluginName(lease);
            const ui = bundledUI[manifest.id];
            const dispose = contributions.activate(manifest.id, (add) => {
                if (ui) {
                    const { order, icon, load } = ui.destination;
                    add(
                        "mobileDestination",
                        { id: manifest.id + ".mobile", title: name, placement: "primary", order },
                        { icon: nativeCommandIcon(icon), load }
                    );
                }
                for (const { id, title, titleKey, description, descriptionKey, order, icon } of
                    manifest.contributes.settingsPages ?? []) {
                    const load = ui?.settingsPages?.[id];
                    if (!load) throw new Error(`Missing bundled settings renderer: ${id}`);
                    add(
                        "settingsPage",
                        {
                            id,
                            title: pluginText(dictionaries, titleKey, title),
                            order,
                            pluginName: name,
                            description: pluginText(dictionaries, descriptionKey, description),
                        },
                        {
                            load,
                            icon: nativeCommandIcon(icon ?? ""),
                        }
                    );
                }
                for (const { id, title, titleKey, order, icon, resource } of manifest.contributes.editors ?? []) {
                    const load = ui?.editors?.[id];
                    if (!load) throw new Error(`Missing bundled editor: ${id}`);
                    const definition = {
                        id,
                        title: pluginText(dictionaries, titleKey, title),
                        order,
                        preview: false,
                    };
                    const runtime = { load, icon: icon ? nativeCommandIcon(icon) : undefined };
                    if (resource) {
                        add(
                            "editor",
                            { ...definition, kind: "resource" },
                            {
                                ...runtime,
                                describe: (ref) => (validEditorResource(ref) ? { title: definition.title } : undefined),
                            }
                        );
                    } else {
                        add("editor", { ...definition, kind: "singleton" }, runtime);
                    }
                }
                registerPluginEditorActions(add, lease, (input) => {
                    if (!openObjectEditor(manager, manifest.id, input)) throw new Error("Plugin editor unavailable");
                    openResource();
                });
                for (const { id, title, titleKey, action, order, icon } of manifest.contributes.headerActions ?? []) {
                    const mobileDestination = ui?.headerTargets?.[id];
                    if (!mobileDestination || !mobileDestination.startsWith(manifest.id + ".")) {
                        throw new Error(`Missing owned header target: ${id}`);
                    }
                    add(
                        "headerAction",
                        {
                            id,
                            title: pluginText(dictionaries, titleKey, title),
                            action: { id: action },
                            order,
                            mobileDestination,
                        },
                        { icon: icon ? nativeCommandIcon(icon) : undefined }
                    );
                }
            });
            return { token: session, dispose };
        },
        open,
        { visible, mountAfterCommit: true }
    );

    contributions.activate(owner, (add) => {
        add(
            "mobileDestination",
            { id: pluginsId, title: "plugins.title", placement: "screen" },
            { icon: Puzzle, load: () => import("./screens/plugins.svelte") }
        );
        add(
            "action",
            { id: pluginsAction, title: "plugins.title", delegates: [workbenchOwner] },
            { icon: Puzzle, available: ({ layer }) => layer !== "modal", run: () => openScreen(pluginsId) }
        );
    });
    lifetime.add(sessions.dispose);
    return { ...sessions, open };
}
