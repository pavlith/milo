<script lang="ts">
    import EmptyState from "./empty-state.svelte";
    import type { FeedbackProps } from "../feedback.svelte";
    let props: FeedbackProps = $props();
</script>

<EmptyState role="status" {...props} />
