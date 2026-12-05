<script lang="ts">
    import { onMount, type Snippet } from "svelte";
    import { getMobileContext } from "./context";
    import { connectMobilePlugin, type MobilePluginConnection } from "./plugin-client";
    import type { Locale } from "$lib/i18n";

    let { owner, children, failed, loading }: {
        owner: string; children: Snippet<[MobilePluginConnection, Locale]>;
        failed: Snippet<[Locale, () => void]>; loading: Snippet<[Locale]>;
    } = $props();
    const context = getMobileContext();
    const { locale, runtime } = context;
    const scope = new AbortController();
    const signal = AbortSignal.any([runtime.lifetime.signal, scope.signal]);
    let connection = $state.raw<MobilePluginConnection>();
    let error = $state(false);

    async function connect() {
        error = false;
        try {
            const result = await connectMobilePlugin(context, owner, signal);
            if (!signal.aborted) connection = result;
        } catch { if (!signal.aborted) error = true; }
    }

    onMount(() => {
        void connect();
        return () => scope.abort();
    });
</script>

{#if connection}{@render children(connection, $locale)}
{:else if error}{@render failed($locale, connect)}
{:else}{@render loading($locale)}
{/if}
