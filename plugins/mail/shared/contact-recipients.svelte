<script lang="ts">
    import { ObjectSearchBox } from "@milo-platform/view/layout";
    import { ErrorState } from "@milo-platform/ui/error-state";
    import { Button } from "@milo-platform/ui/button";
    import type { ContactRecipients, ContactRecipient } from "./contact-recipients";
    import type { Translate } from "./i18n";
    import { recipientText, replaceRecipient } from "./recipients";

    let { api, t, value, change, active, mobile = false }: {
        api: ContactRecipients; t: Translate; value: string; change: (value: string) => void; active: boolean; mobile?: boolean;
    } = $props();
    let picker = $state(false);
    let completed = $state("");
    let selected = $state<ContactRecipient[]>([]);
    let failed = $state(false);
    let term = $derived(value.split(",").at(-1)?.trim() ?? "");
    const load = (search: string, signal: AbortSignal) => api.search(search, signal);
    const keyOf = (item: ContactRecipient) => item.id + ":" + item.email;
    function apply(next: string) {
        if (new TextEncoder().encode(next).length > 512) { failed = true; return; }
        failed = false;
        completed = next;
        change(next);
        picker = false;
        selected = [];
    }
</script>

{#if active && !picker && value !== completed}
    <ObjectSearchBox label={t("contactRecipients")} query={term} showInput={false} minimum={2} {load} {keyOf}
        empty="" failed={t("contactsUnavailable")} select={(item) => apply(replaceRecipient(value, item.email))}>
        {#snippet result(item)}{item.name} · {item.email}{/snippet}
    </ObjectSearchBox>
{/if}
<Button variant="ghost" aria-expanded={picker} onclick={() => { picker = !picker; }} >{t("contactRecipients")}</Button>
{#if picker}
    <div class="mail-stack">
        <ObjectSearchBox label={t("searchContacts")} clearLabel={t("clearSearch")} minimum={2} {load} {keyOf}
            selection={mobile ? undefined : {
                items: selected, label: (item) => item.name, removeLabel: (item) => t("removeRecipient") + " " + item.name,
                remove: (item) => { selected = selected.filter((current) => current !== item); },
            }}
            loading={mobile ? undefined : t("loading")}
            retry={mobile ? undefined : t("retry")}
            empty={t("noContactsFound")} failed={t("contactsUnavailable")} select={(item) => {
                if (!selected.some((current) => current.email.toLowerCase() === item.email.toLowerCase()))
                    selected = [...selected, item];
            }}>
            {#snippet result(item)}{item.name} · {item.email}{/snippet}
        </ObjectSearchBox>
        {#if mobile}<div class="mail-flex">
            {#each selected as item (keyOf(item))}
                <Button variant="outline" aria-label={t("removeRecipient") + " " + item.name}
                    onclick={() => { selected = selected.filter((current) => current !== item); }}>{item.name} ×</Button>
            {/each}
        </div>{/if}
        <Button variant="outline" disabled={!selected.length} onclick={() => apply(recipientText(value, selected.map((item) => item.email)))}>
            {t("addRecipients")}
        </Button>
    </div>
{/if}
{#if failed}<ErrorState class="mail-error" message={t("draftLimit")} />{/if}
