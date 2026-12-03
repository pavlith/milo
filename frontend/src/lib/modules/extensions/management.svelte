<script lang="ts">
    import { Button } from "$lib/components/ui/button";
    import * as Dialog from "$lib/components/ui/dialog";
    import { Input } from "$lib/components/ui/input";
    import { t } from "$lib/i18n";
    import type { Readable, Writable } from "svelte/store";
    import type { Package } from "../../../../bindings/github.com/pavlith/milo/modules/extensions/models";

    let {
        open,
        entries,
        listError,
        install,
        uninstall,
        activate,
        deactivate,
    }: {
        open: Writable<boolean>;
        entries: Readable<readonly Package[]>;
        listError: Readable<string>;
        install: (directory: string) => Promise<void>;
        uninstall: (id: string) => Promise<void>;
        activate: (id: string) => Promise<void>;
        deactivate: (id: string) => Promise<void>;
    } = $props();

    let directory = $state("");
    let busy = $state(false);
    let error = $state("");

    async function perform(run: () => Promise<void>) {
        busy = true;
        error = "";
        try {
            await run();
        } catch (cause) {
            error = String(cause);
        } finally {
            busy = false;
        }
    }
</script>

<Dialog.Root bind:open={$open}>
    <Dialog.Content class="sm:max-w-xl">
        <Dialog.Header>
            <Dialog.Title>{$t("extensions.title")}</Dialog.Title>
            <Dialog.Description>{$t("extensions.trust")}</Dialog.Description>
        </Dialog.Header>
        <form
            class="flex items-end gap-2"
            onsubmit={(event) => {
                event.preventDefault();
                if (!busy && directory.trim())
                    void perform(async () => {
                        await install(directory.trim());
                        directory = "";
                    });
            }}
        >
            <label class="min-w-0 flex-1 space-y-1">
                <span>{$t("extensions.directory")}</span>
                <Input bind:value={directory} placeholder="/path/to/extension" required />
            </label>
            <Button type="submit" disabled={busy || !directory.trim()}>{$t("extensions.install")}</Button>
        </form>
        {#if error || $listError}<p class="text-destructive break-words" role="alert">{error || $listError}</p>{/if}
        <ul class="max-h-[45vh] divide-y overflow-y-auto">
            {#each $entries as item (item.id)}
                <li class="flex flex-wrap items-start gap-2 py-3">
                    <div class="min-w-0 flex-1">
                        <p class="font-medium break-words">{item.manifest.name || item.id}</p>
                        <p class="text-muted-foreground text-xs">
                            {item.id}
                            {item.manifest.version} · {$t("extensions.state." + item.state)}
                        </p>
                        {#if item.manifest.permissions?.length}
                            <p class="text-muted-foreground text-xs break-words">
                                {item.manifest.permissions.join(", ")}
                            </p>
                        {/if}
                        {#if item.diagnostic}<p class="text-destructive text-xs break-words">{item.diagnostic}</p>{/if}
                    </div>
                    {#if item.state === "active"}
                        <Button
                            size="xs"
                            variant="outline"
                            disabled={busy}
                            onclick={() => perform(() => deactivate(item.id))}
                        >
                            {$t("extensions.deactivate")}
                        </Button>
                    {:else if item.state !== "activating"}
                        {#if item.state !== "incompatible"}
                            <Button
                                size="xs"
                                variant="outline"
                                disabled={busy}
                                onclick={() => perform(() => activate(item.id))}
                            >
                                {$t("extensions.activate")}
                            </Button>
                        {/if}
                        <Button
                            size="xs"
                            variant="ghost"
                            disabled={busy}
                            onclick={() => perform(() => uninstall(item.id))}
                        >
                            {$t("extensions.uninstall")}
                        </Button>
                    {/if}
                </li>
            {:else}
                <li class="text-muted-foreground">{$t("extensions.empty")}</li>
            {/each}
        </ul>
    </Dialog.Content>
</Dialog.Root>
