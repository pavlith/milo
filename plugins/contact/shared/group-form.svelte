<script lang="ts">
    import { onMount } from "svelte";
    import { Button } from "@milo-platform/ui/button";
    import { ErrorState } from "@milo-platform/ui/error-state";
    import { FormField } from "@milo-platform/ui/form-field";
    import { Input } from "@milo-platform/ui/input";
    import type { ContactClient, Group } from "./client";
    import type { Translate } from "./i18n";

    let { client, group, t, saved, cancel }: {
        client: ContactClient; group: Group; t: Translate; saved: (id: string) => void; cancel: () => void;
    } = $props();
    let name = $state("");
    let busy = $state(false);
    let failed = $state(false);
    let input = $state<HTMLInputElement | null>(null);

    onMount(() => {
        name = group.name;
        input?.focus();
    });

    async function save(event: SubmitEvent) {
        event.preventDefault();
        const value = name.trim();
        if (!value || busy) return;
        failed = false;
        busy = true;
        try {
            await client.saveGroup({ ...group, name: value });
            saved(group.id);
        } catch { failed = true; }
        finally { busy = false; }
    }
</script>

<form class="contact-group-form" onsubmit={save}>
    <FormField label={t("groupName")} required disabled={busy}>
        {#snippet children(control)}
            <Input {...control} maxlength={120} bind:ref={input} bind:value={name} />
        {/snippet}
    </FormField>
    {#if failed}<ErrorState message={t("groupSaveFailed")} />{/if}
    <div class="contact-group-form-actions">
        <Button type="submit" variant="primary" size="sm" disabled={busy || !name.trim()}>{t("saveGroup")}</Button>
        <Button variant="ghost" size="sm" disabled={busy} onclick={cancel}>{t("cancel")}</Button>
    </div>
</form>
