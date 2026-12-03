import type { ContributionComponent, RegisterContribution, SettingsPageProps } from "$lib/contributions";
import type { EditorRenderer } from "$lib/editors/registry";
import { workbenchOwner } from "$lib/modules/action/ids";
import { nativeCommandIcon } from "$lib/modules/command-icons";
import { registerExtensionEditorActions, validEditorResource } from "$lib/modules/extensions/editor-actions";
import { connectExtensionSessions } from "$lib/modules/extensions/sessions";
import Puzzle from "@lucide/svelte/icons/puzzle";
import { writable, type Readable } from "svelte/store";
import type { WorkbenchRuntime } from "../shared/runtime";

export const extensionsId = "milo.extensions.mobile";
export const extensionsAction = "milo.extensions.manage";
const owner = "milo.extensions";

export interface BundledUI {
    editors?: Readonly<Record<string, () => Promise<{ default: EditorRenderer }>>>;
    settingsPages?: Readonly<Record<string, NonNullable<ContributionComponent<SettingsPageProps>["load"]>>>;
    headerTargets?: Readonly<Record<string, string>>;
    registerDestinations?: (add: RegisterContribution) => void;
}

const bundledUI: Readonly<Record<string, BundledUI>> = {
    "pavlith.mail": {
        settingsPages: {
            "pavlith.mail.settings": () => import("../../../../../extensions/mail/mobile/settings.svelte"),
        },
        editors: {
            "pavlith.mail.message-editor": () => import("../../../../../extensions/mail/mobile/message.svelte"),
        },
        registerDestinations(add) {
            add(
                "mobileDestination",
                { id: "pavlith.mail.mobile", title: "mail.title", placement: "primary", order: 40 },
                {
                    icon: nativeCommandIcon("mail"),
                    load: () => import("../../../../../extensions/mail/mobile/inbox.svelte"),
                }
            );
        },
    },
    "example.hello": {
        editors: {
            "example.hello.editor": () => import("../../../../../extensions/examples/hello-world/mobile/hello.svelte"),
        },
        headerTargets: { "example.hello.task-header": "example.hello.editor" },
        registerDestinations(add) {
            add(
                "mobileDestination",
                { id: "example.hello.mobile", title: "Hello World", placement: "primary", order: 30 },
                {
                    icon: nativeCommandIcon("box"),
                    load: () => import("../../../../../extensions/examples/hello-world/mobile/destination.svelte"),
                }
            );
        },
    },
};

export function connectMobileExtensions(
    { contributions, manager, lifetime }: WorkbenchRuntime,
    openScreen: (id: string) => void,
    openResource: () => void,
    visible?: Readable<boolean>
) {
    const open = writable(false);
    const sessions = connectExtensionSessions(
        (lease) => {
            const { manifest, session } = lease;
            const ui = bundledUI[manifest.id];
            const dispose = contributions.activate(manifest.id, (add) => {
                ui?.registerDestinations?.(add);
                for (const { id, title, order, icon } of manifest.contributes.settingsPages ?? []) {
                    const load = ui?.settingsPages?.[id];
                    if (!load) throw new Error(`Missing bundled settings renderer: ${id}`);
                    add(
                        "settingsPage",
                        { id, title, order, extensionName: manifest.name },
                        {
                            load,
                            icon: nativeCommandIcon(icon ?? ""),
                        }
                    );
                }
                for (const { id, title, order, icon, resource } of manifest.contributes.editors ?? []) {
                    const load = ui?.editors?.[id];
                    if (!load) throw new Error(`Missing bundled editor: ${id}`);
                    const definition = { id, title, order, preview: false };
                    const runtime = { load, icon: icon ? nativeCommandIcon(icon) : undefined };
                    if (resource) {
                        add(
                            "editor",
                            { ...definition, kind: "resource" },
                            {
                                ...runtime,
                                describe: (ref) => (validEditorResource(ref) ? { title } : undefined),
                            }
                        );
                    } else {
                        add("editor", { ...definition, kind: "singleton" }, runtime);
                    }
                }
                registerExtensionEditorActions(add, lease, (input) => {
                    if (!manager.open(input)) throw new Error("Extension editor unavailable");
                    openResource();
                });
                for (const { id, title, action, order, icon } of manifest.contributes.headerActions ?? []) {
                    const mobileDestination = ui?.headerTargets?.[id];
                    if (!mobileDestination || !mobileDestination.startsWith(manifest.id + ".")) {
                        throw new Error(`Missing owned header target: ${id}`);
                    }
                    add(
                        "headerAction",
                        { id, title, action: { id: action }, order, mobileDestination },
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
            { id: extensionsId, title: "extensions.title", placement: "screen" },
            { icon: Puzzle, load: () => import("./screens/extensions.svelte") }
        );
        add(
            "action",
            { id: extensionsAction, title: "extensions.title", delegates: [workbenchOwner] },
            { icon: Puzzle, available: ({ layer }) => layer !== "modal", run: () => openScreen(extensionsId) }
        );
    });
    lifetime.add(sessions.dispose);
    return { ...sessions, open };
}
