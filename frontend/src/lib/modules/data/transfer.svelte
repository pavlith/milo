<script lang="ts">
    import { onDestroy } from "svelte";
    import { language } from "$lib/i18n";
    import { Button } from "@milo-platform/ui/button";
    import { Select } from "@milo-platform/ui/select";
    import { Textarea } from "@milo-platform/ui/textarea";
    import type { Collection, PackageSummary } from "@milo-platform/plugin-ui/data";
    import { dataClient, invalidateDataCatalog, snapshot } from "./client";

    let { collections }: { collections: Collection[] } = $props();
    let ids = $state<string[]>([]);
    let payload = $state("");
    let summary = $state.raw<PackageSummary>();
    let restore = $state(false);
    let status = $state("");
    let pending = $state.raw<AbortController>();
    let ru = $derived($language === "ru");
    function reset() { summary = undefined; restore = false; status = ""; }
    function cancel() { pending?.abort(); pending = undefined; reset(); }
    onDestroy(cancel);
    async function run(op: "export" | "import" | "save" | "preview" | "restore") {
        if (pending) return;
        const task = new AbortController();
        const commit = !!summary;
        reset();
        pending = task;
        try {
            if (op === "export") {
                const text = await dataClient.exportPackage(ids, task.signal);
                task.signal.throwIfAborted();
                payload = text;
            } else if (op === "import") {
                const result = await dataClient.importPackage(payload, !commit, task.signal);
                task.signal.throwIfAborted();
                if (commit) {
                    invalidateDataCatalog();
                    payload = "";
                    status = ru ? "Коллекции импортированы" : "Collections imported";
                } else summary = result;
            } else {
                const info = await snapshot(op, task.signal);
                task.signal.throwIfAborted();
                if (!info) return;
                restore = op === "preview";
                status = (ru ? "Коллекций " : "Collections ") + info.Collections + " · v" + info.Version;
                status += " · " + info.Databases.join(", ") + " · " + new Date(info.Created).toLocaleString(ru ? "ru" : "en");
                if (op === "restore") status += ru ? " · Восстановлено в milo-restored-data" : " · Restored to milo-restored-data";
                if (op === "save") status += ru ? " · Копия сохранена" : " · Backup saved";
            }
        } catch {
            if (!task.signal.aborted) status = ru ? "Операция не выполнена. Проверьте формат, ссылки и конфликты имён или ID." : "Operation failed. Check format, links and conflicting names or IDs.";
        } finally {
            if (pending === task) pending = undefined;
        }
    }
</script>

<details>
    <summary>{ru ? "Пакеты и резервные копии" : "Packages and backups"}</summary>
    <div aria-busy={!!pending}>
        <label>{ru ? "До 16 связанных коллекций" : "Up to 16 related collections"}
            <Select multiple bind:value={ids} disabled={!!pending}>
                {#each collections.filter(c => !c.archived) as c (c.id)}<option value={c.id}>{c.name}</option>{/each}
            </Select>
        </label>
        <Button size="sm" disabled={!!pending || !!payload || !ids.length || ids.length > 16} onclick={() => run("export")}>
            {ru ? "Экспорт пакета" : "Export package"}
        </Button>
        <Textarea aria-label="JSON" placeholder={ru ? "Вставьте пакет JSON" : "Paste a JSON package"} disabled={!!pending} value={payload} oninput={e => { reset(); payload = e.currentTarget.value; }}/>
        {#if summary}
            <p>{summary.collections.join(", ")} · {ru ? "Полей" : "Fields"} {summary.fields} · {ru ? "Записей" : "Records"} {summary.records}</p>
        {/if}
        <Button size="sm" disabled={!!pending || !payload} onclick={() => run("import")}>
            {summary ? (ru ? "Подтвердить импорт" : "Confirm import") : (ru ? "Проверить пакет" : "Preview package")}
        </Button>
        <p>{ru ? "Снимок Data включает управляемые базы и модели. Настройки, секреты и внешние хранилища исключены. Выберите новое имя файла. Восстанавливайте только доверенные копии в новую папку milo-restored-data." : "Data snapshots include managed databases and models. Settings, secrets and external storage are excluded. Choose a new filename. Restore only trusted snapshots into a new milo-restored-data folder."}</p>
        <Button size="sm" variant="outline" disabled={!!pending} onclick={() => run("save")}>{ru ? "Сохранить копию" : "Save backup"}</Button>
        <Button size="sm" variant="outline" disabled={!!pending} onclick={() => run(restore ? "restore" : "preview")}>
            {restore ? (ru ? "Выбрать папку и восстановить" : "Choose folder and restore") : (ru ? "Проверить копию" : "Inspect backup")}
        </Button>
        {#if status}<p role="status">{status}</p>{/if}
        <Button size="sm" variant="ghost" onclick={() => { cancel(); payload = ""; }}>{ru ? "Отмена" : "Cancel"}</Button>
    </div>
</details>
<style>
    div, label { display: grid; min-inline-size: 0; gap: var(--milo-space-2); }
    p { overflow-wrap: anywhere; font-size: var(--milo-text-caption); }
</style>
