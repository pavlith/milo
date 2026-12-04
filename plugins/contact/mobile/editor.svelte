<script lang="ts">
    import type { EditorRendererProps } from "@milo-platform/workbench/editors/registry";
    import { getMobileContext } from "$lib/workbench/mobile/context";
    import Connection from "./connection.svelte";
    import ContactEditor from "../shared/contact-editor.svelte";
    let { tab }: EditorRendererProps = $props();
    const { runtime } = getMobileContext();
</script>

<Connection>
    {#snippet children(client, locale)}
        {#if tab.resource}
            <ContactEditor resource={tab.resource} {client} {locale} mobile
                onDirty={(value) => runtime.manager.setResourceDirty(tab, value)}
                onTitle={(value) => runtime.manager.setResourceTitle(tab, value)} />
        {/if}
    {/snippet}
</Connection>
