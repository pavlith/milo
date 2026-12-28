import type { ColumnStorage, ColumnState } from "@milo-platform/view/column-storage";
import { normalizeLocale, type Locale } from "#i18n";
import { collectAppearanceColors, normalizeDensity, type AppearanceColors, type Density } from "@milo-platform/theme/appearance";

import { pluginIntegrations, type PluginIntegrations } from "#integrations";
import type { OwnedTransport, LinkMetadata } from "./workspace";
import { createDataStore, type DataStoreClient } from "./data.ts";
export { createDataStore, type DataStoreClient } from "./data.ts";
export type { LinkMetadata } from "./workspace";

export * from "#i18n";
export { type ResourceRef, type ResourceProjection, type ResourceDescriptor, type ResourceStatus,
    validResourceRef, resourceURI, parseResourceRef, validResourceProjection, parseResourceDescriptor } from "./resource.ts";
export { type ResourceRelation, validRelationKind, validResourceRelation, resourceRelationKey, maxRelationKindLength,
    type ResourceNeighborQuery, type ResourceNeighborPage, type ResourceNeighbor, type ResourceNeighborDirection,
    validResourceNeighborQuery, parseResourceNeighborPage, resourceRelationsMethod, resourceNeighborPageSize } from "./resource.ts";
export { colorTokens } from "@milo-platform/theme/appearance";
export type { Density } from "@milo-platform/theme/appearance";

/** Milo plugin UI bridge, API version 1. Bundle this module into your HTML entrypoint. */
export const apiVersion = "1";

export interface ActionReference {
    id: string;
    args?: Record<string, string>;
}

export interface Notification {
    severity?: "info" | "success" | "warning" | "error";
    title: string;
    titleMessage?: { key: string; args?: string[] };
    description?: string;
    descriptionMessage?: { key: string; args?: string[] };
    actions?: ActionReference[];
}

export interface Appearance {
    theme: "light" | "dark";
    locale: Locale;
    colors: AppearanceColors;
    density?: Density;
}

export interface Surface {
    kind: "view" | "editor" | "panel" | "statusItem" | "settings" | "dialog";
    id: string;
    theme: "light" | "dark";
    locale: Locale;
    resource?: string;
    section?: string;
}

/** Host-owned icons supported by resource editor metadata. */
export type ResourceIcon = "box" | "mail" | "file" | "search" | "terminal" | "tasks" | "trash" | "inbox" | "sent" | "folder"
    | "contact" | "user" | "building" | "star";

export interface ActiveResource {
    id: string;
    resource: string;
}

export class BridgeError extends Error {
    readonly code: number;
    constructor(code: number, message: string) {
        super(message);
        this.code = code;
    }
}

export type PluginBridge = OwnedTransport & {
    surface: Surface;
    dataStore: DataStoreClient;
    onLocale: (listener: (locale: Locale) => void) => () => void;
    markReady: () => void;
    /** Opt in only when the view can be recreated without losing local state. Revoke before starting edits or saves. */
    setEvictionAllowed: (allowed: boolean) => void;
    /** Register a synchronous final state check before a hidden view is evicted. */
    onPrepareEviction: (guard: () => boolean) => () => void;
    /** Hold eviction while an operation is pending. Release is idempotent. */
    holdEviction: () => () => void;
    /** Host surface visibility; does not suspend durable operations. */
    onVisibilityChange: (listener: (visible: boolean) => void) => () => void;
    /** Run a presentation poll only while the host surface is visible. */
    pollWhileVisible: (interval: number, poll: () => void | Promise<void>) => () => void;
    onAppearance: (listener: (appearance: Appearance) => void) => () => void;
    onResources: (listener: (resources: readonly ActiveResource[]) => void) => () => void;
    /** Ephemeral anchor for this editor tab; acknowledge after handling. */
    onResourceAnchor: (listener: (value: string, acknowledge: () => void) => void) => () => void;
    /** Opt in to the host primary-view refresh action for this surface. */
    onRefresh: (listener: () => void | Promise<void>) => () => void;
    /** Ask a primary view in the same activation to reload its data. */
    refreshView: (id: string) => void;
    /** Refresh this activation's subscribed surfaces after a durable data change. */
    dataChanged: () => void;
    onDataChanged: (listener: () => void) => () => void;
    /** Coalesce UI invalidations while hidden; deliver once on activation. */
    onVisibleDataChanged: (listener: () => void | Promise<void>) => () => void;
    /** Report close protection for the current dialog or settings page. */
    setDialogStatus: (dirty: boolean, saving: boolean) => void;
    /** Report preferred dialog content height in CSS pixels; the host clamps it to the viewport. */
    setDialogHeight: (height: number) => void;
    requestDialogClose: () => void;
    /** Close the current dialog after a successful operation. */
    completeDialog: () => void;
    /** Desktop views persist in the active profile; editor tab state is in-memory. Up to 2,048 characters. */
    surfaceState: string | undefined;
    setSurfaceState: (value: string) => void;
    /** Publish the selected entity in this editor to its plugin's desktop inspector. */
    setViewSelection: (resource?: string) => void;
    /** Profile-backed table layouts scoped to this plugin. */
    columnStorage: ColumnStorage;
    /** Update the current resource tab title and optional icon; no other tab can be addressed. */
    setResourceDirty: (dirty: boolean) => void;
    setResourceTitle: (title: { en: string; ru?: string }, icon?: ResourceIcon) => void;
    /** Update all open tabs for a resource owned by this activation. */
    updateResourceTitles: (editor: string, resource: string, title: { en: string; ru?: string }, icon?: ResourceIcon) => void;
    /** Promote the current editor's new:<id> route to the same committed ID. */
    canonicalizeResource: (resource: string) => Promise<boolean>;
    /** Close owned resource tabs, using an optional replacement in the focused group. */
    closeResource: (editor: string, resource: string, fallback?: string) => Promise<boolean>;
    openSettings: (id: string, section?: string) => Promise<boolean>;
    log: (message: string, level?: "debug" | "info" | "warn" | "error") => Promise<void>;
    notify: (message: Notification) => Promise<string>;
    setStatusWidth: (pixels: number) => void;
    integrations: PluginIntegrations;
    saveFile: (source: string, resource: string, options: Record<string, unknown>, signal?: AbortSignal) => Promise<boolean>;
    /** Request a host-confirmed HTTP(S) browser launch; never navigate the frame. */
    openExternal: (url: string, signal?: AbortSignal) => Promise<boolean>;
    /** Fetch bounded public HTTPS metadata after trusted host confirmation. */
    linkMetadata: (url: string, signal?: AbortSignal) => Promise<LinkMetadata | null>;
    themePreference: () => Promise<"light" | "dark" | "system">;
    close: () => void;
};

export function connect(timeoutMS = 3000): Promise<PluginBridge> {
    const nonce = document.querySelector<HTMLMetaElement>('meta[name="milo-bridge"]')?.content;
    if (!nonce || window.parent === window) return Promise.reject(new Error("Milo plugin frame required"));
    const { port1: port, port2: remote } = new MessageChannel();
    const pending = new Map<number, (event?: MessageEvent) => void>();
    const listeners = new Set<(appearance: Appearance) => void>();
    let appearance: Appearance;
    let visible = true;
    let ready = false;
    let lastPreparation = 0;
    let evictionAllowed = false;
    let reservation: { id: number; timer: ReturnType<typeof setTimeout> } | undefined;
    function releaseReservation(id?: number) {
        if (!reservation || (id !== undefined && reservation.id !== id)) return;
        clearTimeout(reservation.timer);
        const released = reservation.id;
        reservation = undefined;
        surfaceMessage("milo.surface.eviction-released", { id: released });
    }
    const evictionChecks = new Set<() => boolean>();
    const evictionHolds = new Set<symbol>();
    const publishEvictionPermission = () => {
        const allowed = evictionAllowed && evictionHolds.size === 0;
        if (!allowed) releaseReservation();
        surfaceMessage("milo.surface.eviction", { allowed });
    };
    const visibilityListeners = new Set<(visible: boolean) => void>();
    const polls = new Set<() => void>();
    const setAppearance = (value: Appearance) => {
        const density = normalizeDensity(value.density);
        appearance = {
            theme: value.theme === "dark" ? "dark" : "light",
            locale: normalizeLocale(value.locale),
            colors: collectAppearanceColors((token) => value.colors?.[token]),
            ...(density ? { density } : {}),
        };
    };
    function onAppearance(listener: (appearance: Appearance) => void) {
        if (closed) return () => {};
        listeners.add(listener);
        listener(appearance);
        return () => listeners.delete(listener);
    }
    let resources: readonly ActiveResource[] = [];
    const resourceListeners = new Set<(resources: readonly ActiveResource[]) => void>();
    const anchorListeners = new Set<(value: string, acknowledge: () => void) => void>();
    let pendingAnchor: { id: number; value: string } | undefined;
    function deliverAnchor(listener: (value: string, acknowledge: () => void) => void) {
        const current = pendingAnchor;
        if (!current) return;
        listener(current.value, () => {
            if (pendingAnchor !== current) return;
            pendingAnchor = undefined;
            surfaceMessage("milo.editor.anchor.ack", { id: current.id });
        });
    }
    const refreshListeners = new Set<() => void | Promise<void>>();
    const dataListeners = new Set<() => void>();
    const visibleDataListeners = new Set<() => void | Promise<void>>();
    const pendingVisibleData = new Set<() => void | Promise<void>>();
    let hiddenRefresh = false;
    const runVisible = (listener: () => void | Promise<void>) => {
        if (closed || !visible) return;
        void Promise.resolve().then(() => {
            if (!closed && (visibleDataListeners.has(listener) || refreshListeners.has(listener))) return listener();
        }).catch(() => { /* The surface handles its own refresh errors. */ });
    };
    let coalesced = 0;
    let diagnostics = false;
    let dialog = false;
    let settingsPage: Surface | undefined;
    let connected = false;
    let closed = false;
    let next = 0;
    const close = () => {
        if (closed) return;
        closed = true;
        port.close();
        for (const resolve of pending.values()) resolve();
        pending.clear();
        listeners.clear();
        for (const stop of polls) stop();
        visibilityListeners.clear();
        releaseReservation();
        evictionChecks.clear();
        evictionHolds.clear();
        evictionAllowed = false;
        resourceListeners.clear();
        anchorListeners.clear();
        pendingAnchor = undefined;
        refreshListeners.clear();
        dataListeners.clear();
        visibleDataListeners.clear();
        pendingVisibleData.clear();
        if (dialog || settingsPage) window.removeEventListener("keydown", dialogKey);
    };
    function surfaceMessage(type: string, detail?: object) {
        if (!closed) port.postMessage({ type, ...detail });
    }
    function dialogKey(event: KeyboardEvent) {
        if (event.key !== "Escape" || event.defaultPrevented ||
            document.querySelector('dialog[open], [data-state="open"][data-slot$="-content"]')) return;
        event.preventDefault();
        surfaceMessage("milo.dialog.close");
    }
    const call = <T>(method: string, params: unknown, requestTimeout = timeoutMS, signal?: AbortSignal) =>
        new Promise<T>((resolve, reject) => {
            signal?.throwIfAborted();
            // An operation takes precedence over a pending eviction.
            releaseReservation();
            if (closed || pending.size >= 8) {
                reject(new BridgeError(-32003, "Bridge unavailable"));
                return;
            }
            const id = ++next;
            const cleanup = () => {
                pending.delete(id);
                clearTimeout(timer);
                signal?.removeEventListener("abort", abort);
            };
            const cancel = (reason: unknown) => {
                cleanup();
                port.postMessage({ type: "milo.request.cancel", id });
                reject(reason);
            };
            const abort = () => cancel(signal?.reason);
            const timer = setTimeout(() => cancel(new BridgeError(-32800, "Bridge request timed out")), requestTimeout);
            signal?.addEventListener("abort", abort, { once: true });
            pending.set(id, (event) => {
                cleanup();
                if (!event) reject(new BridgeError(-32003, "Bridge closed"));
                else if (event.data.error) reject(new BridgeError(event.data.error.code, event.data.error.message));
                else resolve(event.data.result as T);
            });
            try {
                port.postMessage({ id, method, params });
            } catch (error) {
                cleanup();
                reject(error);
            }
        });
    return new Promise((resolve, reject) => {
        const timer = setTimeout(() => {
            close();
            reject(new BridgeError(-32001, "Milo bridge did not respond"));
        }, timeoutMS);
        port.onmessage = (event) => {
            if (!connected) {
                if (event.data?.type !== "milo.connected" || event.data.version !== apiVersion) return;
                connected = true;
                clearTimeout(timer);
                setAppearance(event.data.appearance ?? {
                    theme: event.data.surface.theme, locale: event.data.surface.locale, colors: {},
                });
                resources = event.data.resources ?? [];
                visible = event.data.visible !== false;
                diagnostics = event.data.diagnostics === true;
                const surface = { ...event.data.surface, locale: appearance.locale };
                if (surface.kind === "settings") settingsPage = surface;
                dialog = event.data.surface.kind === "dialog";
                if (dialog || settingsPage) window.addEventListener("keydown", dialogKey);
                const layouts: Map<string, ColumnState> = event.data.tableColumns instanceof Map
                    ? event.data.tableColumns : new Map();
                resolve({
                    surface,
                    markReady() {
                        if (ready || closed) return;
                        ready = true;
                        surfaceMessage("milo.surface.ready");
                    },
                    setEvictionAllowed: (allowed) => {
                        if (event.data.surface.kind !== "view" || closed) return;
                        evictionAllowed = allowed === true;
                        publishEvictionPermission();
                    },
                    holdEviction() {
                        if (closed) return () => {};
                        const token = Symbol();
                        evictionHolds.add(token);
                        publishEvictionPermission();
                        return () => {
                            if (evictionHolds.delete(token)) publishEvictionPermission();
                        };
                    },
                    onPrepareEviction(guard) {
                        if (closed) return () => {};
                        evictionChecks.add(guard);
                        return () => {
                            if (evictionChecks.delete(guard)) releaseReservation();
                        };
                    },
                    onAppearance,
                    pollWhileVisible(interval, poll) {
                        if (closed || !Number.isFinite(interval) || interval <= 0) return () => {};
                        let timer: ReturnType<typeof setInterval> | undefined;
                        let running = false;
                        const run = async () => {
                            if (running || closed || !visible) return;
                            running = true;
                            try { await poll(); }
                            catch { /* Poll failures belong to the surface. */ }
                            finally { running = false; }
                        };
                        const update = (show: boolean) => {
                            clearInterval(timer);
                            if (show) {
                                void run();
                                timer = setInterval(run, interval);
                            }
                        };
                        const stop = () => {
                            clearInterval(timer);
                            visibilityListeners.delete(update);
                            polls.delete(stop);
                        };
                        polls.add(stop);
                        visibilityListeners.add(update);
                        update(visible);
                        return stop;
                    },
                    onVisibilityChange(listener) {
                        if (closed) return () => {};
                        visibilityListeners.add(listener);
                        listener(visible);
                        return () => visibilityListeners.delete(listener);
                    },
                    onLocale(listener) {
                        let current: Locale | undefined;
                        return onAppearance(({ locale }) => {
                            if (locale === current) return;
                            current = locale;
                            listener(locale);
                        });
                    },
                    onResources(listener) {
                        if (closed) return () => {};
                        resourceListeners.add(listener);
                        listener(resources);
                        return () => resourceListeners.delete(listener);
                    },
                    onResourceAnchor(listener) {
                        if (closed) return () => {};
                        anchorListeners.add(listener);
                        deliverAnchor(listener);
                        return () => { anchorListeners.delete(listener); };
                    },
                    onRefresh(listener) {
                        if (closed) return () => {};
                        const first = refreshListeners.size === 0;
                        refreshListeners.add(listener);
                        if (first) port.postMessage({ type: "milo.refresh.ready", ready: true, completion: true });
                        return () => {
                            if (!refreshListeners.delete(listener) || closed) return;
                            if (!refreshListeners.size) port.postMessage({ type: "milo.refresh.ready", ready: false });
                        };
                    },
                    dataChanged() {
                        surfaceMessage("milo.data.changed");
                    },
                    onDataChanged(listener) {
                        if (closed) return () => {};
                        dataListeners.add(listener);
                        return () => dataListeners.delete(listener);
                    },
                    onVisibleDataChanged(listener) {
                        if (closed) return () => {};
                        visibleDataListeners.add(listener);
                        return () => {
                            visibleDataListeners.delete(listener);
                            pendingVisibleData.delete(listener);
                        };
                    },
                    setDialogStatus(dirty, saving) {
                        if (dialog || settingsPage) surfaceMessage("milo.dialog.status", { dirty, saving });
                    },
                    setDialogHeight(height) {
                        if (dialog && Number.isFinite(height) && height > 0)
                            surfaceMessage("milo.dialog.height", { height: Math.round(height) });
                    },
                    requestDialogClose() {
                        if (dialog) surfaceMessage("milo.dialog.close");
                    },
                    completeDialog() {
                        if (dialog) surfaceMessage("milo.dialog.complete");
                    },
                    surfaceState: typeof event.data.surfaceState === "string" ? event.data.surfaceState : undefined,
                    refreshView(id) {
                        if (!closed) port.postMessage({ type: "milo.view.refresh", id });
                    },
                    columnStorage: {
                        read: (tableId) => layouts.get(tableId),
                        write(tableId, value) {
                            if (value) layouts.set(tableId, value);
                            else layouts.delete(tableId);
                            surfaceMessage("milo.table.columns", { tableId, value });
                        },
                    },
                    setSurfaceState(value) {
                        if (!closed && value.length <= 2048)
                            port.postMessage({ type: "milo.surface.state", value });
                    },
                    setViewSelection(resource) {
                        if (event.data.surface.kind === "editor") surfaceMessage("milo.editor.selection", { resource });
                    },
                    setResourceDirty(dirty) {
                        if (!closed && event.data.surface.kind === "editor" && event.data.surface.resource)
                            port.postMessage({ type: "milo.editor.dirty", dirty });
                    },
                    setResourceTitle(title, icon) {
                        if (!closed && event.data.surface.kind === "editor" && event.data.surface.resource)
                            port.postMessage({ type: "milo.editor.title", title, icon });
                    },
                    updateResourceTitles(editor, resource, title, icon) {
                        surfaceMessage("milo.resources.title", { editor, resource, title, icon });
                    },
                    resourceStatus: (editor, resource) => call("resource.status", { editor, resource }),
                    openResourceGraph: (address) => call("resource.graph", { address }),
                    canonicalizeResource: (resource) => call("resource.canonicalize", { resource }),
                    closeResource: (editor, resource, fallback) => call("resource.close", { editor, resource, fallback }),
                    openSettings: (id, section) =>
                        call("settings.open", { id, args: section ? { section } : undefined }),
                    log: (message, level) => call("logger.write", { message, level }),
                    notify: (message) => call("notify.publish", message),
                    setStatusWidth(pixels) {
                        if (event.data.surface.kind === "statusItem" && Number.isFinite(pixels) && pixels >= 0)
                            surfaceMessage("milo.status.width", { pixels });
                    },
                    integrations: pluginIntegrations((method, params, signal) => call(method, params, method === "integration.resolve" ? Math.max(timeoutMS, 6000) : timeoutMS, signal)),
                    saveFile: (source, resource, options, signal) => call("file.save", { source, resource, options }, 120_000, signal),
                    openExternal: (url, signal) => call("browser.open", { url }, 120_000, signal),
                    linkMetadata: (url, signal) => call("link.metadata", { url }, 120_000, signal),
                    invoke: (reference) => call("action.invoke", reference),
                    query: (id, input, signal) => call("data.query", { id, input }, timeoutMS, signal),
                    dataStore: createDataStore(<T>(method: "data.store.read" | "data.store.write", params: { operation: string; input: object }, signal?: AbortSignal) => call<T>(method, params, timeoutMS, signal)),
                    themePreference: () => call("settings.theme", null),
                    close,
                });
                return;
            }
            if (settingsPage && event.data?.type === "milo.settings.section") {
                const section = event.data.section;
                if (section !== undefined && typeof section !== "string") return;
                settingsPage.section = section;
                for (const listener of refreshListeners) void Promise.resolve().then(listener).catch(() => {});
                return;
            }
            if (event.data?.type === "milo.surface.cancel-eviction") {
                if (Number.isSafeInteger(event.data.id) && event.data.id > 0) releaseReservation(event.data.id);
                return;
            }
            if (event.data?.type === "milo.surface.prepare-eviction") {
                const id = event.data.id;
                if (!Number.isSafeInteger(id) || id <= lastPreparation) return;
                lastPreparation = id;
                let allowed = false;
                try {
                    const eligible = () => !reservation && !closed && !visible && evictionAllowed &&
                        evictionHolds.size === 0 && pending.size === 0 && evictionChecks.size > 0;
                    allowed = eligible() && [...evictionChecks].every(guard => guard() === true) && eligible();
                } catch { /* Fail closed. */ }
                if (allowed) reservation = { id, timer: setTimeout(() => releaseReservation(id), 2500) };
                surfaceMessage("milo.surface.eviction-result", { id, allowed });
                return;
            }
            if (event.data?.type === "milo.surface.visibility") {
                const next = event.data.visible;
                if (typeof next === "boolean" && next !== visible) {
                    visible = next;
                    if (visible) releaseReservation();
                    for (const listener of visibilityListeners) {
                        try { listener(visible); }
                        catch { /* Continue notifying the remaining listeners. */ }
                    }
                    if (visible) {
                        const pending = new Set<() => void | Promise<void>>(pendingVisibleData);
                        pendingVisibleData.clear();
                        if (hiddenRefresh) {
                            hiddenRefresh = false;
                            for (const listener of refreshListeners) pending.add(listener);
                        }
                        if (diagnostics && coalesced) surfaceMessage("milo.surface.coalesced", { count: coalesced });
                        coalesced = 0;
                        for (const listener of pending) runVisible(listener);
                    }
                }
                return;
            }
            if (event.data?.type === "milo.appearance") {
                setAppearance(event.data.appearance);
                for (const listener of listeners) listener(appearance);
                return;
            }
            if (event.data?.type === "milo.editor.anchor") {
                const anchor = event.data.anchor;
                if (Number.isSafeInteger(anchor?.id) && anchor.id > 0 && typeof anchor.value === "string") {
                    pendingAnchor = anchor;
                    for (const listener of anchorListeners) deliverAnchor(listener);
                }
                return;
            }
            if (event.data?.type === "milo.refresh") {
                const id = event.data.id;
                if (!visible) {
                    hiddenRefresh = true;
                    if (Number.isSafeInteger(id)) surfaceMessage("milo.refresh.done", { id });
                    return;
                }
                void Promise.allSettled([...refreshListeners].map(async (listener) => listener())).then(() => {
                    if (!closed && Number.isSafeInteger(id)) port.postMessage({ type: "milo.refresh.done", id });
                });
                return;
            }
            if (event.data?.type === "milo.data.changed") {
                for (const listener of dataListeners) listener();
                for (const listener of visibleDataListeners) {
                    if (visible) runVisible(listener);
                    else {
                        if (diagnostics && pendingVisibleData.has(listener)) coalesced++;
                        pendingVisibleData.add(listener);
                    }
                }
                return;
            }
            if (event.data?.type === "milo.resources") {
                resources = event.data.resources;
                for (const listener of resourceListeners) listener(resources);
                return;
            }
            const id = event.data?.id;
            pending.get(id)?.(event);
        };
        // The parent receives the port only after checking our source, opaque
        // origin and per-document nonce. Replies use the private port.
        window.parent.postMessage({ type: "milo.connect", version: apiVersion, nonce }, "*", [remote]);
    });
}
