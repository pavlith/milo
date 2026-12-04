<script lang="ts">
    import type { EditorRendererProps } from "@milo-platform/workbench/editors/registry";
    import Message from "../shared/message.svelte";
    import Connection from "./connection.svelte";

    let { tab }: EditorRendererProps = $props();
</script>

<Connection>
    {#snippet children(client, locale)}
        <Message {client} {locale} resource={tab.resource} mobile />
    {/snippet}
</Connection>
