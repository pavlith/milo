<script lang="ts">
    import type { EditorRendererProps } from "@milo-platform/workbench/editors/registry";
    import { Button } from "@milo-platform/ui/button";
    import { actionIDs } from "@milo-platform/workbench/actions/ids";
    import { translator } from "../i18n";
    import { getMobileContext } from "$lib/workbench/mobile/context";


    const { tab }: EditorRendererProps = $props();
    const {
        locale,
        runtime: { actions, lifetime },
    } = getMobileContext();
    let t = $derived(translator($locale));
    const screen = new AbortController();
    $effect(() => () => screen.abort());

    let name = $state("");
    let sent = $state<boolean>();
    let recipient = $state("");
    let sending = $state(false);

    const signal = AbortSignal.any([screen.signal, lifetime.signal]);

    function invoke(action: string, args?: Record<string, string>) {
        return actions.invoke({ id: "example.hello." + action, args }, "example.hello", {
            signal,
        });
    }

    async function startTask() {
        if ((await invoke("start-task")) && !signal.aborted) {
            await actions.invoke({ id: actionIDs.tasks }, "example.hello", { signal });
        }
    }

    async function send() {
        sending = true;
        sent = undefined;
        recipient = name.trim();
        const ok = await invoke("greet", recipient ? { name: recipient } : undefined);
        if (signal.aborted) return;
        sent = ok;
        sending = false;
    }
</script>

<form
    aria-label={t("name")}
    class="grid max-w-sm gap-3"
    onsubmit={(event) => {
        event.preventDefault();
        if (!sending) void send();
    }}
>
    <label class="grid gap-1">
        {t("recipient")}
        <input class="mobile-select ui-focus" bind:value={name} maxlength="40" placeholder={t("placeholder")} />
    </label>
    <div class="flex flex-wrap gap-2">
        <Button type="submit" disabled={sending}>{t("send")}</Button>
        <Button variant="outline" type="button" onclick={() => void startTask()}>
            {t("startTask")}
        </Button>
    </div>
    {#if sent !== undefined}<p role="status">{t(sent ? "sent" : "sendFailed", recipient || t("placeholder"))}</p>{/if}
</form>
