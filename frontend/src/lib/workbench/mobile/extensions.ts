import type { ContributionComponent, MobileDestination, SettingsPageProps } from "@milo-platform/workbench/contributions";
import type { EditorRenderer } from "@milo-platform/workbench/editors/registry";
import { openObjectEditor } from "@milo-platform/workbench/editors/object-editor";
import { workbenchOwner } from "@milo-platform/workbench/actions/ids";
import { nativeCommandIcon } from "$lib/modules/command-icons";
import { registerExtensionEditorActions, validEditorResource } from "$lib/modules/extensions/editor-actions";
import { extensionName, extensionText } from "$lib/modules/extensions/localization";
import { connectExtensionSessions } from "$lib/modules/extensions/sessions";
import Puzzle from "@lucide/svelte/icons/puzzle";
import { writable, type Readable } from "svelte/store";
import type { WorkbenchRuntime } from "@milo-platform/workbench/shared/runtime";

export const extensionsId = "milo.extensions.mobile";
export const extensionsAction = "milo.extensions.manage";
const owner = "milo.extensions";

interface BundledUI {
    editors?: Readonly<Record<string, () => Promise<{ default: EditorRenderer }>>>;
    settingsPages?: Readonly<Record<string, NonNullable<ContributionComponent<SettingsPageProps>["load"]>>>;
    headerTargets?: Readonly<Record<string, string>>;
    destination: { order: number; icon: string; load: NonNullable<MobileDestination["load"]> };
}

const driveSurface = () => import("../../../../../plugins/drive/mobile/surface.svelte");
const taskSurface = () => import("../../../../../plugins/task/mobile/surface.svelte");

const bundledUI: Readonly<Record<string, BundledUI>> = {
    "pavlith.drive": {
        editors: {
            "pavlith.drive.browser": driveSurface,
        },
        destination: { order: 60, icon: "folder", load: driveSurface },
    },
    "pavlith.task": {
        editors: {
            "pavlith.task.editor": taskSurface,
        },
        destination: { order: 70, icon: "tasks", load: taskSurface },
    },
    "pavlith.contact": {
        editors: {
            "pavlith.contact.editor": () => import("../../../../../plugins/contact/mobile/editor.svelte"),
        },
        destination: {
            order: 50, icon: "users", load: () => import("../../../../../plugins/contact/mobile/destination.svelte"),
        },
    },
    "pavlith.mail": {
        settingsPages: {
            "pavlith.mail.settings": () => import("../../../../../plugins/mail/mobile/settings.svelte"),
        },
        editors: {
            "pavlith.mail.composer": () => import("../../../../../plugins/mail/mobile/composer.svelte"),
            "pavlith.mail.message-editor": () => import("../../../../../plugins/mail/mobile/message.svelte"),
        },
        destination: {
            order: 40, icon: "mail", load: () => import("../../../../../plugins/mail/mobile/inbox.svelte"),
        },
    },
    "example.hello": {
        editors: {
            "example.hello.editor": () => import("../../../../../examples/hello-world/mobile/hello.svelte"),
        },
        headerTargets: { "example.hello.task-header": "example.hello.editor" },
        destination: {
            order: 30, icon: "box", load: () => import("../../../../../examples/hello-world/mobile/destination.svelte"),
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
            const { manifest, session, dictionaries } = lease;
            const name = extensionName(lease);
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
                            title: extensionText(dictionaries, titleKey, title),
                            order,
                            extensionName: name,
                            description: extensionText(dictionaries, descriptionKey, description),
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
                        title: extensionText(dictionaries, titleKey, title),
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
                registerExtensionEditorActions(add, lease, (input) => {
                    if (!openObjectEditor(manager, manifest.id, input)) throw new Error("Extension editor unavailable");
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
                            title: extensionText(dictionaries, titleKey, title),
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
