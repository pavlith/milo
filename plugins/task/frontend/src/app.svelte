<script lang="ts">
    import Surface from "@milo-platform/extension-ui/ui/surface.svelte";
    import Button from "@milo-platform/extension-ui/ui/button.svelte";
    import TaskList from "../../shared/task-list.svelte";
    import TaskEditor from "../../shared/task-editor.svelte";
    import { statuses, taskClient } from "../../shared/client";
    import { translator } from "../../shared/i18n";
</script>

<Surface>
    {#snippet children(bridge, locale)}
        {@const client = taskClient(bridge)}
        {@const t = translator(locale)}
        {#if bridge.surface.kind === "view"}
            <div class="plugin-page plugin-tabs">
                <Button variant="ghost" onclick={() => client.browse()}>{t("all")}</Button>
                {#each statuses as status (status)}<Button variant="ghost" onclick={() => client.browse(status)}>{t(status)}</Button>{/each}
                <Button variant="primary" onclick={() => client.create()}>{t("new")}</Button>
            </div>
        {:else if bridge.surface.id === "pavlith.task.browser"}
            <TaskList {client} {locale} resource={bridge.surface.resource} onTitle={bridge.setResourceTitle} />
        {:else if bridge.surface.resource}
            <TaskEditor {client} {locale} resource={bridge.surface.resource}
                onDirty={bridge.setResourceDirty} onTitle={bridge.setResourceTitle} />
        {/if}
    {/snippet}
    {#snippet loading()}<p class="plugin-page" role="status">{translator("en")("loading")}</p>{/snippet}
    {#snippet failed()}<p class="plugin-page" role="alert">{translator("en")("failed")}</p>{/snippet}
</Surface>
