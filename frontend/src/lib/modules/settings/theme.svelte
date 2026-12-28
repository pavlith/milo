<script lang="ts">
    import { shellThemes } from '$lib/appearance.svelte';
    import type { AppearanceRuntime } from '@pavlith/ide/appearance';
    import { usePlatform } from "$lib/platform/context";
    import { useSystemState } from "$lib/modules/system-state";
    import { preference, themeID } from "./state";
    const { settings } = useSystemState();
    const { theme } = usePlatform();
    let { appearance, restored }: { appearance: AppearanceRuntime; restored: boolean } = $props();
    let previous: string | undefined;
    $effect(() => {
        const value = preference($settings, themeID)?.value.text;
        if (!value || value === previous || !Object.hasOwn(shellThemes, value)) return;
        if (previous !== undefined || !restored) appearance.prefs.theme = shellThemes[value as keyof typeof shellThemes];
        previous = value;
    });
    $effect(() => theme.setMode(appearance.themes.getColorThemeMode()));
</script>
