<script lang="ts">
    import { Button } from "$lib/components/ui/button";
    import { getMobileContext } from "$lib/workbench/mobile/context";

    const { runtime: { actions, lifetime } } = getMobileContext();
</script>

<Button class="self-start" onclick={() => void actions.invoke({ id: "pavlith.mail.open" }, "pavlith.mail", { signal: lifetime.signal })}>
    Open Mail
</Button>
