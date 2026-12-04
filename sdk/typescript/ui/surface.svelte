<script lang="ts">
    import { onMount, type Snippet } from "svelte";
    import { colorTokens, connect, type Locale } from "../index";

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
            connected.onLocale((value) => {
                locale = value;
                document.documentElement.lang = value;
            });
            connected.onAppearance(({ theme, colors }) => {
                const root = document.documentElement;
                root.classList.toggle("dark", theme === "dark");
                for (const token of colorTokens) {
                    const value = colors[token];
                    if (value) root.style.setProperty("--" + token, value);
                    else root.style.removeProperty("--" + token);
                }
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
