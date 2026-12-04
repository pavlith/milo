<script lang="ts">
    import Button from "@milo-platform/extension-ui/ui/button.svelte";
    import MasterDetail from "@milo-platform/view/master-detail.svelte";
    import ContactCard from "./contact-card.svelte";
    import type { Contact } from "./client";
    import type { Translate } from "./i18n";
    let { keep, remove, t, confirm, cancel }: {
        keep: Contact; remove: Contact; t: Translate; confirm: () => void; cancel: () => void;
    } = $props();
</script>

<section class="contact-stack" aria-label={t("compare")}>
    <p>{t("mergeHint")}</p>
    <MasterDetail>
        {#snippet master()}<strong>{t("keep")}</strong><ContactCard contact={keep} {t} />{/snippet}
        {#snippet detail()}<ContactCard contact={remove} {t} />{/snippet}
    </MasterDetail>
    <div class="contact-row">
        <Button variant="primary" onclick={confirm}>{t("merge")}</Button>
        <Button onclick={cancel}>{t("cancel")}</Button>
    </div>
</section>
