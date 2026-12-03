<script lang="ts">
    import CircleAlert from "@lucide/svelte/icons/circle-alert";
    import LoaderCircle from "@lucide/svelte/icons/loader-circle";
    import Search from "@lucide/svelte/icons/search";

    let { state, message }: { state: "loading" | "empty" | "error"; message: string } = $props();
    let Icon = $derived(state === "loading" ? LoaderCircle : state === "error" ? CircleAlert : Search);
</script>

<div class="mobile-panel mobile-state" data-state={state} role={state === "error" ? "alert" : "status"}>
    <Icon class="mt-0.5 size-4 shrink-0" aria-hidden="true" />
    <p>{message}</p>
</div>
