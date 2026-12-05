<script lang="ts">
    import { Checkbox } from "@milo-platform/ui/checkbox";
    import { toggleSelection } from "@milo-platform/view/selection";
    import type { Summary } from "./client";
    import type { Translate } from "./i18n";
    let { value = $bindable([]), item, t, limit, disabled }: { value?: string[]; item: Summary; t: Translate; limit: number; disabled?: boolean } = $props();
</script>

<Checkbox checked={value.includes(item.id)} disabled={disabled || value.length >= limit && !value.includes(item.id)}
    aria-label={t("selectContact") + " " + item.name}
    onchange={() => { value = toggleSelection(value, item.id, limit); }} />
