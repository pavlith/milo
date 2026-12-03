<script lang="ts">
    import { Button } from "$lib/components/ui/button";
    import { t } from "$lib/i18n";
    import { getMobileContext } from "$lib/workbench/mobile/context";

    const {
        runtime: { actions, lifetime },
    } = getMobileContext();
</script>

<Button
    class="self-start"
    onclick={() =>
        void actions.invoke({ id: "example.hello.open" }, "example.hello", {
            signal: lifetime.signal,
        })}
>
    {$t("mobile.hello.open")}
</Button>
