<script lang="ts">
    import type { Snippet } from "svelte";
    import Feedback, { type FeedbackProps } from "../feedback.svelte";

    let { retry, action, ...props }: FeedbackProps & { retry?: Snippet } = $props();
</script>

<Feedback role="alert" {...props} action={retry ?? action} tone="error" />
