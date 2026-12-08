<script lang="ts">
    import { AttributePresenter } from "@milo-platform/view/presentation";
    import { Button } from "@milo-platform/ui/button";
    import MailIcon from "@lucide/svelte/icons/mail";
    import type { Channel } from "./client";
    import type { Translate } from "./i18n";
    let { channel, t, write, writing = false }: {
        channel: Channel; t: Translate; write?: (email: string) => void; writing?: boolean;
    } = $props();
</script>

<AttributePresenter label={t(channel.kind)}>
    {#snippet value()}
        {#if channel.kind === "email" && write}
            {@const label = t("sendMail") + " · " + channel.value}
            <Button class="contact-email-action" variant="ghost" title={label} aria-label={label} loading={writing}
                onclick={() => write?.(channel.value)}>
                <MailIcon aria-hidden="true" />{channel.value}
            </Button>
        {:else}
            {channel.value}
        {/if}
    {/snippet}
</AttributePresenter>
