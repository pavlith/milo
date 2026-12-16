<script lang="ts">
    import { onMount } from "svelte";
    import { InlineStatus } from "@milo-platform/ui/inline-status";
    import { FormField, ModalForm } from "@milo-platform/ui/form-field";
    import { Input } from "@milo-platform/ui/input";
    import type { DriveClient } from "../../shared/client";
    import type { Translate } from "../../shared/i18n";

    let { client, t, onStatus, saved, cancel }: {
        client: DriveClient;
        t: Translate;
        onStatus: (dirty: boolean, busy: boolean) => void;
        saved: () => Promise<void>;
        cancel: () => void;
    } = $props();
    let name = $state("");
    let busy = $state(false);
    let failed = $state(false);
    let input = $state<HTMLInputElement | null>(null);
    let disabled = $derived(busy || !name.trim());

    onMount(() => { input?.focus(); });
    $effect(() => onStatus(!!name, busy));

    async function save(event: SubmitEvent) {
        event.preventDefault();
        if (disabled) return;
        failed = false;
        busy = true;
        onStatus(true, true);
        try {
            await client.folder("", name.trim());
            await saved();
        } catch { failed = true; }
        finally { busy = false; }
    }
</script>

{#snippet feedback()}
    <InlineStatus tone="error" message={t("actionFailed")} />
{/snippet}

<ModalForm feedback={failed ? feedback : undefined} submit={save} {cancel} saveLabel={t("save")}
    cancelLabel={t("cancel")} {disabled} {busy}>
    <FormField label={t("name")} description={t("home")} required disabled={busy}>
        {#snippet children(control)}<Input {...control} maxlength={240} bind:ref={input} bind:value={name} />{/snippet}
    </FormField>
</ModalForm>
