<script lang="ts">
    import Connection from "./connection.svelte";
    import Mailbox from "./mailbox.svelte";
</script>

<Connection>
    {#snippet children(client, locale, view)}
        <Mailbox {client} {locale} {view} />
    {/snippet}
</Connection>
