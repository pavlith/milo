<script lang="ts" generics="T">
    import type { Snippet } from "svelte";
    import { resolvePresenter, type PresenterCatalog } from "./presenters.ts";
    let { value, kind, presenters, fallback }: {
        value: T;
        kind: string;
        presenters: PresenterCatalog<T>;
        fallback?: Snippet<[T]>;
    } = $props();
    let Presenter = $derived(resolvePresenter(presenters, kind));
</script>

{#if Presenter}
    <Presenter {value} />
{:else}
    {@render fallback?.(value)}
{/if}
