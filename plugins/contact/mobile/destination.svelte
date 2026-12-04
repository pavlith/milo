<script lang="ts">
    import Connection from "./connection.svelte";
    import ContactList from "../shared/contact-list.svelte";
</script>

<Connection>
    {#snippet children(client, locale)}
        <ContactList {client} {locale} mobile />
    {/snippet}
</Connection>
