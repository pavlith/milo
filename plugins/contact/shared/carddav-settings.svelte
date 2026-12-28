<script lang="ts">
    import { onMount } from "svelte";
    import { SettingsAccount, SettingsGroup } from "@milo-platform/ui/settings";
    import { ConfirmDialog } from "@milo-platform/ui/confirm-dialog";
    import { FormFields } from "@milo-platform/ui/form-field";
    import { Button } from "@milo-platform/ui/button";
    import { ErrorState } from "@milo-platform/ui/error-state";
    import { InlineStatus } from "@milo-platform/ui/inline-status";
    import { LoadingState } from "@milo-platform/ui/loading-state";
    import type { CardDAVStatus, ContactClient } from "./client";
    import { translator, type Locale } from "./i18n";

    let { client, locale, onChanged, onStatus, focusOnMount }: {
        onStatus?: (dirty: boolean, saving: boolean) => void;
        client: ContactClient; locale: Locale; onChanged?: () => void; focusOnMount?: boolean;
    } = $props();
    const t = $derived(translator(locale));
    const scope = new AbortController();
    let status = $state.raw<CardDAVStatus>();
    let pending = $state(false);
    let failed = $state(false);
    let confirmation: ConfirmDialog;
    let connection = $state<HTMLFormElement>();
    let dirty = $state(false);
    const fields = $derived(([
        { id: "endpoint", name: t("carddavEndpoint"), type: "url", max: 1024, autocomplete: "off" },
        { id: "username", name: t("carddavUsername"), type: "text", max: 256, autocomplete: "username" },
        { id: "password", name: t("carddavPassword"), type: "password", max: 512, autocomplete: "current-password" },
    ] as const).map(field => ({ ...field, required: true, defaultValue: "" })));
    $effect(() => onStatus?.(dirty, pending || (busy && status?.operation === "connect")));
    let disconnectJob: string | undefined;
    let lastJob = "";
    let request = 0;
    let busy = $derived(pending || status?.state === "running");
    function accept(value: CardDAVStatus) {
        status = value;
        if (value.account) dirty = false;
        failed = false;
        if (value.job && value.job !== lastJob && value.state === "done") {
            lastJob = value.job;
            if (value.operation === "sync") onChanged?.();
        }
    }
    async function refresh() {
        if (pending) return;
        const id = ++request;
        try {
            const result = await client.cardDAV({ command: "status" }, scope.signal);
            if (!scope.signal.aborted && id === request) accept(result);
        } catch { if (!scope.signal.aborted && id === request) failed = true; }
    }
    async function run(input: Parameters<ContactClient["cardDAV"]>[0]) {
        if (busy) return;
        pending = true;
        failed = false;
        const id = ++request;
        try {
            const result = await client.cardDAV(input, scope.signal);
            if (!scope.signal.aborted && id === request) accept(result);
        } catch { if (!scope.signal.aborted && id === request) failed = true; }
        finally { if (!scope.signal.aborted) pending = false; }
    }
    async function disconnect() {
        pending = true;
        failed = false;
        request++;
        try {
            let result = await client.cardDAV({ command: "status" }, scope.signal);
            if (!disconnectJob && result.account) {
                if (result.operation !== "disconnect" || result.state !== "running")
                    result = await client.cardDAV({ command: "disconnect" }, scope.signal);
                disconnectJob = result.job;
            }
            while (result.job === disconnectJob && result.state === "running") {
                accept(result);
                await new Promise(resolve => setTimeout(resolve, 500));
                scope.signal.throwIfAborted();
                result = await client.cardDAV({ command: "status" }, scope.signal);
            }
            scope.signal.throwIfAborted();
            accept(result);
            disconnectJob = undefined;
            if (result.account || result.state === "failed") throw Error("CardDAV disconnect failed");
        } finally { if (!scope.signal.aborted) pending = false; }
    }
    function connect(event: SubmitEvent & { currentTarget: HTMLFormElement }) {
        event.preventDefault();
        if (busy) return;
        const form = event.currentTarget;
        const data = new FormData(form);
        const password = String(data.get("password") ?? "");
        const input = form.elements.namedItem("password");
        if (input instanceof HTMLInputElement) input.value = "";
        void run({ command: "connect", endpoint: String(data.get("endpoint") ?? ""),
            username: String(data.get("username") ?? ""), password });
    }
    onMount(() => {
        void refresh();
        const timer = setInterval(() => { void refresh(); }, 1800);
        return () => { scope.abort(); clearInterval(timer); };
    });
</script>

<SettingsGroup title={t("carddavTitle")} description={t("carddavHelp")} {focusOnMount}>
    {#if failed}
        <ErrorState message={t("carddavFailed")}>
            {#snippet retry()}<Button variant="outline" disabled={busy} onclick={refresh}>{t("retry")}</Button>{/snippet}
        </ErrorState>
    {/if}
    {#if status?.account}
        <SettingsAccount name={status.account.username} identity={status.account.endpoint} status={t("carddavConnected")}>
            {#snippet summary()}
                {#if busy}<InlineStatus message={t("carddavWorking")} />{/if}
                {#if status?.state === "failed"}
                    <ErrorState message={t(status.error === "keyring" ? "carddavKeyring" : "carddavFailed")}
                        retry={status.operation === "sync" ? retrySync : undefined} />
                {:else if status?.state === "done" && status.operation === "sync"}
                    <InlineStatus message={t("carddavSynced")} />
                    <p>{t("carddavTotal")}: {status.total} · {t("carddavAdded")}: {status.added} · {t("carddavUpdated")}: {status.updated}</p>
                    {#if status.conflicts || status.missing}
                        <p>{t("carddavConflicts")}: {status.conflicts} · {t("carddavMissing")}: {status.missing}</p>
                        <p class="milo-settings-description">{t("carddavConflictHelp")}</p>
                    {/if}
                {/if}
            {/snippet}
            {#snippet actions()}
                <Button variant="outline" disabled={busy} onclick={() => run({ command: "sync" })}>{t("carddavSync")}</Button>
                <Button variant="ghost" disabled={busy} onclick={(event: MouseEvent & { currentTarget: HTMLElement }) => confirmation.show(event.currentTarget)}>{t("carddavDisconnect")}</Button>
            {/snippet}
        </SettingsAccount>
    {:else if status}
        <form bind:this={connection} class="milo-form carddav-form" onsubmit={connect}
            oninput={event => { dirty = Array.from(event.currentTarget.querySelectorAll("input")).some(input => !!input.value); }}>
            <FormFields {fields} values={{}} disabled={busy}>
                {#snippet children(field, control)}
                    <input {...control} name={field.id} type={field.type} maxlength={field.max} autocomplete={field.autocomplete}
                        placeholder={field.id === "endpoint" ? "https://…" : undefined} />
                {/snippet}
            </FormFields>
            <div class="milo-settings-form-actions">
                <Button type="reset" variant="ghost" disabled={busy || !dirty} onclick={() => dirty = false}>{t("cancel")}</Button>
                <Button type="submit" disabled={busy}>{t("carddavConnect")}</Button>
            </div>
        </form>
    {:else if !failed}
        <LoadingState message={t("loading")} />
    {/if}
    {#if !status?.account && busy}<InlineStatus message={t("carddavWorking")} />{/if}
    {#if !status?.account && status?.state === "failed"}
        <ErrorState message={t(status.error === "keyring" ? "carddavKeyring" : "carddavFailed")} />
    {/if}
</SettingsGroup>
<ConfirmDialog bind:this={confirmation} title={t("carddavDisconnect")} description={status?.account &&
    status.account.username + " · " + t("carddavDisconnectHelp")} confirmLabel={t("carddavDisconnect")}
    cancelLabel={t("cancel")} errorMessage={t("carddavFailed")} confirm={disconnect} destructive
    fallback={() => connection?.querySelector("input") ?? undefined} />

{#snippet retrySync()}
    <Button size="sm" variant="outline" disabled={busy} onclick={() => run({ command: "sync" })}>{t("retry")}</Button>
{/snippet}

<style>
    .carddav-form { display: grid; gap: var(--milo-space-3); min-inline-size: 0; }
    .carddav-address { overflow-wrap: anywhere; color: var(--muted-foreground); }
</style>
