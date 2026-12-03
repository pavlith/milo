<script lang="ts">
    import { Button } from "$lib/components/ui/button";
    import { translator } from "../i18n";
    import { getMobileContext } from "$lib/workbench/mobile/context";

    const {
        locale,
        runtime: { actions, lifetime },
    } = getMobileContext();
    let t = $derived(translator($locale));
</script>

<Button
    class="self-start"
    onclick={() =>
        void actions.invoke({ id: "example.hello.open" }, "example.hello", {
            signal: lifetime.signal,
        })}
>
    {t("open")}
</Button>
