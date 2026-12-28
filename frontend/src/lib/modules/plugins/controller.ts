import { resourceTabStatus, ownedGraphAddress } from "./resource-state";
import { graphNavigation } from "../graph/navigation";
import type { PreferenceStorage } from "$lib/platform/types";
import { pluginViewPreferences } from "./view-preferences";
import { pluginColumnPreferences } from "./column-preferences";
import { focusActiveEditor } from "@pavlith/ide/desktop/components/editor-area/focus";
import type { ContributionRegistry, DialogProps, PanelProps, RegisterContribution, SettingsPageProps, SidebarAction } from "@pavlith/ide/runtime/contributions";
import type { EditorManager } from "@pavlith/ide/runtime/editors/manager";
import { openObjectEditor } from "@pavlith/ide/runtime/editors/object-editor";
import { activeTab, type EditorTab } from "@pavlith/ide/runtime/editors/model";
import type { EditorRendererProps } from "@pavlith/ide/runtime/editors/registry";
import { nativePlugins } from "$lib/platform/desktop/services";
import { Puzzle } from "@lucide/svelte";
import type { Component } from "svelte";
import { derived, get, writable } from "svelte/store";
import { language, type LocalizedText } from "$lib/i18n";
import type { ActiveResource, Surface } from "@milo-platform/plugin-ui";
import { resourceID } from "@milo-platform/plugin-ui/workspace";
import type { Activation } from "../../../../bindings/github.com/pavlith/milo/services/plugins/models";
import type { Entry, Menu, SidebarAction as ManifestSidebarAction } from "../../../../bindings/github.com/pavlith/milo/sdk/go/protocol/models";
import { workbenchOwner } from "@pavlith/ide/runtime/actions/ids";
import { validArguments, type Reference } from "@pavlith/ide/runtime/actions/registry";
import { withSignal } from "../backend-catalog";
import { nativeCommandIcon } from "../command-icons";
import { settingsOpen, type SettingsNavigation } from "../settings/dialog";
import { registerPluginEditorActions, validEditorResource } from "./editor-actions";
import { createEditorAnchors } from "./editor-anchors";
import { pluginName, pluginText } from "./localization";
import PluginFrame from "./frame.svelte";
import { createViewRefresh } from "@pavlith/ide/runtime/shared/view-refresh";
import { resolveIntegration } from "./integrations";
import { createDocumentLoader, scheduleDocumentPreload } from "./document-loader";
import Management from "./management.svelte";
import { connectPluginSessions, type Installed } from "./sessions";

const actionID = "milo.plugins.manage";
const pluginOwner = "milo.plugins";
const api = nativePlugins.connect;

function sidebarAction(
    item: ManifestSidebarAction, titleOf: (entry: Entry) => LocalizedText
): SidebarAction {
    const { id, action, placement, visibility, icon, order, args, destructive } = item;
    const reference = { id: action, args: args ? { ...args } as Reference["args"] : undefined };
    const resource = reference.args?.resource;
    return {
        id,
        action: reference,
        resolveAction: placement === "create" && resource?.endsWith("{newId}")
            ? () => ({ id: action, args: { ...reference.args, resource: resource.replace(/\{newId\}$/, resourceID()) } })
            : undefined,
        title: item.title || item.titleKey ? titleOf(item) : undefined,
        placement: placement as SidebarAction["placement"],
        visibility: visibility as SidebarAction["visibility"],
        icon: icon ? nativeCommandIcon(icon) : undefined,
        order,
        destructive,
    };
}

function addMenu(
    add: RegisterContribution,
    { kind, id, order, action, parent }: Menu,
    title: LocalizedText,
    hasLabel: boolean
) {
    const base = { id, order, label: hasLabel ? title : undefined };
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

export function connectPlugins(
    registry: ContributionRegistry,
    manager: EditorManager,
    navigation: SettingsNavigation,
    preferences: PreferenceStorage,
    onUninstall: (owner: string) => void,
    revealActivity: (id: string) => void
) {
    const open = derived(
        [settingsOpen, navigation.selectedCategory],
        ([open, category]) => open && category === "plugins"
    );
    const installKey = "";
    const { entries, listError, busy, activate, deactivate, operate, release, currentState, refresh, signal, dispose } =
        connectPluginSessions(apply, open, { mountAfterCommit: true });

    function apply({ manifest, session, dictionaries }: Activation): Installed {
        const owner = manifest.id;
        const columnPreferences = pluginColumnPreferences(preferences, owner);
        const c = manifest.contributes;
        const inspectorId = owner + ".inspector";
        const titleOf = ({ title, titleKey }: Entry) => pluginText(dictionaries, titleKey, title);
        const metadata = (entry: Entry) => ({ id: entry.id, title: titleOf(entry), order: entry.order });
        const documentSource = createDocumentLoader(() => api().then((server) => server.Document(owner, session)));
        const preloadLifetime = new AbortController();
        const viewStates = pluginViewPreferences(preferences, owner);
        const viewRefreshers = new Map<string, () => void>();
        const evictionPreparations = new Map<string, Set<(signal: AbortSignal) => Promise<boolean>>>();
        const attachEvictionPreparation = (id: string, prepare: (signal: AbortSignal) => Promise<boolean>) => {
            const handlers = evictionPreparations.get(id) ?? new Set<(signal: AbortSignal) => Promise<boolean>>();
            handlers.add(prepare);
            evictionPreparations.set(id, handlers);
            return () => {
                handlers.delete(prepare);
                if (!handlers.size && evictionPreparations.get(id) === handlers) evictionPreparations.delete(id);
            };
        };
        const prepareViewEviction = async (id: string, signal: AbortSignal) => {
            const handlers = evictionPreparations.get(id);
            if (signal.aborted || !handlers?.size) return false;
            const snapshot = [...handlers];
            try {
                const results = await Promise.all(snapshot.map((prepare) => prepare(signal)));
                return !signal.aborted && results.every((value) => value === true) &&
                    evictionPreparations.get(id) === handlers && handlers.size === snapshot.length &&
                    snapshot.every((prepare) => handlers.has(prepare));
            } catch { return false; }
        };
        const evictionGuards = new Map<string, Set<() => boolean>>();
        const attachEvictionGuard = (id: string, guard: () => boolean) => {
            const guards = evictionGuards.get(id) ?? new Set<() => boolean>();
            guards.add(guard);
            evictionGuards.set(id, guards);
            return () => {
                guards.delete(guard);
                if (!guards.size && evictionGuards.get(id) === guards) evictionGuards.delete(id);
            };
        };
        const canEvictView = (id: string) => {
            const guards = evictionGuards.get(id);
            return !!guards?.size && [...guards].every((guard) => guard());
        };
        const dataListeners = new Set<() => void>();
        const tabStates = new WeakMap<object, string>();
        const editorAnchors = createEditorAnchors();
        const viewSelections = new WeakMap<object, string>();
        const selectionVersion = writable(0);
        function ownedResource(editor: unknown, resource: unknown): editor is string {
            return typeof editor === "string" && typeof resource === "string" && validEditorResource(resource) &&
                manager.registry.get(editor)?.ownerId === owner;
        }
        const matchesResource = (editor: string, resource: unknown) => (tab?: EditorTab) =>
            tab?.ownerId === owner && tab.editorTypeId === editor && tab.resource === resource;

        function component<Props extends Record<string, unknown> = Record<string, never>>(
            kind: Surface["kind"],
            entry: Entry,
            details?: (props: Props) => Pick<Surface, "resource" | "section">,
            attachRefresh?: (handler: () => void | Promise<void>) => () => void,
            resourceTab?: (props: Props) => EditorTab,
            dialogProps?: (props: Props) => DialogProps
        ): Component<Props> {
            return (anchor, props) => {
                const tab = resourceTab?.(props);
                let boundTab = tab;
                const surface: Omit<Surface, "theme" | "locale"> = { kind, id: entry.id, ...details?.(props) };
                const editorState = tab && manager.context(tab.id);
                const anchorTarget = editorState ?? dialogProps?.(props).setStatus;
                const inspector = kind === "view" && entry.id === inspectorId;
                const surfaceState = kind === "view" || editorState ? {
                    read: () => editorState ? tabStates.get(editorState) : viewStates.get(entry.id),
                    write: (value: string) => {
                        if (editorState) tabStates.set(editorState, value);
                        else viewStates.set(entry.id, value);
                    },
                } : undefined;
                return PluginFrame(anchor, {
                    title: titleOf(entry),
                    settingsPage: kind === "settings" ? props as SettingsPageProps : undefined,
                    surface,
                    setViewSelection: editorState ? (resource) => {
                        if (resource === undefined) viewSelections.delete(editorState);
                        else if (typeof resource === "string" && validEditorResource(resource)) viewSelections.set(editorState, resource);
                        else return;
                        selectionVersion.update(version => version + 1);
                    } : undefined,
                    subscribeResources:
                        kind === "view" || kind === "editor"
                            ? (publish) =>
                                  (inspector ? derived([manager, selectionVersion], ([workspace]) => workspace) : manager).subscribe((workspace) => {
                                      const focused = workspace.groups.find(({ id }) => id === workspace.focusedGroupId);
                                      const groups = inspector
                                          ? [focused]
                                          : [focused, ...workspace.groups.filter(({ id }) => id !== workspace.focusedGroupId)];
                                      const resources: ActiveResource[] = [];
                                      for (const group of groups) {
                                          const tab = activeTab(group);
                                          if (tab?.ownerId !== owner) continue;
                                          const context = inspector ? manager.context(tab.id) : undefined;
                                          const resource = (context && viewSelections.get(context)) ?? tab.resource;
                                          if (resource) resources.push({ id: tab.editorTypeId, resource });
                                      }
                                      publish(resources);
                                  })
                            : undefined,
                    documentSource,
                    dialog: dialogProps?.(props),
                    onDialogHeight: kind === "dialog" ? (height) => dialogProps?.(props).setHeight(height) : undefined,
                    subscribeData: (listener) => {
                        dataListeners.add(listener);
                        return () => { dataListeners.delete(listener); };
                    },
                    dataChanged: () => {
                        for (const listener of dataListeners) listener();
                        registry.searches.invalidate(owner);
                    },
                    attachRefresh,
                    attachEvictionGuard: kind === "view" ? (guard) => attachEvictionGuard(entry.id, guard) : undefined,
                    attachEvictionPreparation: kind === "view" ? (prepare) => attachEvictionPreparation(entry.id, prepare) : undefined,
                    refreshView: (id) => viewRefreshers.get(id)?.(),
                    updateResourceTitles: (editor, resource, title, iconName) => {
                        if (!ownedResource(editor, resource)) return;
                        const icon = typeof iconName === "string" ? nativeCommandIcon(iconName) : undefined;
                        if (iconName !== undefined && !icon) return;
                        const matches = matchesResource(editor, resource);
                        for (const { tabs } of manager.state.groups) {
                            for (const tab of tabs) {
                                if (matches(tab)) manager.setResourceTitle(tab, title, icon);
                            }
                        }
                    },
                    surfaceState,
                    subscribeAnchor: anchorTarget ? (listener) => editorAnchors.subscribe(anchorTarget, listener) : undefined,
                    acknowledgeAnchor: anchorTarget ? (id) => editorAnchors.acknowledge(anchorTarget, id) : undefined,
                    columnPreferences,
                    setResourceDirty: kind === "editor" && tab?.resource && tab.ownerId === owner && tab.editorTypeId === entry.id
                        ? (value) => manager.setResourceDirty(boundTab ?? tab, value) : undefined,
                    setResourceTitle: kind === "editor" && tab?.resource && tab.ownerId === owner && tab.editorTypeId === entry.id
                        ? (value, iconName) => {
                            // Accept only host-owned icon identifiers, not markup or URLs.
                            const icon = typeof iconName === "string" ? nativeCommandIcon(iconName) : undefined;
                            if (iconName !== undefined && !icon) return false;
                            return manager.setResourceTitle(boundTab ?? tab, value, icon);
                        }
                        : undefined,
                    call: async (method, params, signal) => {
                        if (method === "resource.canonicalize") {
                            if (signal.aborted || kind !== "editor" || !boundTab ||
                                boundTab.ownerId !== owner || boundTab.editorTypeId !== entry.id ||
                                !params || typeof params !== "object") return false;
                            const { resource } = params as Record<string, unknown>;
                            if (typeof resource !== "string" || !validEditorResource(resource) ||
                                resource.startsWith("new:")) return false;
                            if (boundTab.resource === resource) return manager.state.groups.some(group =>
                                group.tabs.some(item => item.id === boundTab?.id && item.resource === resource));
                            const updated = manager.canonicalizeDraft(boundTab, resource);
                            if (!updated) return false;
                            boundTab = updated;
                            surface.resource = resource;
                            return true;
                        }
                        if (method === "resource.status") {
                            const { editor, resource } = (params ?? {}) as Record<string, unknown>;
                            if (signal.aborted || !ownedResource(editor, resource))
                                throw Error("Invalid resource status request");
                            return resourceTabStatus(manager.state.groups, owner, editor, resource as string);
                        }
                        if (method === "resource.graph") {
                            const { address } = (params ?? {}) as Record<string, unknown>;
                            if (!ownedGraphAddress(owner, address) || signal.aborted) return false;
                            await graphNavigation(registry.actions).local(address as string, signal);
                            return true;
                        }
                        if (method === "resource.close") {
                            if (!params || typeof params !== "object" || signal.aborted) return false;
                            const { editor, resource, fallback } = params as Record<string, unknown>;
                            if (!ownedResource(editor, resource) || (fallback !== undefined &&
                                (typeof fallback !== "string" || !validEditorResource(fallback) || fallback === resource))) return false;
                            return manager.retireResource(owner, { editorTypeId: editor, resource: resource as string },
                                typeof fallback === "string" ? fallback : undefined);
                        }
                        const server = await api();
                        // Params are JSON data only. Go decodes the method-specific
                        // shape again and authorizes against this activation.
                        const payload = JSON.stringify(params ?? null);
                        if (payload.length > 16_384) throw new Error("Plugin request too large");
                        if (method === "file.save") {
                            // Settings exports are scoped to the contributed page itself; editor exports retain their resource check.
                            const allowedResource = kind === "settings" ? entry.id :
                                kind === "editor" && boundTab?.ownerId === owner && boundTab.editorTypeId === entry.id ? boundTab.resource : undefined;
                            if (!allowedResource) return false;
                            const { source, resource, options } = JSON.parse(payload) ?? {};
                            if (resource !== allowedResource || typeof source !== "string" ||
                                !options || typeof options !== "object" || Array.isArray(options)) return false;
                            return withSignal(signal, () => server.SaveFile(owner, session, resource, source, JSON.stringify(options)));
                        }
                        const reply = await withSignal(signal, () => server.Call(owner, session, method, payload));
                        if (reply.error)
                            throw Object.assign(new Error(reply.error.message), { code: reply.error.code });
                        if (method === "settings.open") {
                            const { id, args } = JSON.parse(payload) as Reference;
                            if (
                                signal.aborted ||
                                !get(registry.settingsPages).some((page) => page.id === id && page.owner === owner)
                            )
                                return false;
                            navigation.openCategory(id, args?.section);
                            return true;
                        }
                        if (method === "action.invoke") {
                            const ref = JSON.parse(payload) as Reference;
                            if (!ref.args || validArguments(ref.args))
                                return registry.actions.invoke(ref, owner, { signal });
                            return false;
                        }
                        const result: unknown = JSON.parse(reply.json);
                        if (method === "link.metadata") {
                            const requested = JSON.parse(payload)?.url;
                            if (typeof result !== "string" || requested !== result || signal.aborted) return null;
                            if (!await nativePlugins.confirmMetadata(result, owner, get(language)) || signal.aborted) return null;
                            // Only the trusted controller can issue this second method.
                            // The frame allowlist deliberately excludes link.metadata.fetch.
                            const fetched = await withSignal(signal, () => server.Call(owner, session, "link.metadata.fetch", payload));
                            if (fetched.error) throw Object.assign(new Error(fetched.error.message), { code: fetched.error.code });
                            return JSON.parse(fetched.json);
                        }
                        if (method === "browser.open") {
                            const requested = JSON.parse(payload)?.url;
                            if (typeof result !== "string" || requested !== result || signal.aborted) return false;
                            return nativePlugins.openExternal(result, owner, get(language), signal, async () => {
                                const fresh = await withSignal(signal, () => server.Call(owner, session, method, payload));
                                return !fresh.error && JSON.parse(fresh.json) === result;
                            });
                        }
                        if (method === "integration.call") {
                            return resolveIntegration(server, result, signal, async (ref, target) => {
                                // Only an authenticated integration route can hand off the originating clean
                                // dialog to a registered editor. Ordinary frame actions stay modal-isolated.
                                const source = dialogProps?.(props);
                                if (source && registry.actions.lookup(ref.id)?.dialogHandoff) {
                                    const opened = await registry.handoffDialog(source, ref, target, signal);
                                    if (opened) void focusActiveEditor(manager);
                                    return opened;
                                }
                                return registry.actions.invoke(ref, target, { signal });
                            });
                        }
                        return result;
                    },
                });
            };
        }
        const actionsFor = (id: string) => c.sidebarActions?.filter(({ target }) => target === id)
            .map((item) => sidebarAction(item, titleOf));
        const dispose = registry.activate(owner, (add) => {
            for (const entry of c.activities ?? []) {
                add("activity", { ...metadata(entry), actions: actionsFor(entry.id) }, { icon: nativeCommandIcon(entry.icon ?? ""), preload: (signal) => { scheduleDocumentPreload(documentSource, AbortSignal.any([signal, preloadLifetime.signal])); } });
            }
            for (const entry of c.views ?? []) {
                const icon = nativeCommandIcon(entry.icon ?? "");
                const retention = entry.retention === "recreatable" ? "recreatable" : "persistent";
                if (entry.region === "primary" && entry.activity) {
                    if (entry.navigation) {
                        const { action } = entry.navigation;
                        const resource = entry.navigation.resource || undefined;
                        const editor = c.actions?.find(({ id }) => id === action)?.editor;
                        if (!editor) throw new Error("Missing navigation editor action");
                        add("view", {
                            ...metadata(entry), actions: actionsFor(entry.id), kind: "navigation", activity: entry.activity,
                            action: { id: action, args: resource ? { resource } : undefined },
                        }, {
                            icon,
                            isActive: (tab) => tab?.ownerId === owner && tab.editorTypeId === editor && tab.resource === resource,
                        });
                        continue;
                    }
                    const { refresh, attach } = createViewRefresh();
                    viewRefreshers.set(entry.id, refresh.run);
                    add("view", { ...metadata(entry), actions: actionsFor(entry.id), kind: "custom", region: "primary", activity: entry.activity, movable: entry.movable, retention }, {
                        canEvict: () => canEvictView(entry.id),
                        prepareEviction: (signal) => prepareViewEviction(entry.id, signal),
                        component: component<Record<string, never>>("view", entry, undefined, attach), icon, refresh,
                    });
                } else if (entry.id === inspectorId) {
                    const { refresh, attach } = createViewRefresh();
                    viewRefreshers.set(entry.id, refresh.run);
                    add("view", { ...metadata(entry), actions: actionsFor(entry.id), kind: "custom", region: "secondary", retention }, {
                        canEvict: () => canEvictView(entry.id),
                        prepareEviction: (signal) => prepareViewEviction(entry.id, signal),
                        component: component<Record<string, never>>("view", entry, undefined, attach),
                        icon,
                        refresh,
                        when: ({ activeTab }) => activeTab?.ownerId === owner,
                    });
                } else {
                    add("view", { ...metadata(entry), actions: actionsFor(entry.id), kind: "custom", region: "secondary", retention }, { component: component<Record<string, never>>("view", entry), icon, canEvict: () => canEvictView(entry.id), prepareEviction: (signal) => prepareViewEviction(entry.id, signal) });
                }
            }
            for (const entry of c.editors ?? []) {
                const definition = { ...metadata(entry), preview: false };
                const runtime = {
                    icon: nativeCommandIcon(entry.icon ?? ""),
                    load: async () => ({
                        default: component<Pick<EditorRendererProps, keyof EditorRendererProps>>(
                            "editor",
                            entry,
                            (props) => ({ resource: props.tab.resource }),
                            undefined,
                            (props) => props.tab
                        ),
                    }),
                };
                if (entry.resource) {
                    add(
                        "editor",
                        { ...definition, kind: "resource" },
                        {
                            ...runtime,
                            describe: (resource) =>
                                validEditorResource(resource) ? { title: titleOf(entry) } : undefined,
                        }
                    );
                } else {
                    add("editor", { ...definition, kind: "singleton" }, runtime);
                }
            }
            for (const entry of c.dialogs ?? []) {
                add("dialog", { ...metadata(entry), compact: entry.compact }, {
                    component: component<DialogProps>("dialog", entry, ({ resource }) => ({ resource }),
                        undefined, undefined, (props) => props),
                });
            }
            registerPluginEditorActions(add, { manifest, session, dictionaries }, async (input, beside, activity, anchor) => {
                const opened = openObjectEditor(manager, owner, input, beside ? "beside" : "reuse-resource");
                if (!opened) throw new Error("Plugin editor unavailable");
                if (activity) revealActivity(activity);
                if (anchor !== undefined) editorAnchors.publish(manager.context(opened.id), anchor);
                await focusActiveEditor(manager);
            }, (id, resource, anchor) => {
                const editorTypeId = c.dialogs?.find(dialog => dialog.id === id)?.reuseEditor;
                if (editorTypeId && resource) {
                    const opened = openObjectEditor(manager, owner, { editorTypeId, resource }, "existing-resource");
                    if (opened) {
                        if (anchor !== undefined) editorAnchors.publish(manager.context(opened.id), anchor);
                        void focusActiveEditor(manager);
                        return true;
                    }
                }
                if (!registry.openDialog(owner, id, resource)) return false;
                const dialog = get(registry.activeDialog);
                if (anchor !== undefined && dialog) editorAnchors.publish(dialog.props.setStatus, anchor);
                return true;
            });
            for (const entry of c.menus ?? []) addMenu(add, entry, titleOf(entry), !!(entry.title || entry.titleKey));
            for (const entry of c.headerActions ?? []) {
                add(
                    "headerAction",
                    { ...metadata(entry), action: { id: entry.action } },
                    { icon: nativeCommandIcon(entry.icon ?? "") }
                );
            }
            for (const entry of c.settingsPages ?? []) {
                add(
                    "settingsPage",
                    {
                        ...metadata(entry),
                        pluginName: pluginName({ manifest, dictionaries }),
                        description: pluginText(dictionaries, entry.descriptionKey, entry.description),
                        category: "plugin",
                        sections: entry.settingsSections?.map(({ id, title, titleKey }) => ({
                            id, title: pluginText(dictionaries, titleKey, title) ?? title,
                        })),
                    },
                    {
                        icon: nativeCommandIcon(entry.icon ?? ""),
                        component: component<SettingsPageProps>("settings", entry, ({ section }) => ({ section })),
                    }
                );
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
        return { token: session, dispose: () => { preloadLifetime.abort(); return dispose(); } };
    }

    const controls: Component = (anchor) =>
        Management(anchor, {
            entries,
            listError,
            busy,
            installKey,
            activate,
            deactivate,
            pages: registry.settingsPages,
            openSettings: (id) => navigation.openCategory(id),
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
    const disposeControls = registry.activate(pluginOwner, (add) => {
        add(
            "action",
            { id: actionID, title: "plugins.title", delegates: [workbenchOwner] },
            {
                icon: Puzzle,
                available: ({ layer }) => layer !== "modal",
                run: () => navigation.openCategory("plugins"),
            }
        );
        add(
            "activity",
            {
                id: "milo.plugins.activity",
                title: "plugins.title",
                placement: "footer",
                order: 90,
                action: { id: actionID },
            },
            { icon: Puzzle }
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
