<script lang="ts">
    import { Button } from "@milo-platform/ui/button";
    import { FormField } from "@milo-platform/ui/form-field";
    import { Toolbar } from "@milo-platform/ui/toolbar";
    import { Input } from "@milo-platform/ui/input";
    import { Select } from "@milo-platform/ui/select";
    import PlusIcon from "@lucide/svelte/icons/plus";
    import XIcon from "@lucide/svelte/icons/x";
    import { channelKinds, type Channel } from "./client";
    import type { Translate } from "./i18n";
    let { channels = $bindable([]), t }: { channels?: Channel[]; t: Translate } = $props();
</script>

<fieldset class="contact-form-wide contact-channels">
    <legend>{t("channels")}</legend>
    {#each channels as channel, index (channel)}
        <Toolbar variant="chrome" class="contact-channel-field" aria-label={t("channel") + " " + (index + 1)}>
            <Select aria-label={t("channel") + " " + (index + 1)} bind:value={channel.kind}>
                {#each channelKinds as kind (kind)}<option value={kind}>{t(kind)}</option>{/each}
            </Select>
            <FormField label={t(channel.kind) + " " + (index + 1)} required>
                {#snippet children(control)}
                    <Input {...control} type={channel.kind === "email" ? "email" : channel.kind === "phone" ? "tel" : "text"}
                        maxlength={192} bind:value={channel.value} />
                {/snippet}
            </FormField>
            <Button variant="ghost" size="icon" title={t("remove")} aria-label={t("remove") + " · " + t(channel.kind) + " " + (index + 1)}
                onclick={() => { channels = channels.filter((_, i) => i !== index); }}><XIcon aria-hidden="true" /></Button>
        </Toolbar>
    {/each}
    <Button variant="ghost" disabled={channels.length >= 16} onclick={() => { channels = [...channels, { kind: "email", value: "" }]; }}>
        <PlusIcon aria-hidden="true" />{t("addChannel")}
    </Button>
</fieldset>
