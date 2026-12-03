<script lang="ts">
    import { Button } from "$lib/components/ui/button";
    import type { EditorRendererProps } from "$lib/editors/registry";
    import { t } from "$lib/i18n";
    import { getMobileContext } from "$lib/workbench/mobile/context";

    const { tab }: EditorRendererProps = $props();
    const {
        runtime: { actions, lifetime },
    } = getMobileContext();
    const screen = new AbortController();
    $effect(() => () => screen.abort());

    let name = $state("");
    let sent = $state(false);
    let sending = $state(false);

    function invoke(action: string, args?: Record<string, string>) {
        return actions.invoke({ id: "example.hello." + action, args }, "example.hello", {
            signal: AbortSignal.any([screen.signal, lifetime.signal]),
        });
    }

    async function send() {
        sending = true;
        sent = false;
        const ok = await invoke("greet", { name: name.trim() || "World" });
        if (screen.signal.aborted) return;
        sent = ok;
        sending = false;
    }
</script>

<form
    aria-label={tab.title}
    class="grid max-w-sm gap-3"
    onsubmit={(event) => {
        event.preventDefault();
        if (!sending) void send();
    }}
>
    <label class="grid gap-1">
        {$t("mobile.hello.name")}
        <input class="mobile-select ui-focus" bind:value={name} maxlength="40" placeholder="World" />
    </label>
    <div class="flex flex-wrap gap-2">
        <Button type="submit" disabled={sending}>{$t("mobile.hello.greet")}</Button>
        <Button variant="outline" type="button" onclick={() => void invoke("start-task")}>
            {$t("mobile.hello.task")}
        </Button>
    </div>
    {#if sent}<p role="status">{$t("mobile.hello.sent")}</p>{/if}
</form>
