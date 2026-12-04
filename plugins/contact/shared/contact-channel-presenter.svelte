<script lang="ts">
    import AttributePresenter from "@milo-platform/view/attribute-presenter.svelte";
    import type { Channel } from "./client";
    import type { Translate } from "./i18n";
    let { channel, t }: { channel: Channel; t: Translate } = $props();
</script>

<AttributePresenter label={t(channel.kind)}>
    {#snippet value()}{channel.value}{/snippet}
</AttributePresenter>
