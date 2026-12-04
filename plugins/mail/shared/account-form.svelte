<script lang="ts">
    import type { Account } from "./client";
    import type { Translate } from "./i18n";
    import Button from "@milo-platform/extension-ui/ui/button.svelte";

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
    <label>
        {t("address")}
        <input name="address" type="email" required maxlength="254" value={account?.address ?? ""} />
    </label>
    {#if !account}
        <label>
            {t("password")}
            <input name="password" type="password" autocomplete="new-password" required maxlength="512" />
        </label>
    {/if}
    <label>
        {t("server")}
        <input
            name="host"
            autocapitalize="off"
            spellcheck="false"
            required
            maxlength="253"
            value={account?.host ?? ""}
        />
    </label>
    <details>
        <summary>{t("advanced")}</summary>
        <div class="mail-stack">
            <label>
                {t("tlsPort")}
                <input name="port" type="number" min="1" max="65535" value={account?.port ?? 993} />
            </label>
            <label>
                {t("username")}
                <input name="username" maxlength="254" value={account?.username ?? ""} />
                <span class="mail-muted">{t("usernameDefault")}</span>
            </label>
        </div>
    </details>
    {#if invalid}<p class="mail-error" role="alert">{t(invalid)}</p>{/if}
    <div><Button variant="primary" type="submit" {disabled}>{t(account ? "saveConnection" : "save")}</Button></div>
</form>
