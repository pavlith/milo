<script lang="ts">
    import Connection from "./connection.svelte";
    import ContactSettings from "../shared/contact-settings.svelte";
</script>
<Connection>
    {#snippet children(client, locale)}
        <ContactSettings {client} {locale} mobile />
    {/snippet}
</Connection>
