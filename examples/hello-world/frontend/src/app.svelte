<script lang="ts">
    import { Input } from "@milo-platform/ui/input";
    import { connect, type Locale } from "@milo-platform/extension-ui";
    import { onMount } from "svelte";
    import Button from "@milo-platform/extension-ui/ui/button.svelte";

    import { translator, type GreetingLabel } from "../../i18n";

    type Bridge = Awaited<ReturnType<typeof connect>>;
    let bridge = $state.raw<Bridge>();
    let name = $state("");
    let locale = $state<Locale>("en");
    let t = $derived(translator(locale));
    let message = $state<GreetingLabel>();
    let recipient = $state("");
    let sending = $state(false);

    onMount(() => {
        let alive = true;
        void connect()
            .then((connected) => {
                if (!alive) {
                    connected.close();
                    return;
                }
                locale = connected.surface.locale;
                connected.onLocale((value) => { document.documentElement.lang = locale = value; });
                connected.onAppearance(({ theme }) => document.documentElement.classList.toggle("dark", theme === "dark"));
                bridge = connected;
            })
            .catch(() => {
                if (alive) message = "connectFailed";
            });
        return () => {
            alive = false;
            bridge?.close();
        };
    });

    async function sendGreeting() {
        sending = true;
        message = undefined;
        recipient = name.trim();
        try {
            const sent = await bridge?.invoke({ id: "example.hello.greet", args: recipient ? { name: recipient } : undefined });
            message = sent ? "sent" : "sendFailed";
        } catch {
            message = "sendFailed";
        } finally {
            sending = false;
        }
    }

    async function openEditor() {
        try {
            await bridge?.invoke({ id: "example.hello.open" });
        } catch {
            message = "openFailed";
        }
    }
</script>

{#if bridge?.surface.kind === "statusItem"}
    <button class="block h-5 truncate px-1 text-xs underline-offset-2 hover:underline" onclick={openEditor}>
        {t("name")}
    </button>
{:else if bridge?.surface.kind === "view"}
    <section class="grid justify-items-start gap-2 p-3 text-sm">
        <p>{t("intro")}</p>
        <Button variant="primary" onclick={openEditor}>{t("open")}</Button>
        {#if message}<p role="status">{message && t(message, recipient || t("placeholder"))}</p>{/if}
    </section>
{:else if bridge?.surface.kind === "editor"}
    <form
        class="grid max-w-sm justify-items-start gap-3 p-5"
        onsubmit={(event) => {
            event.preventDefault();
            if (!sending) void sendGreeting();
        }}
    >
        <h1 class="text-xl font-semibold">{t("name")}</h1>
        <label class="grid w-full gap-1 text-sm">
            {t("recipient")}
            <Input bind:value={name} maxlength={40} placeholder={t("placeholder")} />
        </label>
        <Button variant="primary" type="submit" disabled={sending}>{t("send")}</Button>
        <p class="text-sm" role="status">{message && t(message, recipient || t("placeholder"))}</p>
    </form>
{:else if message}
    <p class="p-3 text-sm" role="alert">{message && t(message, recipient || t("placeholder"))}</p>
{/if}
