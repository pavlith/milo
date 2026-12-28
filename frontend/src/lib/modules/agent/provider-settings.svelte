<script lang="ts">
    import { onMount } from "svelte";
    import type { SettingsPageProps } from "@pavlith/ide/runtime/contributions";
    import { Button } from "@milo-platform/ui/button";
    import { SettingsContent, SettingsGroup, SettingsChoice } from "@milo-platform/ui/settings";
    import { t } from "$lib/i18n";
    import { provider, accounts, models, apiConfigured, providerBusy, agentRunning, providerLoaded, providerNotice,
        refreshProviders, chooseProvider, chooseAccount, chooseModel, signIn, signOut, cancelSignIn } from "./providers";

    let { section, group, compact = false, locked = false }: SettingsPageProps & { compact?: boolean; locked?: boolean } = $props();
    let selected = $derived($accounts.find((item) => item.clientId === $provider.account));
    let disabled = $derived(locked || $providerBusy || $agentRunning);

    onMount(() => { if (!$providerLoaded) void refreshProviders(); });
</script>

{#if compact}
    <div class="compact">{@render controls()}</div>
{:else}
    <SettingsContent focus={section} fallback={group}>
        <SettingsGroup fieldID="providers" title={$t("agent.providers")}>
            {@render controls()}
        </SettingsGroup>
    </SettingsContent>
{/if}

{#snippet controls()}
    <SettingsChoice {compact} fieldID="provider" label={$t("agent.provider")} value={$provider.provider} {disabled}
        options={[{ value: "chatgpt", label: $t("agent.chatgptPlan") }, { value: "api", label: $t("agent.apiProvider") }]}
        change={chooseProvider} />
    {#if $provider.provider === "chatgpt"}
        {#if $accounts.length}
            <SettingsChoice {compact} fieldID="account" label={$t("agent.account")} value={$provider.account ?? ""} {disabled}
                options={[{ value: "", label: $t("agent.account"), disabled: true }, ...$accounts.map(item => ({
                    value: item.clientId, label: (item.email || $t("agent.account")) + " · " + item.clientId.slice(-6) +
                        (item.connected ? "" : " · " + $t("agent.signedOut")),
                }))]} change={chooseAccount} />
        {/if}
        {#if selected?.connected}
            <SettingsChoice {compact} fieldID="model" label={$t("agent.model")} value={$provider.model ?? ""} disabled={disabled || !$models.length}
                options={[{ value: "", label: $t("agent.model"), disabled: true },
                    ...$models.map(model => ({ value: model.slug, label: model.display_name }))]} change={chooseModel} />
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
            <p class="milo-settings-description">{$t("agent.planUsage")}</p>
            <p class="milo-settings-description">{$t("agent.usageLink")}</p>
        {/if}
    {:else if !$apiConfigured}
        <p class="milo-settings-description">{$t("agent.unconfigured")}</p>
    {/if}
    {#if !compact}<p class="milo-settings-description">{$t("agent.privacy")}</p>{/if}
    {#if $providerNotice}<p class="milo-settings-description" role="status">{$t($providerNotice)}</p>{/if}
{/snippet}

<style>
    .compact { display: grid; min-width: 0; padding: var(--milo-space-3) var(--milo-space-4); gap: var(--milo-space-2); border-block-end: var(--milo-border-width) solid var(--border); }
    .compact :global(select) { min-width: 0; width: 100%; }
    .actions { display: flex; flex-wrap: wrap; gap: var(--milo-space-2); }
</style>
