<script lang="ts">
    import { onMount } from "svelte";
    import Button from "@milo-platform/extension-ui/ui/button.svelte";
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
    onMount(() => {
        void refresh();
        const release = onRefresh(refresh);
        return () => { revision++; release(); };
    });
</script>

<div class="contact-page contact-sidebar contact-stack">
    <ContactsTabs {active} {t} change={browse} />
    {#if groups.length}
        <ul class="contact-stack">
            {#each groups as group (group.id)}
                <li><Button variant="ghost" aria-current={active === "group:" + group.id ? "page" : undefined}
                    onclick={() => browse("group:" + group.id)}>{group.name}</Button></li>
            {/each}
        </ul>
    {/if}
    {#if failed}<p role="alert">{t("failed")}</p><Button onclick={refresh}>{t("retry")}</Button>{/if}
</div>
