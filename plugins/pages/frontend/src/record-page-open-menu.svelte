<script lang="ts">
    import { Button } from "@milo-platform/ui/button";
    import { DropdownMenu, DropdownMenuTrigger, DropdownMenuContent, DropdownMenuItem } from "@milo-platform/ui/dropdown-menu";
    import type { RecordPagePlacement } from "./record-page-navigation";
    import { translator, type Locale } from "./i18n";

    let { locale, disabled = false, size = "sm", onOpen, onDuplicate }: {
        locale: Locale; disabled?: boolean; size?: "xs" | "sm";
        onOpen: (placement: RecordPagePlacement) => void; onDuplicate?: () => void;
    } = $props();
    let t = $derived(translator(locale));
</script>

<DropdownMenu>
    <DropdownMenuTrigger>
        {#snippet child({props})}
            <Button {...props} {size} variant="ghost" {disabled}>{t("recordPageOpen")} ▾</Button>
        {/snippet}
    </DropdownMenuTrigger>
    <DropdownMenuContent align="end">
        <DropdownMenuItem {disabled} onSelect={() => onOpen("full")}>{t("recordPageFull")}</DropdownMenuItem>
        <DropdownMenuItem {disabled} onSelect={() => onOpen("beside")}>{t("recordPageBeside")}</DropdownMenuItem>
        <DropdownMenuItem {disabled} onSelect={() => onOpen("center")}>{t("recordPageCenter")}</DropdownMenuItem>
        {#if onDuplicate}<DropdownMenuItem {disabled} onSelect={() => onDuplicate?.()}>{t("recordDuplicate")}</DropdownMenuItem>{/if}
    </DropdownMenuContent>
</DropdownMenu>
