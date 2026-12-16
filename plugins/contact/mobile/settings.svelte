<script lang="ts">
    import type { SettingsPageProps } from "@milo-platform/workbench/contributions";
    import Connection from "./connection.svelte";
    import ContactSettings from "../shared/contact-settings.svelte";
    let { section }: SettingsPageProps = $props();
</script>
<Connection>
    {#snippet children(client, locale)}
        {#key section}
            <ContactSettings {client} {locale} mobile />
        {/key}
    {/snippet}
</Connection>
