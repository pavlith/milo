<script lang="ts">
    import { onMount, type Snippet } from "svelte";
    import { appearanceColorTokens, type AppearanceColors } from "@milo-platform/theme/appearance";
    import { connect, type Locale } from "../index";
    import "./dialog-surface.css";

    type Bridge = Awaited<ReturnType<typeof connect>>;
    let { children, failed, loading, onConnected }: {
        children: Snippet<[Bridge, Locale]>;
        failed: Snippet;
        loading: Snippet;
        onConnected?: (bridge: Bridge) => void;
    } = $props();
    let bridge = $state.raw<Bridge>();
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
        void connect().then((connected) => {
            if (!alive) { connected.close(); return; }
            close = connected.close;
            const root = document.documentElement;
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
            onConnected?.(connected);
            bridge = connected;
        }).catch(() => {
            close?.();
            if (alive) error = true;
        });
        return () => {
            alive = false;
            close?.();
            delete document.documentElement.dataset.miloSurface;
        };
    });
</script>

{#if bridge}{@render children(bridge, locale)}
{:else if error}{@render failed()}
{:else}{@render loading()}
{/if}
