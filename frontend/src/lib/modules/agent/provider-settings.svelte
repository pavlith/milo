<script lang="ts">
    import { onMount } from "svelte";
    import type { SettingsPageProps } from "@milo-platform/workbench/contributions";
    import { Button } from "@milo-platform/ui/button";
    import { Select } from "@milo-platform/ui/select";
    import { t } from "$lib/i18n";
    import { provider, accounts, models, apiConfigured, providerBusy, agentRunning, providerLoaded, providerNotice,
        refreshProviders, chooseProvider, chooseAccount, chooseModel, signIn, signOut, cancelSignIn } from "./providers";

    let { compact = false, locked = false }: SettingsPageProps & { compact?: boolean; locked?: boolean } = $props();
    let selected = $derived($accounts.find((item) => item.clientId === $provider.account));
    let disabled = $derived(locked || $providerBusy || $agentRunning);

    onMount(() => { if (!$providerLoaded) void refreshProviders(); });
</script>

<div class="provider-settings" class:compact>
    {#if !compact}<h3 class="font-medium">{$t("agent.providers")}</h3>{/if}
    <Select value={$provider.provider} disabled={disabled} aria-label={$t("agent.provider")} onchange={(e) => chooseProvider(e.currentTarget.value)}>
        <option value="chatgpt">{$t("agent.chatgptPlan")}</option>
        <option value="api">{$t("agent.apiProvider")}</option>
    </Select>
    {#if $provider.provider === "chatgpt"}
        {#if $accounts.length}
            <Select value={$provider.account ?? ""} disabled={disabled} aria-label={$t("agent.account")} onchange={(e) => void chooseAccount(e.currentTarget.value)}>
                <option value="" disabled>{$t("agent.account")}</option>
                {#each $accounts as item (item.clientId)}
                    <option value={item.clientId}>{item.email || $t("agent.account")} · {item.clientId.slice(-6)}{item.connected ? "" : " · " + $t("agent.signedOut")}</option>
                {/each}
            </Select>
        {/if}
        {#if selected?.connected}
            <Select value={$provider.model ?? ""} disabled={disabled || !$models.length} aria-label={$t("agent.model")} onchange={(e) => chooseModel(e.currentTarget.value)}>
                <option value="" disabled>{$t("agent.model")}</option>
                {#each $models as model (model.slug)}<option value={model.slug}>{model.display_name}</option>{/each}
            </Select>
        {/if}
        {#if !compact || !selected?.connected || !$models.length}
            <div class="actions">
                {#if selected && (!selected.connected || (compact && !$models.length))}
                    <Button data-oai-siwc-button size="xs" variant="outline" disabled={disabled} onclick={() => void signIn(selected?.clientId ?? "")}>{$t("agent.continueChatGPT")}</Button>
                {/if}
                <Button data-oai-siwc-button size="xs" variant="outline" disabled={disabled} onclick={() => void signIn()}>
                    {$t(selected ? "agent.addAccount" : "agent.continueChatGPT")}
                </Button>
                {#if selected?.connected && !compact}
                    <Button size="xs" variant="outline" disabled={disabled} onclick={() => void signIn(selected?.clientId ?? "")}>{$t("agent.reconnect")}</Button>
                    <Button size="xs" variant="outline" disabled={disabled} onclick={() => void signOut(selected?.clientId ?? "")}>{$t("agent.signOut")}</Button>
                {/if}
                {#if $providerBusy}<Button size="xs" variant="ghost" onclick={cancelSignIn}>{$t("system.cancel")}</Button>{/if}
                {#if !compact}<Button size="xs" variant="ghost" disabled={disabled} onclick={() => void refreshProviders()}>{$t("agent.refreshProviders")}</Button>{/if}
            </div>
        {/if}
        {#if !compact}
            <p class="notice">{$t("agent.planUsage")}</p>
            <p class="notice">{$t("agent.usageLink")}</p>
        {/if}
    {:else if !$apiConfigured}
        <p class="notice">{$t("agent.unconfigured")}</p>
    {/if}
    {#if !compact}<p class="notice">{$t("agent.privacy")}</p>{/if}
    {#if $providerNotice}<p class="notice" role="status">{$t($providerNotice)}</p>{/if}
</div>

<style>
    .provider-settings { display: grid; gap: var(--milo-space-4); min-width: 0; padding: var(--milo-space-6); }
    .compact { padding: var(--milo-space-3) var(--milo-space-4); gap: var(--milo-space-2); border-block-end: var(--milo-border-width) solid var(--border); }
    .provider-settings :global(select) { min-width: 0; width: 100%; }
    .actions { display: flex; flex-wrap: wrap; gap: var(--milo-space-2); }
    .notice { color: var(--muted-foreground); font-size: var(--milo-text-caption); overflow-wrap: anywhere; }
</style>
