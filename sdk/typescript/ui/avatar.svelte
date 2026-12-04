<script lang="ts">
    import Avatar from "@milo-platform/ui/portable/avatar.svelte";
    let props: { initials: string } = $props();
</script>

<Avatar {...props} />
