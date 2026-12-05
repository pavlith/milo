<script lang="ts">
    import { Toolbar } from "@milo-platform/ui/toolbar";
    import { Button } from "@milo-platform/ui/button";
    import { MasterDetail } from "@milo-platform/view/layout";
    import ContactCard from "./contact-card.svelte";
    import type { Contact } from "./client";
    import type { Translate } from "./i18n";
    let { keep, remove, t, busy, confirm, cancel }: {
        keep: Contact; remove: Contact; t: Translate; busy: boolean; confirm: () => void; cancel: () => void;
    } = $props();
</script>

<section class="plugin-stack" aria-label={t("compare")}>
    <p>{t("mergeHint")}</p>
    <MasterDetail>
        {#snippet master()}<strong>{t("keep")}</strong><ContactCard contact={keep} {t} />{/snippet}
        {#snippet detail()}<ContactCard contact={remove} {t} />{/snippet}
    </MasterDetail>
    <Toolbar aria-label={t("compare")}>
        <Button variant="primary" disabled={busy} onclick={confirm}>{t("merge")}</Button>
        <Button variant="outline" disabled={busy} onclick={cancel}>{t("cancel")}</Button>
    </Toolbar>
</section>
