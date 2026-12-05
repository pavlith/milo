<script lang="ts">
    import { onMount, untrack } from "svelte";
    import { Button } from "@milo-platform/ui/button";
    import { NavigationItem } from "@milo-platform/ui/sidebar/navigation";
    import ContactsTabs from "../../shared/contacts-tabs.svelte";
    import { type ContactClient, type Group } from "../../shared/client";
    import { translator, type Locale } from "../../shared/i18n";
    let { client, locale, active, onRefresh }: {
        client: ContactClient; locale: Locale; active?: string; onRefresh: (fn: () => void) => () => void;
    } = $props();
    let t = $derived(translator(locale));
    let groups = $state.raw<Group[]>([]);
    let failed = $state(false);
    let revision = 0;
    async function refresh() {
        const current = ++revision;
        try {
            const result = await client.groups();
            if (current === revision) { groups = result; failed = false; }
        } catch { if (current === revision) failed = true; }
    }
    function browse(section: string) {
        void client.browse(section).catch(() => { failed = true; });
    }
    $effect(() => {
        active;
        untrack(() => void refresh());
    });
    onMount(() => {
        const release = onRefresh(refresh);
        return () => { revision++; release(); };
    });
</script>

<div class="plugin-page contact-sidebar plugin-stack">
    <ContactsTabs {active} {t} change={browse} />
    {#if groups.length}
        <ul class="plugin-stack">
            {#each groups as group (group.id)}
                <li><NavigationItem label={group.name} selected={active === "group:" + group.id}
                    onclick={() => browse("group:" + group.id)} /></li>
            {/each}
        </ul>
    {/if}
    {#if failed}<p role="alert">{t("failed")}</p><Button variant="outline" onclick={refresh}>{t("retry")}</Button>{/if}
</div>
