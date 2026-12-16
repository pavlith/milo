<script lang="ts">
    import { buttonVariants } from "@milo-platform/ui/button";
    import { DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuTrigger } from "@milo-platform/ui/dropdown-menu";
    import { NavigationItem, SidebarMenu } from "@milo-platform/ui/sidebar/navigation";
    import ContactRoundIcon from "@lucide/svelte/icons/contact-round";
    import StarIcon from "@lucide/svelte/icons/star";
    import UserRoundIcon from "@lucide/svelte/icons/user-round";
    import BuildingIcon from "@lucide/svelte/icons/building-2";
    import FolderIcon from "@lucide/svelte/icons/folder";
    import ChevronDownIcon from "@lucide/svelte/icons/chevron-down";
    import { sections } from "./client";
    import { sectionIcons } from "./section-icons";
    import type { Translate } from "./i18n";
    let { active, change, t, mobile = false, groupName }: {
        active?: string; change: (section: string) => void; t: Translate; mobile?: boolean; groupName?: string;
    } = $props();
    const desktopSections = ["all", "persons", "organizations", "favorites"] as const;
    const icons = { contact: ContactRoundIcon, star: StarIcon, user: UserRoundIcon, building: BuildingIcon, folder: FolderIcon };
    let activeSection = $derived(sections.find((section) => section === active) ?? (active?.startsWith("group:") ? "groups" : "all"));
    let currentLabel = $derived(groupName ?? t(activeSection));
</script>

{#if mobile}
    <DropdownMenu>
        <DropdownMenuTrigger class={buttonVariants({ variant: "ghost", class: "contact-section-trigger" })}
            aria-label={t("contacts") + " · " + currentLabel}>
            <span>{currentLabel}</span><ChevronDownIcon aria-hidden="true" />
        </DropdownMenuTrigger>
        <DropdownMenuContent align="start" class="contact-menu">
            {#each sections as section (section)}
                {@const Icon = icons[sectionIcons[section]]}
                <DropdownMenuItem aria-current={section === activeSection ? "page" : undefined} onSelect={() => change(section)}>
                    <Icon aria-hidden="true" />{t(section)}
                </DropdownMenuItem>
            {/each}
        </DropdownMenuContent>
    </DropdownMenu>
{:else}
    <SidebarMenu>
        {#each desktopSections as section (section)}
            {@const Icon = icons[sectionIcons[section]]}
            <li>
                <NavigationItem label={t(section)} selected={section === active} onclick={() => change(section)}>
                    {#snippet icon()}<Icon aria-hidden="true" />{/snippet}
                </NavigationItem>
            </li>
        {/each}
    </SidebarMenu>
{/if}
