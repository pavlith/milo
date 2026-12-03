<script lang="ts">
    let { name }: { name: "mail" | "plus" | "refresh" | "stop" | "chevron" | "inbox" | "sent" | "folder" | "trash" | "settings" } = $props();
</script>

<svg xmlns="http://www.w3.org/2000/svg" width="16" height="16" viewBox="0 0 16 16" fill="none" stroke="currentColor" stroke-width="1.25" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true" focusable="false">
    {#if name === "mail"}
        <rect x="2" y="3.5" width="12" height="9" rx="1" /><path d="m2.5 4 5.5 4.5L13.5 4" />
    {:else if name === "plus"}
        <path d="M8 3v10M3 8h10" />
    {:else if name === "refresh"}
        <path d="M13.5 7A5.5 5.5 0 0 0 4 3.8L2 6m0 0V2m0 4h4m-3.5 3A5.5 5.5 0 0 0 12 12.2l2-2.2m0 0v4m0-4h-4" />
    {:else if name === "stop"}
        <rect x="4" y="4" width="8" height="8" rx="1" />
    {:else if name === "chevron"}
        <path d="m6 3.5 4.5 4.5L6 12.5" />
    {:else if name === "inbox"}
        <path d="M2 9 4.5 3h7L14 9v4H2V9Zm0 0h3.5l1 2h3l1-2H14" />
    {:else if name === "sent"}
        <path d="m2 7 12-5-5 12-2-5-5-2Zm5 2 7-7" />
    {:else if name === "trash"}
        <path d="M3 4h10M6 4V2h4v2M4.5 4l.7 10h5.6l.7-10M7 7v4M9 7v4" />
    {:else if name === "folder"}
        <path d="M2 4h5l1.5 2H14v7H2V4Z" />
    {:else}
        <path d="m6.7 2-.4 1.7-1 .6L3.6 4l-1.3 2.2 1.2 1.3v1L2.3 9.8 3.6 12l1.7-.3 1 .6.4 1.7h2.6l.4-1.7 1-.6 1.7.3 1.3-2.2-1.2-1.3v-1l1.2-1.3L12.4 4l-1.7.3-1-.6L9.3 2H6.7Z" /><circle cx="8" cy="8" r="2" />
    {/if}
</svg>
