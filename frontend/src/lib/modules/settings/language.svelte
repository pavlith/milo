<script lang="ts">
    import { onMount } from "svelte";
    import { setLanguagePreference, startLanguage } from "$lib/i18n";
    import { useSystemState } from "$lib/modules/system-state";
    import { languageID } from "./ids";
    import { preference } from "./state";

    const { settings } = useSystemState();
    onMount(startLanguage);
    $effect(() => {
        if ($settings.status === "ready") setLanguagePreference(preference($settings, languageID)?.value.text);
    });
</script>
