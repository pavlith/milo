<script lang="ts">
    import Feedback, { type FeedbackProps } from "../feedback.svelte";

    let props: FeedbackProps = $props();
</script>

<Feedback role="status" {...props} tone="muted" />
