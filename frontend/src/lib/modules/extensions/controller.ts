import { focusActiveEditor } from "$lib/components/editor-area/focus";
import type { ContributionRegistry, PanelProps, RegisterContribution } from "$lib/contributions";
import type { EditorManager } from "$lib/editors/manager";
import type { EditorRendererProps } from "$lib/editors/registry";
import { Box, FileText, Puzzle, Search, Terminal } from "@lucide/svelte";
import type { Component } from "svelte";
import { writable } from "svelte/store";
import type { Surface } from "../../../../../sdk/typescript/index";
import type { Entry, Menu } from "../../../../bindings/github.com/pavlith/milo/sdk/go/protocol/models";
import type { Activation, Package } from "../../../../bindings/milo.local/platform/modules/extensions/models";
import { workbenchOwner } from "../action/ids";
import { validArguments, type ActionIcon, type Reference } from "../action/registry";
import { withSignal } from "../backend-catalog";
import ExtensionFrame from "./frame.svelte";
import Management from "./management.svelte";

const actionID = "milo.extensions.manage";
const extensionOwner = "milo.extensions";
const icons: Readonly<Record<string, ActionIcon | undefined>> = {
    box: Box,
    file: FileText,
    terminal: Terminal,
    search: Search,
};
const api = () => import("../../../../bindings/milo.local/platform/modules/extensions/workbench");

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

interface Installed {
    token: string;
    dispose: () => Promise<boolean>;
}

export function connectExtensions(registry: ContributionRegistry, manager: EditorManager) {
    if (location.protocol !== "wails:") return;
    const entries = writable<readonly Package[]>([]);
    const open = writable(false);
    const listError = writable("");
    const active = new Map<string, Installed>();
    const busy = new Set<string>();
    const lifetime = new AbortController();
    let revision = 0;

    function apply({ manifest, session }: Activation): Installed {
        const owner = manifest.id;
        const c = manifest.contributes;
        let documentRequest: Promise<string> | undefined;
        function component<Props extends Record<string, unknown> = Record<string, never>>(
            kind: Surface["kind"],
            { id, title }: Entry
        ): Component<Props> {
            return (anchor) =>
                ExtensionFrame(anchor, {
                    title,
                    surface: { kind, id },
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
                add("activity", metadata(entry), { icon: icons[entry.icon ?? ""] });
            }
            for (const entry of c.views ?? []) {
                const runtime = { component: component("view", entry), icon: icons[entry.icon ?? ""] };
                if (entry.region === "primary" && entry.activity) {
                    add("view", { ...metadata(entry), region: "primary", activity: entry.activity }, runtime);
                } else {
                    add("view", { ...metadata(entry), region: "secondary" }, runtime);
                }
            }
            for (const entry of c.editors ?? []) {
                add(
                    "editor",
                    { ...metadata(entry), kind: "singleton", preview: false },
                    {
                        icon: icons[entry.icon ?? ""],
                        load: async () => ({ default: component<Pick<EditorRendererProps, keyof EditorRendererProps>>("editor", entry) }),
                    }
                );
            }
            for (const entry of c.actions ?? []) {
                const editor = entry.editor;
                if (!editor) continue; // Backend actions arrive through the native catalog.
                add("action", metadata(entry), {
                    icon: icons[entry.icon ?? ""],
                    available: ({ layer }) => layer !== "modal",
                    run: async (_args, signal) => {
                        const server = await api();
                        const result = await withSignal(signal, () =>
                            server.Call(owner, session, "surface.open", JSON.stringify({ id: editor }))
                        );
                        if (!result.error && !signal.aborted && manager.open({ editorTypeId: editor })) {
                            await focusActiveEditor(manager);
                        }
                    },
                });
            }
            for (const entry of c.menus ?? []) addMenu(add, entry);
            for (const entry of c.headerActions ?? []) {
                add(
                    "headerAction",
                    { ...metadata(entry), action: { id: entry.action } },
                    { icon: icons[entry.icon ?? ""] }
                );
            }
            for (const entry of c.panels ?? []) {
                add("panel", metadata(entry), {
                    icon: icons[entry.icon ?? ""],
                    component: component<PanelProps>("panel", entry),
                });
            }
            for (const entry of c.statusItems ?? []) {
                add("statusItem", metadata(entry), { component: component<Record<string, never>>("statusItem", entry) });
            }
        });
        return { token: session, dispose };
    }

    async function refresh() {
        const request = ++revision;
        try {
            const server = await api();
            const packages = (await server.List()) ?? [];
            if (request !== revision || lifetime.signal.aborted) return;
            listError.set("");
            entries.set(packages);
            for (const [id, session] of active) {
                if (busy.has(id) || packages.some((item) => item.id === id && item.state === "active")) continue;
                if ((await session.dispose()) && active.get(id) === session) active.delete(id);
            }
            for (const { id, state } of packages) {
                if (state !== "active" || busy.has(id) || active.has(id)) continue;
                busy.add(id);
                const activation = await server.Active(id).catch(() => undefined);
                let stopped = false;
                try {
                    if (activation && !lifetime.signal.aborted) active.set(id, apply(activation));
                } catch (error) {
                    if (activation) {
                        await server.Deactivate(id, activation.session);
                        stopped = true;
                    }
                    throw error;
                } finally {
                    busy.delete(id);
                    if (stopped) void refresh();
                }
            }
        } catch (error) {
            if (request === revision && !lifetime.signal.aborted) listError.set(String(error));
        }
    }

    async function activate(id: string) {
        busy.add(id);
        const server = await api();
        let lease: Activation | undefined;
        let installed: Installed | undefined;
        try {
            lease = await server.Prepare(id);
            lifetime.signal.throwIfAborted();
            installed = apply(lease);
            await server.Commit(id, lease.session);
            lifetime.signal.throwIfAborted();
            active.set(id, installed);
        } catch (error) {
            if (installed) await installed.dispose();
            if (lease) await server.Deactivate(id, lease.session);
            throw error;
        } finally {
            busy.delete(id);
            await refresh();
        }
    }

    async function deactivate(id: string) {
        busy.add(id);
        try {
            const session = active.get(id);
            if (session && !(await session.dispose())) return;
            const server = await api();
            const token = session?.token ?? (await server.Active(id)).session;
            await server.Deactivate(id, token);
            active.delete(id);
        } finally {
            busy.delete(id);
            await refresh();
        }
    }

    const controls: Component = (anchor) =>
        Management(anchor, {
            open,
            entries,
            listError,
            activate,
            deactivate,
            install: async (directory) => {
                await (await api()).Install(directory);
                await refresh();
            },
            uninstall: async (id) => {
                await (await api()).Uninstall(id);
                await refresh();
            },
        });
    const disposeControls = registry.activate(extensionOwner, (add) => {
        add(
            "action",
            { id: actionID, title: "extensions.title", delegates: [workbenchOwner] },
            {
                icon: Puzzle,
                available: ({ layer }) => layer !== "modal",
                run: () => {
                    open.set(true);
                    void refresh();
                },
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
        add(
            "view",
            { id: "milo.extensions.dialog", title: "extensions.title", region: "overlay" },
            {
                component: controls,
            }
        );
    });

    let off: (() => void) | undefined;
    void Promise.all([import("@wailsio/runtime"), import("../../../../bindings/events")])
        .then(([{ Events }, events]) => {
            if (lifetime.signal.aborted) return;
            off = Events.On(events.MiloExtensionsChanged, () => void refresh());
            void refresh();
        })
        .catch((error) => listError.set(String(error)));
    const poll = setInterval(() => {
        if (active.size) void refresh();
    }, 5000);
    return () => {
        lifetime.abort();
        clearInterval(poll);
        off?.();
        void disposeControls();
    };
}
