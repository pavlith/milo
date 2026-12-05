<script lang="ts">
    import { onMount, type Snippet } from "svelte";
    import { appearanceColorTokens, type AppearanceColors } from "@milo-platform/theme/appearance";
    import { connect, type Locale } from "../index";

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

    onMount(() => {
        let alive = true;
        let close: (() => void) | undefined;
        void connect().then((connected) => {
            if (!alive) { connected.close(); return; }
            close = connected.close;
            const root = document.documentElement;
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
        return () => { alive = false; close?.(); };
    });
</script>

{#if bridge}{@render children(bridge, locale)}
{:else if error}{@render failed()}
{:else}{@render loading()}
{/if}
