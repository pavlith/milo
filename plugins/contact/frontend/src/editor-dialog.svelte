<script lang="ts">
    import { onMount } from "svelte";
    import { Button } from "@milo-platform/ui/button";
    import ModalBody from "@milo-platform/ui/modal-body";
    import { LoadingState } from "@milo-platform/ui/loading-state";
    import { ErrorState } from "@milo-platform/ui/error-state";
    import type { Surface } from "@milo-platform/plugin-ui";
    import ContactForm from "../../shared/contact-form.svelte";
    import GroupForm from "../../shared/group-form.svelte";
    import { blank, newID, type Contact, type ContactClient, type Group } from "../../shared/client";
    import { translator, type Locale } from "../../shared/i18n";

    let { client, locale, surface, onStatus, saved, cancel }: {
        client: ContactClient; locale: Locale; surface: Surface;
        onStatus: (dirty: boolean, busy: boolean) => void; saved: (id: string, name: string, group: boolean) => void; cancel: () => void;
    } = $props();

    let t = $derived(translator(locale));
    let contact = $state.raw<Contact>();
    let group = $state.raw<Group>();
    let groups = $state.raw<Group[]>([]);
    let organization = $state("");
    let loading = $state(true);
    let failed = $state(false);
    let alive = true;

    async function load() {
        loading = true;
        failed = false;
        try {
            const { id, resource } = surface;
            if (id.endsWith("-group-dialog")) {
                const value = resource ? (await client.groups()).find((item) => item.id === resource)
                    : { id: newID(), revision: 0, name: "" };
                if (!value) throw new Error("Group unavailable");
                if (alive) group = value;
            } else {
                const [value, collection] = await Promise.all([
                    resource ? client.get(resource)
                        : blank(newID(), id.endsWith("-organization-dialog") ? "organization" : "person"),
                    client.groups(),
                ]);
                if (!value) throw new Error("Contact unavailable");
                const parent = value.organization ? await client.get(value.organization) : undefined;
                if (alive) {
                    organization = parent?.name ?? "";
                    groups = collection;
                    contact = value;
                }
            }
        } catch { if (alive) failed = true; }
        finally { if (alive) loading = false; }
    }

    onMount(() => {
        void load();
        return () => { alive = false; };
    });
</script>

{#if loading}
    <ModalBody><LoadingState message={t("loading")} /></ModalBody>
{:else if failed}
    <ModalBody>
        <ErrorState message={t("failed")}>
            {#snippet retry()}<Button variant="outline" onclick={load}>{t("retry")}</Button>{/snippet}
        </ErrorState>
    </ModalBody>
{:else if contact}
    <ContactForm modal initial={contact} initialOrganization={organization} {groups} {client} {t} {onStatus} saved={({ id, name }) => saved(id, name, false)} {cancel} />
{:else if group}
    <GroupForm {client} {group} {t} {onStatus} saved={(id, name) => saved(id, name, true)} {cancel} />
{/if}
