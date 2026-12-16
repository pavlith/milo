<script lang="ts">
    import { Button } from "@milo-platform/ui/button";
    import { Input } from "@milo-platform/ui/input";
    import { Select } from "@milo-platform/ui/select";
    import PlusIcon from "@lucide/svelte/icons/plus";
    import XIcon from "@lucide/svelte/icons/x";
    import { channelKinds, type Channel } from "./client";
    import type { Translate } from "./i18n";

    let { channels = $bindable([]), t, showErrors = false }: { channels?: Channel[]; t: Translate; showErrors?: boolean } = $props();
    let touched = $state<Channel[]>([]);
    const email = /^[^\\s@]+@[^\\s@]+$/;
    function invalid(channel: Channel) {
        const value = channel.value.trim();
        if (!value) return false;
        const duplicate = channels.some((other) => other !== channel && other.kind === channel.kind &&
            (channel.kind === "phone" ? other.value.replace(/\D/g, "") === value.replace(/\\D/g, "")
                : other.value.trim().toLowerCase() === value.toLowerCase()));
        return duplicate || (channel.kind === "email" && !email.test(value));
    }
</script>

<fieldset class="contact-form-wide contact-channels">
    <legend>{t("channels")}</legend>
    <div class="contact-channel-list">
        {#each channels as channel, index (channel)}
            <div class="contact-channel-item" role="group" aria-label={t("channel") + " " + (index + 1)}>
                <Select aria-label={t("kind") + " · " + (index + 1)} bind:value={channel.kind}>
                    {#each channelKinds as kind (kind)}<option value={kind}>{t(kind)}</option>{/each}
                </Select>
                <div class="contact-channel-value">
                    <Input aria-label={t(channel.kind)} aria-invalid={(showErrors || touched.includes(channel)) && invalid(channel) ? true : undefined}
                        type={channel.kind === "email" ? "email" : channel.kind === "phone" ? "tel" : channel.kind === "website" ? "url" : "text"}
                        placeholder={channel.kind === "email" ? "name@example.com" : channel.kind === "phone" ? "+7 999 123-45-67" : channel.kind === "website" ? "https://example.com" : t(channel.kind)}
                        maxlength={192} bind:value={channel.value} onblur={() => { if (!touched.includes(channel)) touched = [...touched, channel]; }} />
                    {#if touched.includes(channel) && invalid(channel)}
                        <p class="contact-channel-error" role="alert">{t("invalidChannel")}</p>
                    {/if}
                </div>
                <Button type="button" variant="ghost" size="icon" title={t("remove")}
                    aria-label={t("remove") + " · " + t(channel.kind) + " " + (index + 1)}
                    onclick={() => { channels = channels.filter((_, i) => i !== index); touched = touched.filter((item) => item !== channel); }}>
                    <XIcon aria-hidden="true" />
                </Button>
            </div>
        {/each}
    </div>
    <Button type="button" variant="outline" size="sm" class="contact-add-channel"
        disabled={channels.length >= 16} onclick={() => { channels = [...channels, { kind: "email", value: "" }]; }}>
        <PlusIcon aria-hidden="true" />{t("addChannel")}
    </Button>
</fieldset>
