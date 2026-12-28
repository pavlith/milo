<script lang="ts">
    import type { Account, MailClient, AccountDiscovery } from "./client";
    import { onDestroy, untrack } from "svelte";
    import { InlineStatus } from "@milo-platform/ui/inline-status";
    import type { Translate } from "./i18n";
    import { FormField } from "@milo-platform/ui/form-field";
    import { Button } from "@milo-platform/ui/button";

    let {
        account,
        client,
        t,
        disabled,
        save, onDirty,
    }: {
        account?: Account;
        client?: MailClient;
        t: Translate;
        disabled: boolean;
        onDirty?: (dirty: boolean) => void;
        save: (args: Record<string, string>) => void;
    } = $props();

    let address = $state(untrack(()=>account?.address ?? ""));
    let host = $state(untrack(()=>account?.host ?? ""));
    let port = $state<number | undefined>(untrack(()=>account?.port ?? 993));
    let username = $state(untrack(()=>account?.username ?? ""));
    let discovery = $state.raw<AccountDiscovery>();
    let looking = $state(false);
    let discoveryFailed = $state(false);
    let request: AbortController | undefined;
    function resetDiscovery(){
        request?.abort(); request=undefined;
        discovery=undefined; discoveryFailed=false; looking=false;
    }
    onDestroy(()=>request?.abort());
    async function discover(){
        if(!client || disabled || looking || !address.trim())return;
        resetDiscovery();
        const active=new AbortController();
        request=active;looking=true;
        try{
            const result=await client.discoverAccount(address.trim(),active.signal);
            if(request!==active||active.signal.aborted)return;
            discovery=result;
        }catch{if(request===active&&!active.signal.aborted)discoveryFailed=true;}
        finally{if(request===active)looking=false;}
    }
    function applyDiscovery(){
        const found=discovery?.imap;
        if(!found || found.auth==="oauth2")return;
        onDirty?.(true);
        host=found.host;port=found.port;username=found.username;
    }
    let invalid = $state<"invalidPassword" | "invalidConnection">();
    function cancel(event: Event & { currentTarget: HTMLFormElement }) {
        event.preventDefault();
        resetDiscovery();
        address = account?.address ?? "";
        host = account?.host ?? "";
        port = account?.port ?? 993;
        username = account?.username ?? "";
        invalid = undefined;
        const password = event.currentTarget.querySelector<HTMLInputElement>("input[type=password]");
        if (password) password.value = "";
        onDirty?.(false);
    }
    function submit(event: SubmitEvent & { currentTarget: HTMLFormElement }) {
        event.preventDefault();
        if (disabled) return;
        const form = event.currentTarget;
        const data = new FormData(form);
        const value = (name: string) => String(data.get(name) ?? "");
        const address = value("address").trim();
        const password = value("password");
        const input = form.querySelector<HTMLInputElement>("input[type=password]");
        if (input) input.value = "";
        invalid = undefined;
        if (!account && (!password || new TextEncoder().encode(password).length > 512 || /[\r\n\0]/.test(password))) {
            invalid = "invalidPassword";
        }
        if (form.querySelector("input:not([type=password]):invalid") || !value("host").trim()) {
            invalid ??= "invalidConnection";
        }
        if (invalid) return;
        save({
            address,
            host: value("host").trim(),
            username: value("username").trim() || address,
            port: value("port") || "993",
            ...(account ? { account: account.id } : { password }),
        });
    }
</script>

<form inert={!!onDirty && disabled} onreset={onDirty ? cancel : undefined}
    oninput={event => {
        if (!onDirty) return;
        const data = new FormData(event.currentTarget);
        onDirty(data.get("address") !== (account?.address ?? "") || data.get("host") !== (account?.host ?? "") ||
            data.get("port") !== String(account?.port ?? 993) || data.get("username") !== (account?.username ?? "") ||
            !!data.get("password"));
    }} novalidate autocomplete="off" onsubmit={submit}>
    <FormField label={t("address")} required>
        {#snippet children(control)}<input {...control} name="address" type="email" maxlength="254" bind:value={address} oninput={resetDiscovery} />{/snippet}
    </FormField>
    {#if client && !account}
        <div class="mail-stack">
            <Button type="button" variant="outline" disabled={disabled||looking||!address.trim()} onclick={discover}>{t(looking?"discoverRunning":"discoverSettings")}</Button>
            {#if discoveryFailed}<InlineStatus tone="error" message={t("discoverFailed")} />{/if}
            {#if discovery}
                {#if discovery.imap}
                    <p class="mail-muted">IMAP · {discovery.imap.host}:{discovery.imap.port} · {discovery.imap.source}</p>
                    {#if discovery.imap.auth==="oauth2"}
                        <InlineStatus message={t("discoverOAuth")} />
                    {:else}
                        <Button type="button" variant="outline" {disabled} onclick={applyDiscovery}>{t("discoverApply")}</Button>
                    {/if}
                {:else}<InlineStatus message={t("discoverManual")} />{/if}
                {#if discovery.smtp}<p class="mail-muted">SMTP · {discovery.smtp.host}:{discovery.smtp.port} · {discovery.smtp.mode}</p>{/if}
                <p class="mail-muted">{t("discoverReview")}</p>
            {/if}
            <p class="mail-muted">{t("discoverPrivacy")}</p>
        </div>
    {/if}
    {#if !account}
        <FormField label={t("password")} required>
            {#snippet children(control)}<input {...control} name="password" type="password" autocomplete="new-password" maxlength="512" />{/snippet}
        </FormField>
    {/if}
    <FormField label={t("server")} required>
        {#snippet children(control)}
            <input {...control} name="host" autocapitalize="off" spellcheck="false" maxlength="253" bind:value={host} />
        {/snippet}
    </FormField>
    <details>
        <summary>{t("advanced")}</summary>
        <div class="mail-stack">
            <FormField label={t("tlsPort")}>
                {#snippet children(control)}<input {...control} name="port" type="number" min="1" max="65535" bind:value={port} />{/snippet}
            </FormField>
            <FormField label={t("username")} description={t("usernameDefault")}>
                {#snippet children(control)}<input {...control} name="username" maxlength="254" bind:value={username} />{/snippet}
            </FormField>
        </div>
    </details>
    {#if invalid}<p class="mail-error" role="alert">{t(invalid)}</p>{/if}
    <div class:milo-settings-form-actions={!!onDirty}>
        {#if onDirty}<Button type="reset" variant="ghost" {disabled}>{t("moveCancel")}</Button>{/if}
        <Button variant="primary" type="submit" {disabled}>{t(account ? "saveConnection" : "save")}</Button>
    </div>
</form>
