<script lang="ts">
    import { SearchInput } from "@milo-platform/ui/search-input";
    import { useWorkbenchPresentation } from "../../shared/components/context";
    const { translate: t } = useWorkbenchPresentation();

    let {
        value = $bindable(""),
        label,
        placeholder = label,
    }: {
        value?: string;
        label: string;
        placeholder?: string;
    } = $props();
</script>

<SearchInput {value} {label} {placeholder} clearLabel={$t("settings.clearSearch")}
    class="mobile-search-input" maxlength={256} autocomplete="off" enterkeyhint="search"
    change={(next) => value = next} />
