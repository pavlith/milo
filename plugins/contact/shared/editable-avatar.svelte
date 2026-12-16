<script lang="ts">
    import { onDestroy } from "svelte";
    import { Button } from "@milo-platform/ui/button";
    import { ErrorState } from "@milo-platform/ui/error-state";
    import { FormField } from "@milo-platform/ui/form-field";
    import CameraIcon from "@lucide/svelte/icons/camera";
    import type { Kind } from "./client";
    import ContactAvatar from "./contact-avatar.svelte";
    import type { Translate } from "./i18n";
    let { name, image, kind, change, t, pending, disabled = false }: { name: string; image?: string; kind: Kind; change: (image: string) => void; t: Translate; pending?: (busy: boolean) => void; disabled?: boolean } = $props();
    let input: HTMLInputElement;
    let failed = $state(false);
    let request = 0;

    onDestroy(() => { request++; });

    async function read(file: File) {
        const current = ++request;
        failed = false;
        pending?.(true);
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
        } finally {
            if (current === request) pending?.(false);
        }
    }
</script>

<div class="contact-avatar-editor">
    <ContactAvatar {name} {image} {kind} />
    <FormField label={t("avatar")} {disabled}>
        {#snippet children(control)}
            <input {...control} bind:this={input} hidden type="file" accept="image/png,image/jpeg,image/webp" onchange={(event) => {
                const file = event.currentTarget.files?.[0];
                event.currentTarget.value = "";
                if (file) void read(file);
            }} />
            <Button variant="outline" {disabled} onclick={() => input.click()}>
                <CameraIcon aria-hidden="true" />{t("changeAvatar")}
            </Button>
        {/snippet}
    </FormField>
    {#if image}<Button variant="ghost" {disabled} onclick={() => { request++; pending?.(false); change(""); }}>{t("removeAvatar")}</Button>{/if}
    {#if failed}<ErrorState message={t("imageFailed")} />{/if}
</div>
