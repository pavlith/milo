<script lang="ts">
    import { onMount } from "svelte";
    import { Button } from "@milo-platform/ui/button";
    import { t } from "$lib/i18n";
    import { pluginName, pluginText } from "$lib/modules/plugins/localization";
    import State from "@milo-platform/workbench/mobile/components/state.svelte";
    import { getMobileContext } from "../context";
    import type { Package } from "../../../../../bindings/github.com/pavlith/milo/services/plugins/models";

    const { plugins } = getMobileContext();
    const { entries, listError, busy } = plugins;
    let errors = $state<Record<string, string>>({});

    onMount(() => {
        plugins.open.set(true);
        void plugins.refresh();
        return () => plugins.open.set(false);
    });

    async function toggle(item: Package) {
        errors[item.id] = "";
        try {
            await (item.state === "active" ? plugins.deactivate(item.id) : plugins.activate(item.id));
        } catch (error) {
            if (!plugins.signal.aborted) errors[item.id] = String(error);
        }
    }
</script>

<p class="text-muted-foreground">{$t("mobile.plugins.bundled")}</p>
{#if $listError}<State state="error" message={$t("plugins.listFailed")} />{/if}
{#if !$entries && !$listError}
    <State state="loading" message={$t("system.loading")} />
{:else if $entries?.length}
    <ul class="mobile-panel divide-y" role="list">
        {#each $entries as item (item.id)}
            <li class="mobile-record min-w-0">
                <p class="font-semibold">
                    {$t(pluginName(item)) || item.id} <span class="text-muted-foreground">{item.manifest.version}</span>
                </p>
                <p>{$t(pluginText(item.dictionaries, item.manifest.descriptionKey, item.manifest.description || item.bundle?.description))}</p>
                <p>{$t("plugins.state." + item.state)} · {item.bundle?.platforms?.join(", ")}</p>
                <p class="text-muted-foreground break-words">
                    {$t("plugins.permissions")}
                    {item.manifest.permissions?.join(", ") || $t("plugins.none")}
                </p>
                {#if item.diagnostic || errors[item.id]}
                    <State state="error" message={$t("plugins.operationFailed")} />
                    {#if item.diagnostic}<p class="text-muted-foreground break-words">{item.diagnostic}</p>{/if}
                {/if}
                {#if item.state !== "incompatible"}
                    <Button
                        class="self-start"
                        variant="outline"
                        disabled={busy.has(item.id) || item.state === "activating"}
                        onclick={() => void toggle(item)}
                    >
                        {$t(
                            busy.has(item.id)
                                ? "plugins.updating"
                                : "plugins." +
                                      (item.state === "active"
                                          ? "deactivate"
                                          : item.state === "failed"
                                            ? "retry"
                                            : "activate")
                        )}
                    </Button>
                {/if}
            </li>
        {/each}
    </ul>
{:else if $entries}
    <State state="empty" message={$t("plugins.empty")} />
{/if}
