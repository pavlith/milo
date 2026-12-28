<script lang="ts">
    import { Select } from "@milo-platform/ui/select";
    import { onMount, onDestroy } from "svelte";
    import { InlineStatus } from "@milo-platform/ui/inline-status";
    import type { Account, MailClient, SMTPSettings, DiscoveredServer } from "./client";
    import type { Translate } from "./i18n";
    import { FormField } from "@milo-platform/ui/form-field";
    import { Button } from "@milo-platform/ui/button";
    let { client, account, t, disabled, save, onDirty }: { client:MailClient; account:Account; t:Translate; disabled:boolean; onDirty?: (dirty: boolean) => void; save:(args:Record<string,string>)=>void } = $props();
    let host=$state(""); let port=$state<number|undefined>(465); let username=$state(""); let mode=$state<SMTPSettings["mode"]>("tls");
    let loading=$state(true); let failed=$state(false);
    let initial = $state.raw<Pick<SMTPSettings, "host" | "port" | "username" | "mode">>();
    let hasPassword = $state(false);
    $effect(() => {
        if (!initial || !onDirty) return;
        onDirty(hasPassword || host !== initial.host || port !== initial.port ||
            username !== initial.username || mode !== initial.mode);
    });
    function restore() {
        if (!initial) return;
        ({ host, port, username, mode } = initial);
    }
    onMount(() => {
        let active = true;
        void client.smtpSettings(account.id).then(value => {
            if (!active) return;
            initial = { host: value?.host ?? "", port: value?.port ?? 465,
                username: value?.username ?? account.address, mode: value?.mode ?? "tls" };
            restore();
        }).catch(() => { if (active) failed = true; }).finally(() => { if (active) loading = false; });
        return () => { active = false; };
    });
    function cancel(event: Event & { currentTarget: HTMLFormElement }) {
        event.preventDefault();
        restore();
        event.currentTarget.querySelector<HTMLInputElement>("input[type=password]")!.value = "";
        hasPassword = false;
    }
    let suggestion=$state.raw<DiscoveredServer>();
    let looking=$state(false);
    let discoveryFailed=$state(false);
    let request:AbortController|undefined;
    onDestroy(()=>request?.abort());
    async function discover(){
        if(looking||disabled||loading)return;
        request?.abort();
        const active=new AbortController();request=active;
        looking=true;discoveryFailed=false;suggestion=undefined;
        try{
            const result=await client.discoverAccount(account.address,active.signal);
            if(!active.signal.aborted){suggestion=result.smtp;discoveryFailed=!suggestion;}
        }catch{if(!active.signal.aborted)discoveryFailed=true;}
        finally{if(!active.signal.aborted)looking=false;}
    }
    function apply(){
        if(!suggestion||suggestion.auth==="oauth2")return;
        host=suggestion.host;port=suggestion.port;mode=suggestion.mode;username=suggestion.username;
    }
    function submit(event:SubmitEvent & {currentTarget:HTMLFormElement}){
        event.preventDefault();
        const password=event.currentTarget.querySelector<HTMLInputElement>("input[type=password]")!;
        const value=password.value;password.value="";
        hasPassword = false;
        save({account:account.id,host,port:String(port),username,mode,password:value});
    }
</script>
{#if failed}<p class="mail-error" role="alert">{t("smtpFailed")}</p>{/if}
<form inert={!!onDirty && (loading || disabled)} onreset={onDirty ? cancel : undefined} onsubmit={submit} autocomplete="off">
    <div class="mail-stack">
        <Button type="button" variant="outline" disabled={loading||failed||disabled||looking} onclick={discover}>{t(looking?"discoverRunning":"discoverSettings")}</Button>
        {#if discoveryFailed}<InlineStatus tone="error" message={t("discoverFailed")} />{/if}
        {#if suggestion}
            <p class="mail-muted">{suggestion.host}:{suggestion.port} · {suggestion.mode} · {suggestion.source}</p>
            {#if suggestion.auth==="oauth2"}<InlineStatus message={t("discoverOAuth")} />
            {:else}<Button type="button" variant="outline" {disabled} onclick={apply}>{t("discoverApply")}</Button>{/if}
            <p class="mail-muted">{t("discoverReview")}</p>
        {/if}
        <p class="mail-muted">{t("discoverPrivacy")}</p>
    </div>
    <FormField label={t("smtpServer")} required disabled={loading || failed || disabled}>
        {#snippet children(control)}<input {...control} bind:value={host} maxlength="253" />{/snippet}
    </FormField>
    <FormField label={t("smtpMode")}>
        {#snippet children(control)}<Select {...control} bind:value={mode} onchange={() => port = mode === "tls" ? 465 : 587}><option value="tls">{t("smtpTLS")}</option><option value="starttls">{t("smtpStartTLS")}</option></Select>{/snippet}
    </FormField>
    <FormField label={t("tlsPort")} required>
        {#snippet children(control)}<input {...control} type="number" bind:value={port} min="1" max="65535" />{/snippet}
    </FormField>
    <FormField label={t("username")} required>
        {#snippet children(control)}<input {...control} bind:value={username} maxlength="254" />{/snippet}
    </FormField>
    <FormField label={t("smtpPassword")} required>
        {#snippet children(control)}<input {...control} type="password" maxlength="512" autocomplete="new-password"
            oninput={event => hasPassword = !!event.currentTarget.value} />{/snippet}
    </FormField>
    <div class:milo-settings-form-actions={!!onDirty}>
        {#if onDirty}<Button type="reset" variant="ghost" disabled={loading || failed || disabled}>{t("moveCancel")}</Button>{/if}
        <Button type="submit" variant="primary" disabled={loading||failed||disabled}>{t("save")}</Button>
    </div>
</form>
