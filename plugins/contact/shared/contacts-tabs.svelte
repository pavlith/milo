<script lang="ts">
    import FilterButton from "@milo-platform/view/filter-button.svelte";
    import { sections } from "./client";
    import type { Translate } from "./i18n";
    let { active, change, t }: { active?: string; change: (section: string) => void; t: Translate } = $props();
</script>

<nav class="contact-tabs" aria-label={t("contacts")}>
    {#each sections as section (section)}
        <FilterButton label={t(section)} active={section === active} onclick={() => change(section)} />
    {/each}
</nav>
