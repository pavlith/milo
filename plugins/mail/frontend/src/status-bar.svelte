<script lang="ts">
    import { untrack } from "svelte";
    import type { Locale, MailClient } from "../../shared/client";
    import { jobLabel, translator } from "../../shared/i18n";
    import { observeStatus } from "../../shared/status.svelte";

    let { client, locale }: { client: MailClient; locale: Locale } = $props();
    const status = observeStatus(untrack(() => client));
    let t = $derived(translator(locale));
    let label = $derived(
        status.unavailable
            ? t("statusFailed")
            : t(jobLabel(status.current?.kind === "sync" ? status.current : undefined))
    );
    let caption = $derived(status.current?.kind === "sync" ? label : t("mail"));
</script>

<p class="mail-ui milo-form mail-status-bar mail-inline-status mail-muted" role="status" title={label}>{caption}</p>
