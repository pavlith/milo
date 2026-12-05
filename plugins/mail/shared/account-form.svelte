<script lang="ts">
    import type { Account } from "./client";
    import type { Translate } from "./i18n";
    import { FormField } from "@milo-platform/ui/form-field";
    import { Button } from "@milo-platform/ui/button";

    let {
        account,
        t,
        disabled,
        save,
    }: {
        account?: Account;
        t: Translate;
        disabled: boolean;
        save: (args: Record<string, string>) => void;
    } = $props();

    let invalid = $state<"invalidPassword" | "invalidConnection">();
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

<form novalidate autocomplete="off" onsubmit={submit}>
    <FormField label={t("address")} required>
        {#snippet children(control)}<input {...control} name="address" type="email" maxlength="254" value={account?.address ?? ""} />{/snippet}
    </FormField>
    {#if !account}
        <FormField label={t("password")} required>
            {#snippet children(control)}<input {...control} name="password" type="password" autocomplete="new-password" maxlength="512" />{/snippet}
        </FormField>
    {/if}
    <FormField label={t("server")} required>
        {#snippet children(control)}
            <input {...control} name="host" autocapitalize="off" spellcheck="false" maxlength="253" value={account?.host ?? ""} />
        {/snippet}
    </FormField>
    <details>
        <summary>{t("advanced")}</summary>
        <div class="mail-stack">
            <FormField label={t("tlsPort")}>
                {#snippet children(control)}<input {...control} name="port" type="number" min="1" max="65535" value={account?.port ?? 993} />{/snippet}
            </FormField>
            <FormField label={t("username")} description={t("usernameDefault")}>
                {#snippet children(control)}<input {...control} name="username" maxlength="254" value={account?.username ?? ""} />{/snippet}
            </FormField>
        </div>
    </details>
    {#if invalid}<p class="mail-error" role="alert">{t(invalid)}</p>{/if}
    <div><Button variant="primary" type="submit" {disabled}>{t(account ? "saveConnection" : "save")}</Button></div>
</form>
