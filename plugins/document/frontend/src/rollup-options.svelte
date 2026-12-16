<script lang="ts">
    import { Input } from "@milo-platform/ui/input";
    import { rollupOperations, type Rollup, type CollectionRelation, type CollectionProperty, type CollectionClient, type RollupOperation } from "./collections";
    import { translator, type Locale } from "./i18n";
    let { client, locale, relations, rollup, disabled, onChange }: {
        client: CollectionClient; locale: Locale; relations: readonly CollectionRelation[];
        rollup: Rollup; disabled: boolean; onChange: (value: Rollup) => void;
    } = $props();
    let t = $derived(translator(locale));
    let target = $derived(relations.find(r => r.id === rollup.relationId)?.targetCollectionId ?? "");
    let properties = $state.raw<CollectionProperty[]>([]);
    let busy = $state(false);
    let failed = $state(false);
    let operationLabels = $derived({count:t("rollupCount"),sum:t("rollupSum"),avg:t("rollupAvg"),min:t("rollupMin"),max:t("rollupMax"),count_true:t("rollupCountTrue"),percent_true:t("rollupPercentTrue"),count_unique:t("rollupCountUnique")});
    let compatible = $derived(properties.filter(p => rollup.operation === "count_unique" ||
        (["sum","avg","min","max"].includes(rollup.operation) && p.kind === "number") ||
        (["count_true","percent_true"].includes(rollup.operation) && p.kind === "checkbox")));
    $effect(() => {
        const id = target;
        properties = []; failed = false; busy = false;
        if (!id) return;
        const request = new AbortController();
        busy = true;
        void client.get(id,request.signal).then(item => {
            if (request.signal.aborted) return;
            if (!item) { failed = true; return; }
            properties = item.properties;
        }).catch(() => { if (!request.signal.aborted) failed = true; }).finally(() => { if (!request.signal.aborted) busy = false; });
        return () => request.abort();
    });
    function update(patch: Partial<Rollup>) { onChange({...rollup,...patch}); }
</script>
<label>{t("rollupName")}
    <Input value={rollup.name} oninput={(event) => update({name:event.currentTarget.value})} maxlength={120} {disabled} />
</label>
<label>{t("rollupRelation")}
    <select value={rollup.relationId} {disabled} onchange={(event) => update({relationId:event.currentTarget.value,propertyId:""})}>
        <option value="">{t("viewNone")}</option>
        {#if rollup.relationId && !relations.some(r => r.id === rollup.relationId)}
            <option value={rollup.relationId} disabled>{t("rollupInvalid")}</option>
        {/if}
        {#each relations as relation (relation.id)}<option value={relation.id}>{relation.name}</option>{/each}
    </select>
</label>
<label>{t("rollupOperation")}
    <select value={rollup.operation} {disabled} onchange={(event) => update({operation:event.currentTarget.value as RollupOperation,propertyId:""})}>
        {#each rollupOperations as operation (operation)}<option value={operation}>{operationLabels[operation]}</option>{/each}
    </select>
</label>
{#if rollup.operation !== "count"}
    <label>{t("rollupProperty")}
        <select value={rollup.propertyId} disabled={disabled || busy || failed} onchange={(event) => update({propertyId:event.currentTarget.value})}>
            <option value="">{t("viewNone")}</option>
            {#if rollup.propertyId && !compatible.some(p => p.id === rollup.propertyId)}
                <option value={rollup.propertyId} disabled>{t("rollupInvalid")}</option>
            {/if}
            {#each compatible as property (property.id)}<option value={property.id}>{property.name}</option>{/each}
        </select>
    </label>
{/if}
{#if busy}<p role="status">{t("loading")}</p>{/if}
{#if failed}<p role="alert">{t("collectionFailed")}</p>{/if}
<style>
    label { display: grid; gap: var(--milo-space-1); }
    select { border: var(--milo-border-width) solid var(--border); background: var(--background); color: var(--foreground); padding: var(--milo-space-2); }
</style>
