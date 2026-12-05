<script lang="ts">
    import { Select } from "@milo-platform/ui/select";
    import { onDestroy } from "svelte";
    import { usePlatform } from "$lib/platform/context";
    import { Button } from "@milo-platform/ui/button";
    import { language, t } from "$lib/i18n";
    import { actionIDs, workbenchOwner } from "@milo-platform/workbench/actions/ids";
    import {
        copyText,
        fieldsText,
        filterLogs,
        levels,
        logTimeFormatter,
        severityClass,
        type LogLevel,
    } from "$lib/modules/logger/records";
    import { useSystemState } from "$lib/modules/system-state";
    import SearchField from "@milo-platform/workbench/mobile/components/search-field.svelte";
    import State from "@milo-platform/workbench/mobile/components/state.svelte";
    import { getMobileContext } from "../context";

    const {
        runtime: { actions, lifetime },
    } = getMobileContext();
    const platform = usePlatform();
    const clipboard = platform.kind === "android" ? platform.native?.clipboard : null;
    const screen = new AbortController();
    onDestroy(() => screen.abort());
    const signal = AbortSignal.any([screen.signal, lifetime.signal]);
    let copyStatus = $state("");
    let copying = $state(false);

    const { output } = useSystemState();
    let query = $state("");
    let level = $state<LogLevel>("");
    let owner = $state("");
    let clearing = $state(false);
    const records = $derived($output.status === "ready" ? ($output.value.records ?? []) : []);
    const owners = $derived([...new Set(records.map(({ owner }) => owner))].sort());
    const matching = $derived(filterLogs(records, level, owners.includes(owner) ? owner : "", query).toReversed());

    async function copy() {
        if (!clipboard) return;
        copying = true;
        copyStatus = "";
        try {
            await clipboard.writeText(copyText(matching, new Set()), signal);
            if (!signal.aborted) copyStatus = "mobile.output.copied";
        } catch {
            if (!signal.aborted) copyStatus = "output.copyError";
        } finally {
            if (!signal.aborted) copying = false;
        }
    }

    async function clear() {
        clearing = true;
        try {
            await actions.invoke({ id: actionIDs.clearOutput }, workbenchOwner, { signal });
        } finally {
            if (!signal.aborted) clearing = false;
        }
    }
    let logTime = $derived(logTimeFormatter($language));
</script>

{#if $output.status === "loading"}
    <State state="loading" message={$t("system.loading")} />
{:else if $output.status === "error"}
    <State state="error" message={$t("mobile.system.loadError", $t("output.title"))} />
{:else}
    <SearchField bind:value={query} label={$t("output.filter")} />
    <div class="grid gap-2 @min-[26rem]:grid-cols-2">
        <label class="grid min-w-0 gap-1">
            <span>{$t("output.level")}</span>
            <Select class="mobile-select" bind:value={level}>
                <option value="">{$t("output.allLevels")}</option>
                {#each levels as item (item)}
                    <option value={item}>{$t("settings.option." + item)}</option>
                {/each}
            </Select>
        </label>
        <label class="grid min-w-0 gap-1">
            <span>{$t("output.owner")}</span>
            <Select
                class="mobile-select"
                value={owners.includes(owner) ? owner : ""}
                onchange={(event) => (owner = event.currentTarget.value)}
            >
                <option value="">{$t("output.allOwners")}</option>
                {#each owners as item (item)}
                    <option value={item}>{item}</option>
                {/each}
            </Select>
        </label>
    </div>
    <div class="flex flex-wrap gap-2">
        <Button
            class="self-start"
            variant="outline"
            disabled={clearing ||
                !records.length ||
                !$actions.some(({ id }) => id === actionIDs.clearOutput) ||
                actions.status({ id: actionIDs.clearOutput }, workbenchOwner) !== "enabled"}
            onclick={() => void clear()}
        >
            {$t("output.clear")}
        </Button>
        {#if clipboard}
            <Button variant="outline" disabled={copying || !matching.length} onclick={() => void copy()}>
                {$t("mobile.output.copy")}
            </Button>
        {/if}
    </div>
    {#if copyStatus}<p role="status">{$t(copyStatus)}</p>{/if}

    {#if matching.length}
        <ul class="mobile-panel divide-y" role="list">
            {#each matching as log (log.id)}
                {@const fields = fieldsText(log)}
                <li class="mobile-record">
                    <div class="text-muted-foreground flex flex-wrap items-baseline gap-x-2 text-xs">
                        <span class={["rounded px-1.5 py-0.5 font-semibold", severityClass(log.level)]}>
                            {$t("settings.option." + log.level)}
                        </span>
                        <time datetime={log.time} class="tabular-nums">{logTime(log)}</time>
                        <span>{log.owner}</span>
                    </div>
                    <p class="whitespace-pre-wrap">{log.message}</p>
                    {#if fields}
                        <details>
                            <summary class="ui-focus min-h-(--mobile-touch) content-center">
                                {$t("mobile.output.details")}
                            </summary>
                            <dl class="grid gap-2">
                                {#each Object.entries(log.fields ?? {}) as [key, value] (key)}
                                    <div class="grid gap-0.5">
                                        <dt class="text-muted-foreground text-xs">{key}</dt>
                                        <dd class="font-mono text-xs whitespace-pre-wrap">{JSON.stringify(value)}</dd>
                                    </div>
                                {/each}
                            </dl>
                        </details>
                    {/if}
                </li>
            {/each}
        </ul>
    {:else}
        <State state="empty" message={$t(records.length ? "output.empty" : "output.noLogs")} />
    {/if}
{/if}
