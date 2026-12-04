<script lang="ts">
    import type { EditorRendererProps } from "@milo-platform/workbench/editors/registry";
    import { t } from "$lib/i18n";

    let { tab }: EditorRendererProps = $props();
</script>

<section aria-label={$t(tab.title)} class="mx-auto w-full max-w-2xl p-4 @sm/editor:p-8">
    <h1 class="text-2xl font-semibold">Milo</h1>
    <p class="text-muted-foreground mt-3 text-sm">{$t("workbench.welcome.description")}</p>
</section>
