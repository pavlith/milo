<script lang="ts">
    import { onMount } from 'svelte';
    import type { AppearanceRuntime } from './appearance.svelte';
    let { appearance, report }: { appearance: AppearanceRuntime; report: (error: unknown) => void } =
        $props();
    onMount(() => appearance.themes.observeSystem(window.matchMedia('(prefers-color-scheme: dark)')));
    $effect(() => {
        void appearance.themes.loadSelected().catch((error) => {
            if (!appearance.signal.aborted && error?.name !== 'AbortError') report(error);
        });
    });
    $effect(() => appearance.updateEditorTheme());
</script>
