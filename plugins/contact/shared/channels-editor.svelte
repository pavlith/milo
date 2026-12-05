<script lang="ts">
    import { Button } from "@milo-platform/ui/button";
    import { AttributeEditor } from "@milo-platform/view/presentation";
    import { ValueSelector } from "@milo-platform/view/filters";
    import { channelKinds, type Channel } from "./client";
    import type { Translate } from "./i18n";
    let { channels = $bindable([]), t }: { channels?: Channel[]; t: Translate } = $props();
    let options = $derived(channelKinds.map((value) => ({ value, label: t(value) })));
</script>

<fieldset class="plugin-stack">
    <legend>{t("channels")}</legend>
    {#each channels as channel, index (channel)}
        <div class="plugin-row">
            <ValueSelector label={t("channel")} value={channel.kind} {options} change={(kind) => { channel.kind = kind; }} />
            <AttributeEditor label={t(channel.kind)}>
                {#snippet control()}
                    <input type={channel.kind === "email" ? "email" : channel.kind === "phone" ? "tel" : "text"}
                        maxlength="192" required bind:value={channel.value} />
                {/snippet}
            </AttributeEditor>
            <Button variant="ghost" onclick={() => { channels = channels.filter((_, i) => i !== index); }}>{t("remove")}</Button>
        </div>
    {/each}
    <Button variant="outline" disabled={channels.length >= 16} onclick={() => { channels = [...channels, { kind: "email", value: "" }]; }}>{t("addChannel")}</Button>
</fieldset>
