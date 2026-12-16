<script lang="ts">
    import { onMount, untrack } from "svelte";
    import { Button } from "@milo-platform/ui/button";
    import { InlineStatus } from "@milo-platform/ui/inline-status";
    import { ErrorState } from "@milo-platform/ui/error-state";
    import { FormField, ModalForm } from "@milo-platform/ui/form-field";
    import { Input } from "@milo-platform/ui/input";
    import type { ContactClient, Group } from "./client";
    import type { Translate } from "./i18n";

    let { client, group, t, saved, cancel, onStatus }: {
        client: ContactClient; group: Group; t: Translate; saved: (id: string, name: string) => void; cancel: () => void;
        onStatus?: (dirty: boolean, busy: boolean) => void;
    } = $props();
    let name = $state(untrack(() => group.name));
    let busy = $state(false);
    let failed = $state(false);
    let input = $state<HTMLInputElement | null>(null);
    const encoder = new TextEncoder();
    let validLength = $derived(encoder.encode(name.trim()).length <= 120);
    let dirty = $derived(name !== group.name);
    let disabled = $derived(busy || !name.trim() || !validLength || (!!onStatus && !dirty));

    onMount(() => input?.focus());
    $effect(() => onStatus?.(dirty, busy));

    async function save(event: SubmitEvent) {
        event.preventDefault();
        if (disabled) return;
        failed = false;
        busy = true;
        onStatus?.(dirty, true);
        try {
            await client.saveGroup({ ...group, name: name.trim() });
            saved(group.id, name.trim());
        } catch { failed = true; }
        finally { busy = false; }
    }
</script>

{#snippet fields()}
    <FormField label={t("groupName")} required disabled={busy} error={!validLength ? t("invalidFields") : undefined}>
        {#snippet children(control)}
            <Input {...control} maxlength={120} bind:ref={input} bind:value={name} />
        {/snippet}
    </FormField>
    {#if failed && !onStatus}<ErrorState message={t("groupSaveFailed")} />{/if}
{/snippet}

{#if onStatus}
    {#snippet feedback()}
        <InlineStatus tone="error" message={t("groupSaveFailed")} />
    {/snippet}
    <ModalForm feedback={failed ? feedback : undefined} submit={save} {cancel} saveLabel={t(group.revision ? "saveChanges" : "createEntry")}
        cancelLabel={t("cancel")} {disabled} {busy}>
        <div class="grid gap-3">
            {@render fields()}
        </div>
    </ModalForm>
{:else}
    <form class="contact-group-form" onsubmit={save}>
        {@render fields()}
        <div class="contact-group-form-actions">
            <Button type="submit" variant="primary" size="sm" {disabled}>{t("saveGroup")}</Button>
            <Button variant="ghost" size="sm" disabled={busy} onclick={cancel}>{t("cancel")}</Button>
        </div>
    </form>
{/if}
