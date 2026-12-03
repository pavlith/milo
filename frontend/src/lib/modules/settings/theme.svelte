<script lang="ts">
    import { usePlatform } from "$lib/platform/context";
    import { normalizeTheme } from "$lib/platform/environment";
    import { useSystemState } from "$lib/modules/system-state";
    import { preference, themeID } from "./state";
    const { settings } = useSystemState();

    const { theme } = usePlatform();
    $effect(() => theme.setMode(normalizeTheme(preference($settings, themeID)?.value.text)));
</script>
