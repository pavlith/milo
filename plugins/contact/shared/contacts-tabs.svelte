<script lang="ts">
    import { FilterButton } from "@milo-platform/view/filters";
    import { NavigationItem } from "@milo-platform/ui/sidebar/navigation";
    import { sections } from "./client";
    import type { Translate } from "./i18n";
    let { active, change, t, mobile = false }: {
        active?: string; change: (section: string) => void; t: Translate; mobile?: boolean;
    } = $props();
</script>

<nav class="contact-tabs" aria-label={t("contacts")}>
    {#each sections as section (section)}
        {@const selected = section === active || (section === "groups" && !!active?.startsWith("group:"))}
        {#if mobile}
            <FilterButton label={t(section)} active={selected} onclick={() => change(section)} />
        {:else}
            <NavigationItem label={t(section)} selected={selected && !active?.startsWith("group:")} onclick={() => change(section)} />
        {/if}
    {/each}
</nav>
