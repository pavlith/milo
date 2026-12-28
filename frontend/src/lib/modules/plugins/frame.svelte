<script module lang="ts">
    const counts = { mounted: 0, active: 0 };
    function reportSurfaces() {
        console.debug("Plugin surfaces", { ...counts, hidden: counts.mounted - counts.active });
    }
</script>

<script lang="ts">
    import { surfaceDocument } from "./surface-document";
    import { onMount, untrack } from "svelte";
    import { usePaneVisibility } from "@pavlith/ide/presentation/context";
    import { Button } from "@milo-platform/ui/button";
    import { collectAppearanceColors, normalizeDensity } from "@milo-platform/theme/appearance";
    import { get } from "svelte/store";
    import { language, t, type DisplayText } from "$lib/i18n";
    import {
        type ActiveResource,
        type Appearance,
        type Surface,
    } from "@milo-platform/plugin-ui";

    let {
        title,
        surface,
        documentSource,
        subscribeResources,
        subscribeAnchor,
        acknowledgeAnchor,
        attachRefresh,
        attachEvictionGuard,
        attachEvictionPreparation,
        refreshView,
        surfaceState,
        columnPreferences,
        setResourceTitle,
        setResourceDirty,
        setViewSelection,
        dialog,
        settingsPage,
        onDialogHeight,
        subscribeData,
        dataChanged,
        updateResourceTitles,
        call,
    }: {
        title: DisplayText;
        surface: Omit<Surface, "theme" | "locale">;
        documentSource: () => Promise<string>;
        subscribeResources?: (publish: (resources: readonly ActiveResource[]) => void) => () => void;
        subscribeAnchor?: (listener: (anchor: import("./editor-anchors").EditorAnchor) => void) => () => void;
        acknowledgeAnchor?: (id: unknown) => void;
        attachRefresh?: (handler: () => void | Promise<void>) => () => void;
        attachEvictionGuard?: (guard: () => boolean) => () => void;
        attachEvictionPreparation?: (prepare: (signal: AbortSignal) => Promise<boolean>) => () => void;
        refreshView?: (id: string) => void;
        columnPreferences: ReturnType<typeof import("./column-preferences").pluginColumnPreferences>;
        surfaceState?: { read: () => string | undefined; write: (value: string) => void };
        setResourceDirty?: (value: unknown) => boolean;
        setViewSelection?: (resource: unknown) => void;
        setResourceTitle?: (value: unknown, icon?: unknown) => boolean;
        settingsPage?: import("@pavlith/ide/runtime/contributions").SettingsPageProps;
        dialog?: import("@pavlith/ide/runtime/contributions").DialogProps;
        onDialogHeight?: (height: number) => void;
        subscribeData?: (listener: () => void) => () => void;
        dataChanged?: () => void;
        updateResourceTitles?: (editor: unknown, resource: unknown, title: unknown, icon: unknown) => void;
        call: (method: string, params: unknown, signal: AbortSignal) => Promise<unknown>;
    } = $props();

    let frame = $state<HTMLIFrameElement>();
    let srcdoc = $state<string>();
    let documentReady = $state(false);
    type Failure = "document" | "navigation";
    let failed = $state<Failure>();
    let statusWidth = $state<number>();
    let cleanup: (() => void) | undefined;
    const paneVisible = usePaneVisibility();
    let updateVisibility: (() => void) | undefined;
    $effect(() => {
        paneVisible?.();
        untrack(() => updateVisibility?.());
    });

    let sendSection: ((section?: string) => void) | undefined;
    $effect(() => {
        const section = settingsPage?.section;
        sendSection?.(section);
    });

    function start() {
        cleanup?.();
        failed = undefined;
        statusWidth = undefined;
        srcdoc = undefined;
        documentReady = false;
        const lifetime = new AbortController();
        const startedAt = performance.now();
        let documentAt = startedAt;
        let connectedAt = startedAt;
        if (import.meta.env.DEV) counts.mounted++;
        const nonce = Array.from(crypto.getRandomValues(new Uint8Array(24)), (byte) =>
            byte.toString(16).padStart(2, "0")
        ).join("");
        const inflight = new Map<number, AbortController>();
        let port: MessagePort | undefined;
        let lastVisible: boolean | undefined;
        let resourcesDirty = false;
        const isActiveSurface = () => !!frame && (!paneVisible || paneVisible()) &&
            frame.getClientRects().length > 0 && !frame.closest("[inert]");
        const isVisible = () => !document.hidden && isActiveSurface();
        const publishVisibility = () => {
            if (!port || lifetime.signal.aborted) return;
            const visible = isVisible();
            if (visible === lastVisible) return;
            if (import.meta.env.DEV) {
                counts.active += visible ? 1 : -1;
                reportSurfaces();
            }
            lastVisible = visible;
            if (visible && resourcesDirty) {
                port.postMessage({ type: "milo.resources", resources });
                resourcesDirty = false;
            }
            port.postMessage({ type: "milo.surface.visibility", visible });
        };
        updateVisibility = publishVisibility;
        const visibilityObserver = new ResizeObserver(publishVisibility);
        const visibilityAttributes = paneVisible ? undefined : new MutationObserver(publishVisibility);
        document.addEventListener("visibilitychange", publishVisibility);
        let stopAnchor: (() => void) | undefined;
        let detachRefresh: (() => void) | undefined;
        let refreshID = 0;
        let finishRefresh: (() => void) | undefined;
        let evictionAllowed = false;
        let reserved = false;
        let revoked = false;
        let evictionID = 0;
        const detachEvictionGuard = attachEvictionGuard?.(() =>
            !lifetime.signal.aborted && !revoked && evictionAllowed && inflight.size === 0 && !finishRefresh && !isActiveSurface()
        );
        let pendingEviction: { id: number; finish: (allowed: boolean) => void } | undefined;
        const detachEvictionPreparation = attachEvictionPreparation?.((signal) => {
            if (!port || signal.aborted || lifetime.signal.aborted || pendingEviction ||
                !evictionAllowed || inflight.size || finishRefresh || isActiveSurface()) return Promise.resolve(false);
            return new Promise<boolean>((resolve) => {
                const id = ++evictionID;
                const cancel = () => {
                    reserved = false;
                    revoked = false;
                    try { port?.postMessage({ type: "milo.surface.cancel-eviction", id }); }
                    catch { /* Port already closed. */ }
                };
                const abort = () => {
                    if (pendingEviction?.id === id) finish(false);
                    else if (reserved && evictionID === id) cancel();
                };
                const finish = (allowed: boolean) => {
                    if (pendingEviction?.id !== id) return;
                    pendingEviction = undefined;
                    const ready = allowed && !signal.aborted && !lifetime.signal.aborted &&
                        evictionAllowed && inflight.size === 0 && !finishRefresh && !isActiveSurface();
                    if (!ready) {
                        signal.removeEventListener("abort", abort);
                        cancel();
                    }
                    // Keep the abort listener after acknowledgement: the SDK may
                    // hold a reservation until disposal or the bounded timeout.
                    reserved = ready;
                    resolve(ready);
                };
                pendingEviction = { id, finish };
                signal.addEventListener("abort", abort, { once: true });
                try { port?.postMessage({ type: "milo.surface.prepare-eviction", id }); }
                catch { finish(false); }
            });
        });
        let loaded = false;
        let readyTimer: ReturnType<typeof setTimeout> | undefined;
        let handshakeTimer: ReturnType<typeof setTimeout> | undefined;
        function reveal() {
            if (documentReady || lifetime.signal.aborted) return;
            clearTimeout(readyTimer);
            clearTimeout(handshakeTimer);
            documentReady = true;
            if (import.meta.env.DEV) console.debug("Surface ready ms", performance.now() - connectedAt,
                "Surface mount ms", performance.now() - startedAt);
        }
        const fail = (reason: Failure) => {
            if (lifetime.signal.aborted) return;
            if (import.meta.env.DEV) console.warn("Milo plugin surface unavailable", reason);
            failed = reason;
            cleanup?.();
        };
        let resources: readonly ActiveResource[] = [];
        let resourcesKey = "[]";
        const stopResources = subscribeResources?.((next) => {
            const key = JSON.stringify(next);
            if (key === resourcesKey || lifetime.signal.aborted) return;
            resourcesKey = key;
            resources = next;
            if (surface.kind === "view" && lastVisible === false) resourcesDirty = true;
            else port?.postMessage({ type: "milo.resources", resources });
        });
        const stopData = subscribeData?.(() => {
            if (!lifetime.signal.aborted) port?.postMessage({ type: "milo.data.changed" });
        });
        const root = document.documentElement;
        function appearance(): Appearance {
            const style = getComputedStyle(root);
            return {
                theme: root.classList.contains("dark") ? "dark" : "light",
                locale: get(language),
                density: normalizeDensity(root.dataset.density) ?? "compact",
                colors: collectAppearanceColors((token) => style.getPropertyValue("--" + token).trim()),
            };
        }
        let last: Appearance | undefined;
        const publishAppearance = (value: Appearance) => {
            if (!port || lifetime.signal.aborted) return;
            if (JSON.stringify(last) === JSON.stringify(value)) return;
            last = value;
            port.postMessage({ type: "milo.appearance", appearance: value });
        };
        const observer = new MutationObserver(() => {
            if (port) publishAppearance(appearance());
        });
        observer.observe(root, { attributes: true, attributeFilter: ["class", "style", "data-density"] });
        const unsubscribe = language.subscribe((locale) => {
            if (last && last.locale !== locale) publishAppearance({ ...last, locale });
        });

        const connect = (event: MessageEvent) => {
            if (
                lifetime.signal.aborted ||
                !frame ||
                event.source !== frame.contentWindow ||
                event.origin !== "null" ||
                event.data?.type !== "milo.connect" ||
                event.data.version !== "1" ||
                event.data.nonce !== nonce ||
                event.ports.length !== 1 ||
                port
            )
                return;
            port = event.ports[0];
            visibilityObserver.observe(frame);
            if (visibilityAttributes) {
                for (let ancestor: HTMLElement | null = frame; ancestor; ancestor = ancestor.parentElement)
                    visibilityAttributes.observe(ancestor, { attributes: true, attributeFilter: ["inert", "hidden"] });
            }
            lastVisible = isVisible();
            connectedAt = performance.now();
            if (import.meta.env.DEV) {
                if (lastVisible) counts.active++;
                reportSurfaces();
                console.debug("Bridge connection ms", connectedAt - documentAt);
            }
            port.onmessage = ({ data }) => {
                if (lifetime.signal.aborted) return;
                if (data?.type === "milo.surface.eviction-released") {
                    if (data.id !== evictionID) return;
                    revoked = reserved;
                    pendingEviction?.finish(false);
                    return;
                }
                if (data?.type === "milo.surface.eviction-result") {
                    if (pendingEviction && data.id === pendingEviction.id)
                        pendingEviction.finish(data.allowed === true);
                    return;
                }
                if (data?.type === "milo.surface.eviction") {
                    evictionAllowed = surface.kind === "view" && data.allowed === true;
                    return;
                }
                if (data?.type === "milo.surface.coalesced") {
                    if (import.meta.env.DEV && Number.isSafeInteger(data.count) && data.count > 0)
                        console.debug("Coalesced refresh events", data.count);
                    return;
                }
                if (data?.type === "milo.surface.ready") {
                    reveal();
                    return;
                }
                if (data?.type === "milo.editor.anchor.ack") {
                    acknowledgeAnchor?.(data.id);
                    return;
                }
                if (data?.type === "milo.request.cancel") {
                    if (Number.isSafeInteger(data.id)) inflight.get(data.id)?.abort();
                    return;
                }
                if (data?.type === "milo.resources.title") {
                    updateResourceTitles?.(data.editor, data.resource, data.title, data.icon);
                    return;
                }
                if (data?.type === "milo.data.changed") {
                    dataChanged?.();
                    return;
                }
                if (data?.type === "milo.dialog.height") {
                    if (surface.kind === "dialog" && Number.isFinite(data.height) && data.height >= 80 && data.height <= 20000)
                        onDialogHeight?.(Math.round(data.height));
                    return;
                }
                if (data?.type === "milo.status.width") {
                    if (surface.kind === "statusItem" && Number.isFinite(data.pixels) && data.pixels >= 0)
                        statusWidth = Math.min(360, Math.ceil(data.pixels));
                    return;
                }
                if (data?.type === "milo.dialog.status") {
                    if (typeof data.dirty === "boolean" && typeof data.saving === "boolean") {
                        dialog?.setStatus(data.dirty, data.saving);
                        settingsPage?.setStatus?.(data.dirty, data.saving);
                    }
                    return;
                }
                if (data?.type === "milo.dialog.close") {
                    dialog?.requestClose();
                    if (settingsPage?.active) settingsPage.requestClose?.();
                    return;
                }
                if (data?.type === "milo.dialog.complete") {
                    dialog?.complete();
                    return;
                }
                // UI-only metadata: identity is captured by the host, never sent by the frame.
                if (data?.type === "milo.editor.dirty") {
                    if (surface.kind === "editor") setResourceDirty?.(data.dirty);
                    return;
                }
                if (data?.type === "milo.editor.title") {
                    if (surface.kind === "editor") setResourceTitle?.(data.title, data.icon);
                    return;
                }
                if (data?.type === "milo.editor.selection") {
                    if (surface.kind === "editor") setViewSelection?.(data.resource);
                    return;
                }
                if (data?.type === "milo.table.columns") {
                    columnPreferences.write(data.tableId, data.value);
                    return;
                }
                if (data?.type === "milo.surface.state") {
                    if (typeof data.value === "string" && data.value.length <= 2048) {
                        try { surfaceState?.write(data.value); }
                        catch { pendingEviction?.finish(false); }
                    }
                    return;
                }
                if (data?.type === "milo.view.refresh") {
                    if (typeof data.id === "string") refreshView?.(data.id);
                    return;
                }
                if (data?.type === "milo.refresh.done") {
                    if (data.id === refreshID) finishRefresh?.();
                    return;
                }
                // API v1 frames may opt in with or without completion acknowledgements.
                if (data?.type === "milo.refresh.ready") {
                    if (data.ready === true && !detachRefresh && attachRefresh) {
                        const acknowledges = data.completion === true;
                        detachRefresh = attachRefresh(() => {
                            if (lifetime.signal.aborted) return;
                            const id = ++refreshID;
                            port?.postMessage({ type: "milo.refresh", id });
                            if (!acknowledges) return;
                            return new Promise<void>((resolve) => {
                                const timeout = setTimeout(() => finishRefresh?.(), 8_000);
                                finishRefresh = () => {
                                    finishRefresh = undefined;
                                    clearTimeout(timeout);
                                    resolve();
                                };
                            });
                        });
                    } else if (data.ready === false) {
                        finishRefresh?.();
                        detachRefresh?.();
                        detachRefresh = undefined;
                    }
                    return;
                }
                if (
                    lifetime.signal.aborted ||
                    !data ||
                    typeof data !== "object" ||
                    !Number.isSafeInteger(data.id) ||
                    data.id <= 0 ||
                    typeof data.method !== "string" ||
                    ![
                        "logger.write",
                        "notify.publish",
                        "settings.theme",
                        "action.invoke",
                        "data.query",
                        "data.store.read",
                        "data.store.write",
                        "integration.discover",
                        "integration.resolve",
                        "integration.available",
                        "integration.call",
                        "file.save",
                        "browser.open",
                        "link.metadata",
                        "settings.open",
                        "resource.close",
                        "resource.status",
                        "resource.graph",
                        "resource.canonicalize",
                    ].includes(data.method) ||
                    inflight.size >= 8 ||
                    inflight.has(data.id)
                )
                    return;
                const { id, method, params } = data;
                const request = new AbortController();
                inflight.set(id, request);
                const signal = AbortSignal.any([lifetime.signal, request.signal]);
                const reply = (data: object) => {
                    if (!signal.aborted) port?.postMessage({ id, ...data });
                };
                void call(method, params, signal)
                    .then((result) => reply({ result }))
                    .catch((cause) =>
                        reply({
                            error: {
                                code: typeof cause?.code === "number" ? cause.code : -32003,
                                message: cause instanceof Error ? cause.message : "Plugin request failed",
                            },
                        })
                    )
                    .finally(() => inflight.delete(id));
            };
            const value = appearance();
            last = value;
            port.postMessage({
                type: "milo.connected",
                visible: lastVisible,
                diagnostics: import.meta.env.DEV,
                version: "1",
                surface: { ...surface, theme: value.theme, locale: value.locale },
                appearance: value,
                resources,
                surfaceState: surfaceState?.read(),
                tableColumns: columnPreferences.snapshot(),
            });
            if (settingsPage) {
                sendSection = section => port?.postMessage({ type: "milo.settings.section", section });
                if (settingsPage.section !== surface.section) sendSection(settingsPage.section);
            }
            stopAnchor = subscribeAnchor?.(anchor => {
                if (!lifetime.signal.aborted) port?.postMessage({ type: "milo.editor.anchor", anchor });
            });
        };
        const onLoad = () => {
            if (lifetime.signal.aborted) return;
            if (loaded) return fail("navigation");
            loaded = true;
            if (!documentReady && !port) {
                // A static document can render without a bridge. A connected
                // surface must finish mounting before it becomes interactive.
                readyTimer = setTimeout(() => {
                    if (!port) reveal();
                }, 1000);
            }
        };
        window.addEventListener("message", connect);
        onFrameLoad = onLoad;
        cleanup = () => {
            if (lifetime.signal.aborted) return;
            lifetime.abort();
            if (import.meta.env.DEV) {
                counts.mounted--;
                if (lastVisible) counts.active--;
                reportSurfaces();
            }
            pendingEviction?.finish(false);
            detachEvictionPreparation?.();
            detachEvictionGuard?.();
            clearTimeout(readyTimer);
            clearTimeout(handshakeTimer);
            stopResources?.();
            stopAnchor?.();
            stopData?.();
            finishRefresh?.();
            detachRefresh?.();
            detachRefresh = undefined;
            observer.disconnect();
            visibilityObserver.disconnect();
            updateVisibility = undefined;
            sendSection = undefined;
            visibilityAttributes?.disconnect();
            document.removeEventListener("visibilitychange", publishVisibility);
            unsubscribe();
            window.removeEventListener("message", connect);
            port?.close();
        };
        handshakeTimer = setTimeout(() => fail("document"), 10_000);
        void Promise.resolve().then(documentSource)
            .then((html) => {
                if (lifetime.signal.aborted) return;
                documentAt = performance.now();
                srcdoc = surfaceDocument(html, nonce, surface.kind, appearance());
                clearTimeout(handshakeTimer);
                handshakeTimer = setTimeout(() => fail("document"), 5_000);
            })
            .catch(() => fail("document"));
    }

    onMount(() => {
        start();
        return () => cleanup?.();
    });
    let onFrameLoad: () => void;
</script>

{#if failed}
    <div class="grid justify-items-start gap-2 px-3 py-2 text-xs">
        <p class="text-destructive" role="alert">{$t("plugins.surface." + failed)}</p>
        <Button size="xs" variant="outline" onclick={start}>{$t("workbench.view.retry")}</Button>
    </div>
{:else if srcdoc}
    <iframe
        bind:this={frame}
        onload={() => onFrameLoad()}
        title={$t(title)}
        {srcdoc}
        sandbox="allow-scripts allow-forms"
        referrerpolicy="no-referrer"
        style:visibility={documentReady ? undefined : "hidden"}
        style:inline-size={statusWidth === undefined ? undefined : statusWidth + "px"}
        aria-hidden={!documentReady || statusWidth === 0}
        inert={statusWidth === 0}
        class={[
            "border-0",
            surface.kind === "view" ? "bg-sidebar" : "bg-background",
            surface.kind === "view" && "min-h-40 flex-1",
            surface.kind === "statusItem" ? "h-5 w-28" : "w-full",
            (surface.kind === "editor" || surface.kind === "panel" || surface.kind === "settings" || surface.kind === "dialog") && "h-full min-h-0",
        ]}
    ></iframe>
{/if}
