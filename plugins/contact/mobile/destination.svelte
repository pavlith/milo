<script lang="ts" module>
    const directoryStates = new WeakMap<object, { session: string; value: string }>();
</script>

<script lang="ts">
    import { getMobileContext } from "$lib/workbench/mobile/context";
    import Connection from "./connection.svelte";
    import ContactList from "../shared/contact-list.svelte";

    const { runtime } = getMobileContext();
    function initialState(session: string) {
        const saved = directoryStates.get(runtime);
        return saved?.session === session ? saved.value : undefined;
    }
</script>

<Connection>
    {#snippet children(client, locale, session)}
        <ContactList {client} {locale} mobile presentation={{
            initial: initialState(session),
            save: (value) => directoryStates.set(runtime, { session, value }),
        }} />
    {/snippet}
</Connection>
