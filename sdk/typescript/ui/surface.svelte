<script module lang="ts">
    import type { ActiveResource, Surface } from "../index";

    export interface SurfaceContext {
        surface: Surface;
        resources: readonly ActiveResource[];
    }
</script>

<script lang="ts">
    import { onMount, tick, type Snippet } from "svelte";
    import { appearanceColorTokens, type AppearanceColors } from "@milo-platform/theme/appearance";
    import { ErrorState } from "@milo-platform/ui/error-state";
    import { LoadingState } from "@milo-platform/ui/loading-state";
    import { connect, type Locale, type PluginBridge } from "../index";
    import "./dialog-surface.css";

    let { children, feedback, failed, loading, onConnected }: {
        children: Snippet<[PluginBridge, Locale, SurfaceContext]>;
        feedback?: { loading: string; failed: string; class?: string };
        failed?: Snippet;
        loading?: Snippet;
        onConnected?: (bridge: PluginBridge) => void | (() => void);
    } = $props();
    let bridge = $state.raw<PluginBridge>();
    let context = $state.raw<SurfaceContext>();
    let locale = $state<Locale>("en");
    let error = $state(false);

    // The host owns the dialog chrome and viewport cap; the iframe reports only
    // the intrinsic form height, including the footer.
    $effect(() => {
        if (!bridge || bridge.surface.kind !== "dialog") return;
        const connected = bridge;
        const root = document.body;
        let frame = 0;
        let previous = 0;
        const measure = () => {
            cancelAnimationFrame(frame);
            frame = requestAnimationFrame(() => {
                const body = root.querySelector<HTMLElement>('[data-slot="modal-body"]');
                const footer = root.querySelector<HTMLElement>('[data-slot="modal-footer"]');
                if (!body || !footer) return;
                // scrollHeight stays stable while the user scrolls inside the form.
                // Measure the content wrapper rather than the viewport-sized body.
                const bodyStyle = getComputedStyle(body);
                const verticalPadding = (Number.parseFloat(bodyStyle.paddingTop) || 0) +
                    (Number.parseFloat(bodyStyle.paddingBottom) || 0);
                const contentHeight = Math.max(
                    0,
                    ...Array.from(body.children, (child) =>
                        (child as HTMLElement).scrollHeight || child.getBoundingClientRect().height),
                );
                const preferred = Math.ceil(contentHeight + verticalPadding +
                    footer.getBoundingClientRect().height);
                if (preferred >= 80 && preferred !== previous) {
                    previous = preferred;
                    connected.setDialogHeight(preferred);
                }
            });
        };
        const resize = new ResizeObserver(measure);
        const observeParts = () => {
            resize.observe(root);
            const body = root.querySelector<HTMLElement>('[data-slot="modal-body"]');
            const footer = root.querySelector<HTMLElement>('[data-slot="modal-footer"]');
            if (body) for (const child of body.children) resize.observe(child);
            if (footer) resize.observe(footer);
        };
        observeParts();
        const mutation = new MutationObserver(() => { observeParts(); measure(); });
        mutation.observe(root, { childList: true, subtree: true, characterData: true });
        measure();
        return () => {
            cancelAnimationFrame(frame);
            resize.disconnect();
            mutation.disconnect();
        };
    });


    onMount(() => {
        let alive = true;
        let close: (() => void) | undefined;
        let cleanup: void | (() => void);
        let restoreAppearance: (() => void) | undefined;
        function release() {
            try { cleanup?.(); }
            finally {
                close?.();
                restoreAppearance?.();
                cleanup = close = restoreAppearance = undefined;
            }
        }
        void connect().then((connected) => {
            if (!alive) { connected.close(); return; }
            close = connected.close;
            const root = document.documentElement;
            const original = {
                surface: root.getAttribute("data-milo-surface"),
                density: root.getAttribute("data-density"),
                lang: root.getAttribute("lang"),
                dark: root.classList.contains("dark"),
            };
            const originalColors = new Map(appearanceColorTokens.map((token) => {
                const name = "--" + token;
                return [name, [root.style.getPropertyValue(name), root.style.getPropertyPriority(name)] as const];
            }));
            restoreAppearance = () => {
                for (const [attribute, value] of [
                    ["data-milo-surface", original.surface], ["data-density", original.density], ["lang", original.lang],
                ] as const) {
                    if (value === null) root.removeAttribute(attribute);
                    else root.setAttribute(attribute, value);
                }
                root.classList.toggle("dark", original.dark);
                for (const [name, [value, priority]] of originalColors) {
                    if (value) root.style.setProperty(name, value, priority);
                    else root.style.removeProperty(name);
                }
            };
            root.dataset.miloSurface = connected.surface.kind;
            let appliedColors: AppearanceColors = {};
            connected.onAppearance(({ theme, density = "compact", colors, locale: language }) => {
                locale = language;
                root.lang = language;
                root.classList.toggle("dark", theme === "dark");
                root.dataset.density = density;
                for (const token of appearanceColorTokens) {
                    const value = colors[token];
                    if (value === appliedColors[token]) continue;
                    if (value) root.style.setProperty("--" + token, value);
                    else root.style.removeProperty("--" + token);
                }
                appliedColors = colors;
            });
            connected.onResources((resources) => { context = { surface: connected.surface, resources }; });
            if (connected.surface.kind === "settings") connected.onRefresh(() => {
                if (alive && context) context = { ...context, surface: { ...connected.surface } };
            });
            cleanup = onConnected?.(connected);
            bridge = connected;
            void tick().then(() => { if (alive) connected.markReady(); });
        }).catch(() => {
            release();
            if (alive) error = true;
        });
        return () => {
            alive = false;
            release();
        };
    });
</script>

{#if bridge && context}
    {@render children(bridge, locale, context)}
{:else if error}
    {#if failed}{@render failed()}
    {:else if feedback}<ErrorState class={feedback.class} message={feedback.failed} />
    {/if}
{:else}
    {#if loading}{@render loading()}
    {:else if feedback}<LoadingState class={feedback.class} message={feedback.loading} />
    {/if}
{/if}
