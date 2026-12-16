<script lang="ts">
    import { untrack } from "svelte";
    import { Button } from "@milo-platform/ui/button";
    import { ResourcePicker, type ResourcePickerSelection } from "@milo-platform/view/resources";
    import type { CollectionClient } from "./collections";
    import { translator, type Locale } from "./i18n";

    let { client, locale, target, exclude = "", single, selected, disabled, onChange, onOpen }: {
        client: CollectionClient; locale: Locale; target?: string; exclude?: string;
        single: boolean; selected: readonly string[]; disabled: boolean;
        onChange: (ids: string[]) => void; onOpen?: (id: string) => void;
    } = $props();
    let t = $derived(translator(locale));
    let titles = $state.raw<Record<string, string>>({});
    const provider = "document-target";

    async function load(_provider: typeof provider, query: string, cursor: string, signal: AbortSignal) {
        const collectionID = target;
        if (!collectionID) {
            const page = await client.list(query, cursor, signal);
            return { items: page.items.map(item => ({ id: item.id, label: item.title })), next: page.next };
        }
        const collection = await client.get(collectionID, signal);
        const separator = cursor.indexOf(":");
        if (!collection || (cursor && cursor.slice(0, separator) !== String(collection.revision))) {
            throw Error("Collection revision changed");
        }
        const page = await client.records(collection, query, cursor.slice(separator + 1), signal);
        return {
            items: page.items.filter(item => item.id !== exclude).map(item => ({ id: item.id, label: item.title })),
            next: page.next ? collection.revision + ":" + page.next : "",
        };
    }

    function change(values: ResourcePickerSelection<typeof provider>[]) {
        titles = { ...titles, ...Object.fromEntries(values.map(({ item }) => [item.id, item.label])) };
        onChange(values.map(({ item }) => item.id));
    }

    $effect(() => {
        const source = client, collectionID = target;
        const missing = selected.filter(id => !untrack(() => titles[id]));
        const request = new AbortController();
        void Promise.all(missing.map(async id => {
            try {
                const item = collectionID ? await source.record(id, request.signal) : await source.get(id, request.signal);
                if (!request.signal.aborted && item?.id === id) titles = { ...titles, [id]: item.title };
            } catch {
                // A missing label still allows the user to remove the selection.
            }
        }));
        return () => request.abort();
    });
</script>

{#key target}
    <ResourcePicker local={[provider]} browse {load} {locale} {disabled}
        labels={{ type: target ? t("relationPick") : t("relationTarget"),
            search: target ? t("relationRecordSearch") : t("collectionSearch"),
            find: t("find"), loading: t("loading"), failed: t("collectionFailed"), empty: t("collectionEmpty"),
            noProviders: t("collectionEmpty"), retry: t("retry"), cancel: t("cancel"), more: t("more"),
            selected: t("relationSelected"), remove: t("remove") }}
        selection={{ selected: selected.map((id): ResourcePickerSelection<typeof provider> => ({ provider, item: { id, label: titles[id] ?? id } })),
            limit: single ? 1 : 32, replace: single, change }}>
        {#snippet selectedAction(value)}
            {#if onOpen}
                <Button size="sm" variant="ghost" {disabled} onclick={() => onOpen?.(value.item.id)}>{t("relationOpen")}</Button>
            {/if}
        {/snippet}
    </ResourcePicker>
{/key}
