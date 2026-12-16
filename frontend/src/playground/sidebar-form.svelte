<script lang="ts">
    import { FormField, ModalForm } from "@milo-platform/ui/form-field";
    import { Input } from "@milo-platform/ui/input";
    import { Textarea } from "@milo-platform/ui/textarea";
    import type { DialogProps } from "@milo-platform/workbench/contributions";

    let { setStatus, requestClose, complete }: DialogProps = $props();
    let name = $state("");
    let notes = $state("");
    $effect(() => setStatus(!!(name || notes), false));
</script>

<ModalForm saveLabel="Create" cancelLabel="Cancel" disabled={!name.trim()} busy={false} cancel={requestClose}
    submit={(event) => { event.preventDefault(); complete(); }}>
    <div class="grid gap-3">
        <FormField label="Name" required>
            {#snippet children(control)}<Input {...control} bind:value={name} />{/snippet}
        </FormField>
        <FormField label="Notes">
            {#snippet children(control)}<Textarea {...control} bind:value={notes} rows={6} />{/snippet}
        </FormField>
    </div>
</ModalForm>
