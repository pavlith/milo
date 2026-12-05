<script lang="ts">
    import { Checkbox } from "@milo-platform/ui/checkbox";
    import { toggleSelection } from "@milo-platform/view/selection";
    import type { Summary } from "./client";
    import type { Translate } from "./i18n";
    let { value = $bindable([]), item, t }: { value?: string[]; item: Summary; t: Translate } = $props();
</script>

<Checkbox checked={value.includes(item.id)} disabled={value.length >= 24 && !value.includes(item.id)}
    aria-label={t("selectContact") + " " + item.name}
    onchange={() => { value = toggleSelection(value, item.id, 24); }} />
