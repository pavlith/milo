<script lang="ts">
    import EditorComposites from './EditorComposites.svelte';
    import Composites from './Composites.svelte';
    import Scope from './Scope.svelte';
    let mounted = $state(true);
</script>

<button onclick={() => (mounted = !mounted)}>Toggle scopes</button>
{#if mounted}
    <Scope name="Dark" initial="dark" />
    <Scope name="Light" initial="light" />
{/if}

<Composites />

<EditorComposites />
