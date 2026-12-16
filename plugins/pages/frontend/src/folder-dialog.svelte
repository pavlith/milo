<script lang="ts">
    import { onMount } from "svelte";
    import { FormField, ModalForm } from "@milo-platform/ui/form-field";
    import { InlineStatus } from "@milo-platform/ui/inline-status";
    import { Input } from "@milo-platform/ui/input";
    import { validTreeTitle, type DocumentClient } from "./client";
    import type { translator } from "./i18n";

    let { client, t, onStatus, saved, cancel }: {
        client: DocumentClient;
        t: ReturnType<typeof translator>;
        onStatus: (dirty: boolean, busy: boolean) => void;
        saved: () => void;
        cancel: () => void;
    } = $props();
    let title = $state("");
    let busy = $state(false);
    let failed = $state(false);
    let input = $state<HTMLInputElement | null>(null);
    let disabled = $derived(busy || !validTreeTitle(title));

    onMount(() => { input?.focus(); });
    $effect(() => onStatus(!!title, busy));

    async function submit(event: SubmitEvent) {
        event.preventDefault();
        if (disabled) return;
        busy = true;
        failed = false;
        onStatus(true, true);
        try {
            await client.createTreeEntry("folder", "", title.trim());
            saved();
        } catch { failed = true; }
        finally { busy = false; }
    }
</script>

{#snippet feedback()}
    <InlineStatus tone="error" message={t("treeFailed")} />
{/snippet}

<ModalForm feedback={failed ? feedback : undefined} {submit} {cancel}
    saveLabel={t("treeNewFolder")} cancelLabel={t("cancel")} {disabled} {busy}>
    <FormField label={t("treeFolderName")} required disabled={busy}>
        {#snippet children(control)}<Input {...control} maxlength={220} bind:ref={input} bind:value={title} />{/snippet}
    </FormField>
</ModalForm>
