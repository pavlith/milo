<script lang="ts">
    import { SelectionCheckbox } from "@milo-platform/view/selection-toolbar";
    import type { Summary } from "./client";
    import type { Translate } from "./i18n";
    let { value = $bindable([]), item, t, limit, disabled }: { value?: string[]; item: Summary; t: Translate; limit: number; disabled?: boolean } = $props();
</script>

<SelectionCheckbox bind:value id={item.id} label={t("selectContact") + " " + item.name} {limit} {disabled} />
