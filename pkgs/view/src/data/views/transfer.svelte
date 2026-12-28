<script lang="ts">
    import { onDestroy } from "svelte";
    import { Button } from "@milo-platform/ui/button";
    import { Textarea } from "@milo-platform/ui/textarea";
    import type { CollectionSchema, CollectionMutation, DataRecord, DataStoreClient } from "@milo-platform/data-contract/data";
    import { exportRows, importRows } from "./transfer";
    let { schema, rows, client, locale, changed, disabled }: {
        schema: CollectionSchema; rows: DataRecord[]; client: DataStoreClient; locale: "en" | "ru";
        changed: () => void; disabled: boolean;
    } = $props();
    let text = $state("");
    let preview = $state.raw<CollectionMutation>();
    let pending = $state.raw<AbortController>();
    let failed = $state(false), saved = $state(false);
    const ru = $derived(locale === "ru");
    function reset() { preview = undefined; failed = saved = false; }
    function cancel() { pending?.abort(); pending = undefined; reset(); }
    onDestroy(cancel);
    async function run() {
        if (pending || disabled || schema.collection.archived) return;
        const task = new AbortController();
        pending = task;
        failed = saved = false;
        try {
            if (preview) {
                await client.mutateCollections([preview], task.signal);
                preview = undefined;
                saved = true;
                text = "";
                changed();
            } else {
                const batch = importRows(schema, text);
                await client.previewCollections([batch], task.signal);
                task.signal.throwIfAborted();
                preview = batch;
            }
        } catch {
            if (!task.signal.aborted) { failed = true; preview = undefined; }
        } finally {
            if (pending === task) pending = undefined;
        }
    }
</script>

<details>
    <summary>{ru ? "Импорт и экспорт JSON" : "JSON import and export"}</summary>
    <p>{ru ? "До 100 новых записей. Вставьте массив объектов с названиями полей или пакет этой схемы с уникальными ID." : "Up to 100 new records. Paste an array keyed by field name or a package for this schema with unique IDs."}</p>
    <Textarea aria-label="JSON" disabled={!!pending} value={text} oninput={event => { reset(); text = event.currentTarget.value; }}/>
    <Button size="sm" disabled={disabled || !!pending || !rows.length || !!text} onclick={() => { reset(); text = exportRows(schema, rows); }}>
        {ru ? "Экспорт страницы со всеми полями" : "Export page with all fields"}
    </Button>
    <Button size="sm" disabled={disabled || !!pending || !text || schema.collection.archived} onclick={run}>
        {preview ? (ru ? "Создать записи" : "Create records") + " (" + preview.operations.length + ")" : (ru ? "Проверить импорт" : "Preview import")}
    </Button>
    {#if !pending || !preview}
        <Button size="sm" variant="ghost" onclick={() => { cancel(); text = ""; }}>{ru ? "Отмена" : "Cancel"}</Button>
    {/if}
    {#if failed}<p role="alert">{ru ? "Проверьте поля, ID и версию схемы." : "Check the fields, IDs and schema version."}</p>{/if}
    {#if saved}<p role="status">{ru ? "Записи созданы" : "Records created"}</p>{/if}
</details>
