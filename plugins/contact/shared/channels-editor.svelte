<script lang="ts">
    import { Button } from "@milo-platform/ui/button";
    import { FormField } from "@milo-platform/ui/form-field";
    import { Input } from "@milo-platform/ui/input";
    import { Toolbar } from "@milo-platform/ui/toolbar";
    import { ValueSelector } from "@milo-platform/view/filters";
    import { channelKinds, type Channel } from "./client";
    import type { Translate } from "./i18n";
    let { channels = $bindable([]), t }: { channels?: Channel[]; t: Translate } = $props();
    let options = $derived(channelKinds.map((value) => ({ value, label: t(value) })));
</script>

<fieldset class="plugin-stack">
    <legend>{t("channels")}</legend>
    {#each channels as channel, index (channel)}
        <Toolbar aria-label={t("channel")}>
            <ValueSelector label={t("channel")} value={channel.kind} {options} change={(kind) => { channel.kind = kind; }} />
            <FormField label={t(channel.kind)} required>
                {#snippet children(control)}
                    <Input {...control} type={channel.kind === "email" ? "email" : channel.kind === "phone" ? "tel" : "text"}
                        maxlength={192} bind:value={channel.value} />
                {/snippet}
            </FormField>
            <Button variant="ghost" onclick={() => { channels = channels.filter((_, i) => i !== index); }}>{t("remove")}</Button>
        </Toolbar>
    {/each}
    <Button variant="outline" disabled={channels.length >= 16} onclick={() => { channels = [...channels, { kind: "email", value: "" }]; }}>{t("addChannel")}</Button>
</fieldset>
