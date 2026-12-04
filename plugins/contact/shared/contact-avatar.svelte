<script lang="ts">
    import Avatar from "@milo-platform/extension-ui/ui/avatar.svelte";
    let { name, image }: { name: string; image?: string } = $props();
    let initials = $derived(name.trim().split(/\s+/).slice(0, 2).map((part) => Array.from(part)[0] ?? "").join("").toUpperCase());
</script>

{#if image && /^[A-Za-z0-9+/]+={0,2}$/.test(image)}
    <img class="contact-avatar" src={"data:image/jpeg;base64," + image} alt="" />
{:else}
    <Avatar {initials} />
{/if}
