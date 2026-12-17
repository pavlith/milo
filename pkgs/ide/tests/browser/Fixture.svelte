<script lang="ts">
    import Scope from './Scope.svelte';
    let mounted = $state(true);
</script>
<button onclick={() => mounted = !mounted}>Toggle scopes</button>
{#if mounted}
    <Scope name="Dark" initial="dark" />
    <Scope name="Light" initial="light" />
{/if}
