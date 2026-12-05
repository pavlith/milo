<script lang="ts">
    import { Select } from "@milo-platform/ui/select";
    import { onMount } from "svelte";
    import type { Account, MailClient, SMTPSettings } from "./client";
    import type { Translate } from "./i18n";
    import { Button } from "@milo-platform/ui/button";
    let { client, account, t, disabled, save }: { client:MailClient; account:Account; t:Translate; disabled:boolean; save:(args:Record<string,string>)=>void } = $props();
    let host=$state(""); let port=$state<number|undefined>(465); let username=$state(""); let mode=$state<SMTPSettings["mode"]>("tls");
    let loading=$state(true); let failed=$state(false);
    onMount(()=>{let active=true; void client.smtpSettings(account.id).then(value=>{if(!active)return;host=value?.host??"";port=value?.port??465;username=value?.username??account.address;mode=value?.mode??"tls";}).catch(()=>{if(active)failed=true;}).finally(()=>{if(active)loading=false;});return()=>{active=false;};});
    function submit(event:SubmitEvent & {currentTarget:HTMLFormElement}){
        event.preventDefault();
        const password=event.currentTarget.querySelector<HTMLInputElement>("input[type=password]")!;
        const value=password.value;password.value="";
        save({account:account.id,host,port:String(port),username,mode,password:value});
    }
</script>
{#if failed}<p class="mail-error" role="alert">{t("smtpFailed")}</p>{/if}
<form onsubmit={submit} autocomplete="off">
    <label>{t("smtpServer")}<input bind:value={host} required maxlength="253" disabled={loading||failed||disabled}/></label>
    <label>{t("smtpMode")}<Select bind:value={mode} onchange={()=>port=mode==="tls"?465:587}><option value="tls">{t("smtpTLS")}</option><option value="starttls">{t("smtpStartTLS")}</option></Select></label>
    <label>{t("tlsPort")}<input type="number" bind:value={port} min="1" max="65535" required/></label>
    <label>{t("username")}<input bind:value={username} required maxlength="254"/></label>
    <label>{t("smtpPassword")}<input type="password" required maxlength="512" autocomplete="new-password"/></label>
    <div><Button type="submit" variant="primary" disabled={loading||failed||disabled}>{t("save")}</Button></div>
</form>
