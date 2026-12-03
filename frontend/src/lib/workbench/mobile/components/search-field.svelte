<script lang="ts">
    import Search from "@lucide/svelte/icons/search";
    import * as InputGroup from "$lib/components/ui/input-group";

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

<InputGroup.Root class="min-h-(--mobile-touch)">
    <InputGroup.Addon><Search class="size-5" aria-hidden="true" /></InputGroup.Addon>
    <InputGroup.Input
        type="search"
        class="mobile-search-input min-h-(--mobile-touch) text-(length:--mobile-input)"
        bind:value
        maxlength={256}
        autocomplete="off"
        enterkeyhint="search"
        aria-label={label}
        {placeholder}
    />
</InputGroup.Root>
