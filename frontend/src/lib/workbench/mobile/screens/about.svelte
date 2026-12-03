<script lang="ts">
    import { t } from "$lib/i18n";
    import { version } from "../../../../../package.json";
    import { getMobileContext } from "../context";

    const { diagnostics } = getMobileContext();
</script>

<section class="mobile-panel grid gap-2 p-4">
    <h2 class="text-(length:--mobile-heading) font-semibold">{$t("mobile.app")}</h2>
    <p>{$t("mobile.about.description")}</p>
    <p class="text-muted-foreground">{$t("mobile.version", $diagnostics.info?.version ?? version)}</p>
</section>
