<script lang="ts">
    import Button from "@milo-platform/extension-ui/ui/button.svelte";
    import AttributeEditor from "@milo-platform/view/attribute-editor.svelte";
    import ContactAvatar from "./contact-avatar.svelte";
    import type { Translate } from "./i18n";
    let { name, image, change, t }: { name: string; image?: string; change: (image: string) => void; t: Translate } = $props();
    let failed = $state(false);
    let request = 0;

    async function read(file: File) {
        const current = ++request;
        failed = false;
        try {
            if (file.size > 12_000_000) throw new Error("Image too large");
            const picture = await createImageBitmap(file);
            try {
                const canvas = document.createElement("canvas");
                const size = Math.min(picture.width, picture.height);
                canvas.width = canvas.height = 80;
                const context = canvas.getContext("2d");
                if (!context) throw new Error("Image decoding unavailable");
                context.drawImage(picture, (picture.width - size) / 2, (picture.height - size) / 2, size, size, 0, 0, 80, 80);
                for (const quality of [.84, .68, .5, .32]) {
                    const data = canvas.toDataURL("image/jpeg", quality).split(",")[1];
                    if (data && data.length <= 6000) {
                        if (current === request) change(data);
                        return;
                    }
                }
                throw new Error("Avatar too large");
            } finally {
                picture.close();
            }
        } catch {
            if (current === request) failed = true;
        }
    }
</script>

<div class="contact-row">
    <ContactAvatar {name} {image} />
    <AttributeEditor label={t("avatar")}>
        {#snippet control()}
            <input type="file" accept="image/png,image/jpeg,image/webp" onchange={(event) => {
                const file = event.currentTarget.files?.[0];
                event.currentTarget.value = "";
                if (file) void read(file);
            }} />
        {/snippet}
    </AttributeEditor>
    {#if image}<Button variant="ghost" onclick={() => { request++; change(""); }}>{t("removeAvatar")}</Button>{/if}
    {#if failed}<span role="alert">{t("imageFailed")}</span>{/if}
</div>
