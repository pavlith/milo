<script lang="ts">
    import { onMount } from "svelte";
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
        owner,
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
        onDialogHeight,
        subscribeData,
        dataChanged,
        updateResourceTitles,
        call,
    }: {
        title: DisplayText;
        owner: string;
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
    // Allow local submit handlers in the sandbox. CSP blocks form navigation.
    const policy = [
        "default-src 'none'",
        "script-src 'unsafe-inline'",
        "style-src 'unsafe-inline'",
        "img-src data:",
        "font-src data:",
        "base-uri 'none'",
        "form-action 'none'",
    ].join("; ");

    function start() {
        cleanup?.();
        failed = undefined;
        statusWidth = undefined;
        srcdoc = undefined;
        documentReady = false;
        const lifetime = new AbortController();
        const nonce = Array.from(crypto.getRandomValues(new Uint8Array(24)), (byte) =>
            byte.toString(16).padStart(2, "0")
        ).join("");
        const inflight = new Map<number, AbortController>();
        let port: MessagePort | undefined;
        let lastVisible: boolean | undefined;
        const isActiveSurface = () => !!frame && frame.getClientRects().length > 0 && !frame.closest("[inert]");
        const isVisible = () => !document.hidden && isActiveSurface();
        const publishVisibility = () => {
            if (!port || lifetime.signal.aborted) return;
            const visible = isVisible();
            if (visible === lastVisible) return;
            lastVisible = visible;
            port.postMessage({ type: "milo.surface.visibility", visible });
        };
        const visibilityObserver = new ResizeObserver(publishVisibility);
        const visibilityAttributes = new MutationObserver(publishVisibility);
        document.addEventListener("visibilitychange", publishVisibility);
        let stopAnchor: (() => void) | undefined;
        let detachRefresh: (() => void) | undefined;
        let refreshID = 0;
        let finishRefresh: (() => void) | undefined;
        let evictionAllowed = false;
        const detachEvictionGuard = attachEvictionGuard?.(() =>
            !lifetime.signal.aborted && evictionAllowed && inflight.size === 0 && !finishRefresh
        );
        let evictionID = 0;
        let pendingEviction: { id: number; finish: (allowed: boolean) => void } | undefined;
        const detachEvictionPreparation = attachEvictionPreparation?.((signal) => {
            if (!port || signal.aborted || lifetime.signal.aborted || pendingEviction ||
                !evictionAllowed || inflight.size || finishRefresh || isActiveSurface()) return Promise.resolve(false);
            return new Promise<boolean>((resolve) => {
                const id = ++evictionID;
                const cancel = () => {
                    try { port?.postMessage({ type: "milo.surface.cancel-eviction", id }); }
                    catch { /* Port already closed. */ }
                };
                const abort = () => { cancel(); finish(false); };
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
                    resolve(ready);
                };
                pendingEviction = { id, finish };
                signal.addEventListener("abort", abort, { once: true });
                try { port?.postMessage({ type: "milo.surface.prepare-eviction", id }); }
                catch { finish(false); }
            });
        });
        let loads = 0;
        let readyTimer: ReturnType<typeof setTimeout> | undefined;
        let handshakeTimer: ReturnType<typeof setTimeout> | undefined;
        const diagnostic = (reason: Failure | "handshake") => {
            // Do not log raw bridge errors, session tokens or plugin payloads.
            console.warn("Milo plugin surface unavailable", { owner, id: surface.id, kind: surface.kind, reason });
        };
        const fail = (reason: Failure) => {
            if (lifetime.signal.aborted) return;
            diagnostic(reason);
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
            port?.postMessage({ type: "milo.resources", resources });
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
                loads > 1 ||
                port
            )
                return;
            port = event.ports[0];
            visibilityObserver.observe(frame);
            for (let ancestor: HTMLElement | null = frame; ancestor; ancestor = ancestor.parentElement)
                visibilityAttributes.observe(ancestor, { attributes: true, attributeFilter: ["inert", "hidden", "style", "class"] });
            lastVisible = isVisible();
            clearTimeout(handshakeTimer);
            port.onmessage = ({ data }) => {
                if (lifetime.signal.aborted) return;
                if (data?.type === "milo.surface.eviction-result") {
                    if (pendingEviction && data.id === pendingEviction.id)
                        pendingEviction.finish(data.allowed === true);
                    return;
                }
                if (data?.type === "milo.surface.eviction") {
                    evictionAllowed = surface.kind === "view" && data.allowed === true;
                    return;
                }
                if (data?.type === "milo.surface.ready") {
                    clearTimeout(readyTimer);
                    documentReady = true;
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
                    if (typeof data.dirty === "boolean" && typeof data.saving === "boolean")
                        dialog?.setStatus(data.dirty, data.saving);
                    return;
                }
                if (data?.type === "milo.dialog.close") {
                    dialog?.requestClose();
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
                    if (typeof data.value === "string" && data.value.length <= 2048)
                        surfaceState?.write(data.value);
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
                version: "1",
                surface: { ...surface, theme: value.theme, locale: value.locale },
                appearance: value,
                resources,
                surfaceState: surfaceState?.read(),
                tableColumns: columnPreferences.snapshot(),
            });
            stopAnchor = subscribeAnchor?.(anchor => {
                if (!lifetime.signal.aborted) port?.postMessage({ type: "milo.editor.anchor", anchor });
            });
        };
        const loaded = () => {
            if (lifetime.signal.aborted) return;
            loads++;
            if (loads > 1) fail("navigation");
            else if (!documentReady) {
                // Older or static surfaces may not send the readiness signal.
                readyTimer = setTimeout(() => {
                    if (!lifetime.signal.aborted) documentReady = true;
                }, 1000);
            }
        };
        window.addEventListener("message", connect);
        onFrameLoad = loaded;
        cleanup = () => {
            if (lifetime.signal.aborted) return;
            lifetime.abort();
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
            visibilityAttributes.disconnect();
            document.removeEventListener("visibilitychange", publishVisibility);
            unsubscribe();
            window.removeEventListener("message", connect);
            port?.close();
        };
        void documentSource()
            .then((html) => {
                if (lifetime.signal.aborted) return;
                const initial = appearance();
                const background = initial.colors[surface.kind === "view" ? "sidebar" : "background"] ?? "";
                const safeBackground = CSS.supports("color", background) && !/[<>{};]/.test(background)
                    ? background : initial.theme === "dark" ? "#18181b" : "#ffffff";
                // Bootstrap semantic colors before the SDK connects. Values are
                // validated by collectAppearanceColors; reject HTML/CSS delimiters too.
                const tokens = Object.entries(initial.colors)
                    .filter(([, value]) => typeof value === "string" && !/[<>{};]/.test(value))
                    .map(([name, value]) => "--" + name + ":" + value)
                    .join(";");
                srcdoc = `<!doctype html><meta charset="utf-8"><meta http-equiv="Content-Security-Policy" content="${policy}"><meta name="milo-bridge" content="${nonce}"><style>html{color-scheme:${initial.theme};background-color:${safeBackground};${tokens}}</style>${html}`;
                // Static legacy frontends may never connect. Diagnose a missing
                // handshake without imposing a new mandatory SDK requirement.
                handshakeTimer = setTimeout(() => {
                    if (!port && !lifetime.signal.aborted) diagnostic("handshake");
                }, 5_000);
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
