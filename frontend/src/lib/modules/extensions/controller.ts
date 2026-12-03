import { focusActiveEditor } from "$lib/components/editor-area/focus";
import type { ContributionRegistry, PanelProps, RegisterContribution } from "$lib/contributions";
import type { EditorManager } from "$lib/editors/manager";
import type { EditorRendererProps } from "$lib/editors/registry";
import { nativeExtensions } from "$lib/platform/desktop/services";
import { Puzzle } from "@lucide/svelte";
import type { Component } from "svelte";
import { derived, get } from "svelte/store";
import type { Surface } from "../../../../../sdk/typescript/index";
import type { Activation } from "../../../../bindings/github.com/pavlith/milo/modules/extensions/models";
import type { Entry, Menu } from "../../../../bindings/github.com/pavlith/milo/sdk/go/protocol/models";
import { workbenchOwner } from "../action/ids";
import { validArguments, type Reference } from "../action/registry";
import { withSignal } from "../backend-catalog";
import { nativeCommandIcon } from "../command-icons";
import { settingsOpen, type SettingsNavigation } from "../settings/dialog";
import { registerExtensionEditorActions, validEditorResource } from "./editor-actions";
import ExtensionFrame from "./frame.svelte";
import Management from "./management.svelte";
import { connectExtensionSessions, type Installed } from "./sessions";

const actionID = "milo.extensions.manage";
const extensionOwner = "milo.extensions";
const api = nativeExtensions.connect;

function metadata({ id, title, order }: Entry) {
    return { id, title, order };
}

function addMenu(add: RegisterContribution, { kind, id, order, title, action, parent }: Menu) {
    const base = { id, order, label: title || undefined };
    if (kind === "section") add("menu", { ...base, kind, label: title }, {});
    else if (parent) {
        switch (kind) {
            case "item":
                if (action) add("menu", { ...base, kind, parent, action }, {});
                break;
            case "group":
                add("menu", { ...base, kind, parent }, {});
                break;
            case "submenu":
                add("menu", { ...base, kind, parent, label: title }, {});
                break;
            case "separator":
                add("menu", { id, order, kind, parent }, {});
                break;
        }
    }
}

export function connectExtensions(
    registry: ContributionRegistry,
    manager: EditorManager,
    navigation: SettingsNavigation,
    onUninstall: (owner: string) => void
) {
    const open = derived([settingsOpen, navigation.selectedCategory], ([open, category]) => open && category === "extensions");
    const installKey = "";
    const { entries, listError, busy, activate, deactivate, operate, release, currentState, refresh, signal, dispose } =
        connectExtensionSessions(apply, open);

    function apply({ manifest, session }: Activation): Installed {
        const owner = manifest.id;
        const c = manifest.contributes;
        let documentRequest: Promise<string> | undefined;
        function component<Props extends Record<string, unknown> = Record<string, never>>(
            kind: Surface["kind"],
            { id, title }: Entry,
            resource?: (props: Props) => string | undefined
        ): Component<Props> {
            return (anchor, props) =>
                ExtensionFrame(anchor, {
                    title,
                    surface: { kind, id, resource: resource?.(props) },
                    documentSource: () => (documentRequest ??= api().then((server) => server.Document(owner, session))),
                    call: async (method, params, signal) => {
                        const server = await api();
                        // Params are JSON data only. Go decodes the method-specific
                        // shape again and authorizes against this activation.
                        const payload = JSON.stringify(params ?? null);
                        if (payload.length > 16_384) throw new Error("Extension request too large");
                        const reply = await withSignal(signal, () => server.Call(owner, session, method, payload));
                        if (reply.error)
                            throw Object.assign(new Error(reply.error.message), { code: reply.error.code });
                        if (method === "settings.open") {
                            const { id } = JSON.parse(payload) as Reference;
                            if (signal.aborted || !get(registry.settingsPages).some((page) => page.id === id && page.owner === owner))
                                return false;
                            navigation.openCategory(id);
                            return true;
                        }
                        if (method === "action.invoke") {
                            const ref = JSON.parse(payload) as Reference;
                            if (!ref.args || validArguments(ref.args))
                                return registry.actions.invoke(ref, owner, { signal });
                            return false;
                        }
                        return JSON.parse(reply.json) as unknown;
                    },
                });
        }
        const dispose = registry.activate(owner, (add) => {
            for (const entry of c.activities ?? []) {
                add("activity", metadata(entry), { icon: nativeCommandIcon(entry.icon ?? "") });
            }
            for (const entry of c.views ?? []) {
                const runtime = { component: component("view", entry), icon: nativeCommandIcon(entry.icon ?? "") };
                if (entry.region === "primary" && entry.activity) {
                    add("view", { ...metadata(entry), region: "primary", activity: entry.activity }, runtime);
                } else {
                    add("view", { ...metadata(entry), region: "secondary" }, runtime);
                }
            }
            for (const entry of c.editors ?? []) {
                const definition = { ...metadata(entry), preview: false };
                const runtime = {
                    icon: nativeCommandIcon(entry.icon ?? ""),
                    load: async () => ({
                        default: component<Pick<EditorRendererProps, keyof EditorRendererProps>>(
                            "editor", entry, (props) => props.tab.resource
                        ),
                    }),
                };
                if (entry.resource) {
                    add("editor", { ...definition, kind: "resource" }, {
                        ...runtime,
                        describe: (resource) => validEditorResource(resource) ? { title: entry.title } : undefined,
                    });
                } else {
                    add("editor", { ...definition, kind: "singleton" }, runtime);
                }
            }
            registerExtensionEditorActions(add, { manifest, session }, async (input) => {
                if (!manager.open(input)) throw new Error("Extension editor unavailable");
                await focusActiveEditor(manager);
            });
            for (const entry of c.menus ?? []) addMenu(add, entry);
            for (const entry of c.headerActions ?? []) {
                add(
                    "headerAction",
                    { ...metadata(entry), action: { id: entry.action } },
                    { icon: nativeCommandIcon(entry.icon ?? "") }
                );
            }
            for (const entry of c.settingsPages ?? []) {
                add("settingsPage", { ...metadata(entry), extensionName: manifest.name }, {
                    icon: nativeCommandIcon(entry.icon ?? ""),
                    component: component<Record<string, never>>("settings", entry),
                });
            }
            for (const entry of c.panels ?? []) {
                add("panel", metadata(entry), {
                    icon: nativeCommandIcon(entry.icon ?? ""),
                    component: component<PanelProps>("panel", entry),
                });
            }
            for (const entry of c.statusItems ?? []) {
                add("statusItem", metadata(entry), {
                    component: component<Record<string, never>>("statusItem", entry),
                });
            }
        });
        return { token: session, dispose };
    }

    const controls: Component = (anchor) =>
        Management(anchor, {
            entries,
            listError,
            busy,
            installKey,
            activate,
            deactivate,
            install: (directory) => operate(installKey, async () => (await api()).Install(directory)),
            uninstall: (id) =>
                operate(id, async () => {
                    const state = currentState(id);
                    if (!state || state === "active" || state === "activating") return;
                    if (!(await release(id))) return;
                    await (await api()).Uninstall(id);
                    if (!signal.aborted) onUninstall(id);
                }),
        });
    const disposeControls = registry.activate(extensionOwner, (add) => {
        add(
            "action",
            { id: actionID, title: "extensions.title", delegates: [workbenchOwner] },
            {
                icon: Puzzle,
                available: ({ layer }) => layer !== "modal",
                run: () => navigation.openCategory("extensions"),
            }
        );
        add(
            "menu",
            {
                id: "milo.extensions.menu",
                kind: "item",
                parent: "milo.workbench.edit",
                action: actionID,
                order: 20,
            },
            {}
        );
    });
    navigation.management.set(controls);
    const stop = open.subscribe((visible) => {
        if (visible) void refresh();
    });

    return () => {
        stop();
        dispose();
        navigation.management.set(undefined);
        void disposeControls();
    };
}
