import { focusActiveEditor } from "$lib/components/editor-area/focus";
import { dialogFocus } from "$lib/components/ui/dialog/dialog-focus";
import type { ContributionRegistry, PanelProps, RegisterContribution } from "$lib/contributions";
import type { EditorManager } from "$lib/editors/manager";
import type { EditorRendererProps } from "$lib/editors/registry";
import { Box, FileText, Puzzle, Search, Terminal } from "@lucide/svelte";
import { Events } from "@wailsio/runtime";
import type { Component } from "svelte";
import { SvelteSet } from "svelte/reactivity";
import { get, writable, type Writable } from "svelte/store";
import type { Surface } from "../../../../../sdk/typescript/index";
import { MiloExtensionsChanged } from "../../../../bindings/events";
import type { Activation, Package } from "../../../../bindings/github.com/pavlith/milo/modules/extensions/models";
import type { Entry, Menu } from "../../../../bindings/github.com/pavlith/milo/sdk/go/protocol/models";
import { workbenchOwner } from "../action/ids";
import { validArguments, type ActionIcon, type Reference } from "../action/registry";
import { withSignal } from "../backend-catalog";
import { runGuarded } from "../operation-guard";
import { extensionPollInterval, extensionRefresh } from "./catalog";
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
const api = () => import("../../../../bindings/github.com/pavlith/milo/modules/extensions/workbench");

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

export function connectExtensions(
    registry: ContributionRegistry,
    manager: EditorManager,
    open: Writable<boolean>,
    onUninstall: (owner: string) => void
) {
    const entries = writable<readonly Package[] | undefined>(undefined);
    const focus = dialogFocus("[data-command-center]");
    const listError = writable("");
    const active = new Map<string, Installed>();
    const busy = new SvelteSet<string>();
    const installKey = "";
    const lifetime = new AbortController();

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
                        load: async () => ({
                            default: component<Pick<EditorRendererProps, keyof EditorRendererProps>>("editor", entry),
                        }),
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
                add("statusItem", metadata(entry), {
                    component: component<Record<string, never>>("statusItem", entry),
                });
            }
        });
        return { token: session, dispose };
    }

    let catalogKey: string | undefined;
    let liveCatalog = false;
    let poll: ReturnType<typeof setTimeout> | undefined;
    let pollDelay = 0;

    const refreshCatalog = extensionRefresh(
        async () => {
            const server = await api();
            return { server, packages: (await server.List()) ?? [] };
        },
        async ({ server, packages }, current) => {
            listError.set("");
            const key = JSON.stringify(packages);
            if (catalogKey !== key) {
                catalogKey = key;
                entries.set(packages);
            }
            liveCatalog = packages.some(({ state }) => state === "active" || state === "activating");
            const live = new Set(packages.filter(({ state }) => state === "active").map(({ id }) => id));
            for (const [id, session] of active) {
                if (!current()) return;
                if (live.has(id)) continue;
                await runGuarded(busy, [id], async () => {
                    if (await session.dispose()) active.delete(id);
                });
            }
            for (const id of live) {
                if (!current()) return;
                if (active.has(id)) continue;
                await runGuarded(busy, [id], async () => {
                    const activation = await server.Active(id).catch(() => undefined);
                    if (!activation || !current()) return;
                    try {
                        active.set(id, apply(activation));
                    } catch (error) {
                        await server.Deactivate(id, activation.session);
                        // The backend event schedules reconciliation on rollback.
                        throw error;
                    }
                });
            }
        },
        (error) => listError.set(String(error)),
        lifetime.signal
    );

    function schedulePoll() {
        if (lifetime.signal.aborted) return;
        const delay = extensionPollInterval(get(open), liveCatalog || active.size > 0, !!get(listError));
        if (poll !== undefined && pollDelay === delay) return;
        clearTimeout(poll);
        poll = undefined;
        if (!delay) return;
        pollDelay = delay;
        poll = setTimeout(() => {
            poll = undefined;
            void refresh();
        }, delay);
    }

    async function refresh(invalidate = false) {
        await refreshCatalog(invalidate);
        schedulePoll();
    }

    const currentState = (id: string) => get(entries)?.find((item) => item.id === id)?.state;

    async function operate(key: string, run: () => Promise<void>) {
        if (lifetime.signal.aborted || busy.has(key)) return;
        try {
            await runGuarded(busy, [key], async () => {
                try {
                    await run();
                } finally {
                    await refresh(true);
                }
            });
        } finally {
            // Reconcile changes that arrived while this owner was locked.
            if ((currentState(key) === "active") !== active.has(key)) void refresh();
        }
    }

    async function release(id: string) {
        const session = active.get(id);
        if (!session) return true;
        if (!(await session.dispose())) return false;
        active.delete(id);
        return true;
    }

    function activate(id: string) {
        return operate(id, async () => {
            const state = currentState(id);
            if (state !== "disabled" && state !== "failed") return;
            const server = await api();
            if (!(await release(id))) return;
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
                try {
                    if (installed) await installed.dispose();
                } finally {
                    if (lease) await server.Deactivate(id, lease.session);
                }
                throw error;
            }
        });
    }

    function deactivate(id: string) {
        return operate(id, async () => {
            if (currentState(id) !== "active") return;
            const token = active.get(id)?.token;
            if (!(await release(id))) return;
            const server = await api();
            await server.Deactivate(id, token ?? (await server.Active(id)).session);
        });
    }

    const controls: Component = (anchor) =>
        Management(anchor, {
            open,
            restoreFocus: focus.restore,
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
                    onUninstall(id);
                }),
        });
    const disposeControls = registry.activate(extensionOwner, (add) => {
        add(
            "action",
            { id: actionID, title: "extensions.title", delegates: [workbenchOwner] },
            {
                icon: Puzzle,
                available: ({ layer }) => layer !== "modal",
                run: () => {
                    focus.capture();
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

    const off = Events.On(MiloExtensionsChanged, () => void refresh(true));
    const offVisibility = open.subscribe(schedulePoll);
    void refresh();
    return () => {
        lifetime.abort();
        offVisibility();
        clearTimeout(poll);
        open.set(false);
        off();
        void disposeControls();
    };
}
