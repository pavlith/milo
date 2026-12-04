<script lang="ts">
    import type { SettingsPageProps } from "@milo-platform/workbench/contributions";
    import Accounts from "../accounts.svelte";
    import Connection from "./connection.svelte";

    let { section }: SettingsPageProps = $props();
</script>

<Connection>
    {#snippet children(client, locale)}
        <Accounts {client} {locale} {section} mobile />
    {/snippet}
</Connection>
