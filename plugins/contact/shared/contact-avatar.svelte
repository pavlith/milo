<script lang="ts">
    import { Avatar } from "@milo-platform/ui/avatar";
    import BuildingIcon from "@lucide/svelte/icons/building-2";
    import UserIcon from "@lucide/svelte/icons/user-round";
    import type { Kind } from "./client";
    let { name, image, kind = "person" }: { name: string; image?: string; kind?: Kind } = $props();
    let initials = $derived(name.trim().split(/\s+/).slice(0, 2).map((part) => Array.from(part)[0] ?? "").join("").toUpperCase());
</script>

{#if image && /^[A-Za-z0-9+/]+={0,2}$/.test(image)}
    <img class="contact-avatar" src={"data:image/jpeg;base64," + image} alt="" />
{:else}
    {#if kind === "organization" || !initials}
        <span class="milo-ui-avatar" aria-hidden="true">
            {#if kind === "organization"}<BuildingIcon />{:else}<UserIcon />{/if}
        </span>
    {:else}
        <Avatar {initials} />
    {/if}
{/if}
