<script lang="ts">
    import { ObjectSearchBox } from "@milo-platform/view/layout";
    import ContactPresenter from "./contact-presenter.svelte";
    import { viewFor, type ContactClient, type Kind, type Summary } from "./client";
    import type { Translate } from "./i18n";
    let { client, t, kind, select, exclude = [] }: {
        client: ContactClient; t: Translate; kind?: Kind; select: (contact: Summary) => void; exclude?: string[];
    } = $props();
    function load(search: string, signal: AbortSignal) {
        return client.list({ ...viewFor("all"), search, kind: kind ?? "" }, "", signal)
            .then(({ items }) => items.filter((item) => !exclude.includes(item.id)));
    }
</script>

<ObjectSearchBox label={t(kind === "organization" ? "searchOrg" : "search")} clearLabel={t("clearSearch")} {load} {select}
    keyOf={(item) => item.id} loading={t("loading")} retry={t("retry")} failed={t("failed")} empty={t("noResults")}>
    {#snippet result(item)}<ContactPresenter value={item} />{/snippet}
</ObjectSearchBox>
