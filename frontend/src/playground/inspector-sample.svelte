<script lang="ts">
    import Mail from "@lucide/svelte/icons/mail";
    import UserRound from "@lucide/svelte/icons/user-round";
    import FileText from "@lucide/svelte/icons/file-text";
    import ListTodo from "@lucide/svelte/icons/list-todo";
    import ArrowUpRight from "@lucide/svelte/icons/arrow-up-right";
    import { Button } from "@milo-platform/ui/button";
    import { Select } from "@milo-platform/ui/select";
    import { ContentHeader } from "@milo-platform/ui/section";
    import { AttributePresenter, EntityBadge, EntityDetails, EntityLink, PropertyList, PropertySection } from "@milo-platform/view/presentation";

    const samples = {
        mail: { icon: Mail, title: "A long message subject that wraps at narrow widths", status: "Unread", label: "Sender", value: "long-address@example.test" },
        contact: { icon: UserRound, title: "A contact with a long full name", status: "Organization", label: "Email", value: "contact-with-a-long-address@example.test" },
        drive: { icon: FileText, title: "A-very-long-document-filename-without-spaces.pdf", status: "File", label: "Type", value: "application/vnd.openxmlformats-officedocument.wordprocessingml.document" },
        task: { icon: ListTodo, title: "Review shared sidebar geometry", status: "In progress", label: "Priority", value: "Normal" },
    };
    const resourceID = $props.id();
    let resource = $state("task");
    let opened = $state(false);
    async function load(id: string) {
        if (id === "empty") return null;
        if (id === "error") throw new Error("Fixture error");
        return samples[id as keyof typeof samples] ?? null;
    }
</script>

<label class="grid gap-1" for={resourceID}>Inspector resource
    <Select id={resourceID} value={resource} onchange={(event) => { resource = event.currentTarget.value; opened = false; }}>
        <option value="mail">Mail</option>
        <option value="contact">Contacts</option>
        <option value="drive">Drive</option>
        <option value="task">My Tasks</option>
        <option value="empty">Empty</option>
        <option value="error">Error</option>
    </Select>
</label>
<EntityDetails {resource} {load} standalone={false} loading="Loading" empty="Select a resource" failed="Could not load details" retry="Retry">
    {#snippet children(item)}
        {@const Icon = item.icon}
        <ContentHeader variant="inspector" label="Resource" title={item.title}>
            {#snippet icon()}<Icon aria-hidden="true" />{/snippet}
            {#snippet summary()}<EntityBadge label={item.status} />{/snippet}
            {#snippet actions()}<Button variant="ghost" size="icon" aria-label="Open resource" title="Open resource" onclick={() => opened = true}><ArrowUpRight aria-hidden="true" /></Button>{/snippet}
        </ContentHeader>
        <PropertySection title="Details">
            <PropertyList stacked>
                <AttributePresenter label={item.label} text={item.value} />
                <AttributePresenter label="Related resource">
                    {#snippet value()}<EntityLink onclick={() => opened = true}>A related resource with a long title</EntityLink>{/snippet}
                </AttributePresenter>
            </PropertyList>
        </PropertySection>
        {#if opened}<p>Resource opened</p>{/if}
    {/snippet}
</EntityDetails>
