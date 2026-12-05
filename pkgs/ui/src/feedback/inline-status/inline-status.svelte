<script lang="ts">
    import Feedback, { type FeedbackProps } from "../feedback.svelte";

    let { tone = "muted", ...props }: FeedbackProps & { tone?: "error" | "muted" } = $props();
</script>

<Feedback role={tone === "error" ? "alert" : "status"} {...props} {tone} />
