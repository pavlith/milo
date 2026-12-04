<script lang="ts">
    import { onMount, type Snippet } from "svelte";
    import { getMobileContext } from "$lib/workbench/mobile/context";
    import { withSignal } from "$lib/modules/backend-catalog";
    import { nativeContactMail } from "$lib/modules/extensions/contact-mail";
    import { nativeExtensions } from "$lib/platform/extensions";
    import Button from "../../../sdk/typescript/ui/button.svelte";
    import { contactClient, owner, type ContactClient } from "../shared/client";
    import { translator, type Locale } from "../shared/i18n";
    import "../shared/contact.css";

    let { children }: { children: Snippet<[ContactClient, Locale]> } = $props();
    const { locale, runtime } = getMobileContext();
    const scope = new AbortController();
    const signal = AbortSignal.any([scope.signal, runtime.lifetime.signal]);
    let client = $state.raw<ContactClient>();
    let failed = $state(false);
    let t = $derived(translator($locale));

    async function load() {
        failed = false;
        try {
            const server = await nativeExtensions.connect();
            const { session } = await withSignal(signal, () => server.Active(owner));
            if (signal.aborted) return;
            client = contactClient({
                async query<T>(id: string, input: Record<string, unknown>) {
                    const reply = await withSignal(signal, () => server.Call(owner, session, "data.query", JSON.stringify({ id, input })));
                    if (reply.error) throw new Error(reply.error.message);
                    return JSON.parse(reply.json) as T;
                },
                invoke: (reference) => runtime.actions.invoke(reference, owner, { signal }),
                contactMail: nativeContactMail(server, owner, session, signal, (ref, target) => runtime.actions.invoke(ref, target, { signal })),
            });
        } catch { if (!signal.aborted) failed = true; }
    }

    onMount(() => {
        void load();
        return () => scope.abort();
    });
</script>

{#if client}{@render children(client, $locale)}
{:else if failed}
    <div class="contact-page" role="alert">{t("failed")} <Button onclick={load}>{t("retry")}</Button></div>
{:else}
    <p class="contact-page" role="status">{t("loading")}</p>
{/if}
