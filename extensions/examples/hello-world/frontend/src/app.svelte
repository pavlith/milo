<script lang="ts">
    import { connect } from "@milo-platform/extension-ui";
    import { onMount } from "svelte";
    import Button from "./ui/button.svelte";

    type Bridge = Awaited<ReturnType<typeof connect>>;
    let bridge = $state.raw<Bridge>();
    let name = $state("");
    let message = $state("");
    let sending = $state(false);

    onMount(() => {
        let alive = true;
        void connect()
            .then((connected) => {
                if (!alive) {
                    connected.close();
                    return;
                }
                document.documentElement.classList.toggle("dark", connected.surface.theme === "dark");
                bridge = connected;
            })
            .catch((error) => {
                if (alive) message = String(error);
            });
        return () => {
            alive = false;
            bridge?.close();
        };
    });

    async function sendGreeting() {
        sending = true;
        message = "";
        const recipient = name.trim() || "World";
        try {
            const sent = await bridge?.invoke({ id: "example.hello.greet", args: { name: recipient } });
            message = sent ? `Greeting sent to ${recipient}.` : "The backend did not send a greeting.";
        } catch (error) {
            message = String(error);
        } finally {
            sending = false;
        }
    }

    async function openEditor() {
        try {
            await bridge?.invoke({ id: "example.hello.open" });
        } catch (error) {
            message = String(error);
        }
    }
</script>

{#if bridge?.surface.kind === "statusItem"}
    <button class="block h-5 truncate px-1 text-xs underline-offset-2 hover:underline" onclick={openEditor}>
        Hello World
    </button>
{:else if bridge?.surface.kind === "view"}
    <section class="grid justify-items-start gap-2 p-3 text-sm">
        <p>Send a greeting from the Hello World extension.</p>
        <Button onclick={openEditor}>Open Hello World</Button>
        {#if message}<p role="status">{message}</p>{/if}
    </section>
{:else if bridge?.surface.kind === "editor"}
    <form
        class="grid max-w-sm justify-items-start gap-3 p-5"
        onsubmit={(event) => {
            event.preventDefault();
            if (!sending) void sendGreeting();
        }}
    >
        <h1 class="text-xl font-semibold">Hello World</h1>
        <label class="grid w-full gap-1 text-sm">
            Name
            <input class="rounded-md border border-current p-2" bind:value={name} maxlength="40" placeholder="World" />
        </label>
        <Button type="submit" disabled={sending}>Send greeting</Button>
        <p class="text-sm" role="status">{message}</p>
    </form>
{:else if message}
    <p class="p-3 text-sm" role="alert">{message}</p>
{/if}
