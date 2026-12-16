<script lang="ts">
    import { onMount } from "svelte";
    import { SettingsGroup, SettingsRow } from "@milo-platform/ui/settings";
    import { ConfirmDialog } from "@milo-platform/ui/confirm-dialog";
    import { FormField } from "@milo-platform/ui/form-field";
    import { Button } from "@milo-platform/ui/button";
    import { ErrorState } from "@milo-platform/ui/error-state";
    import { InlineStatus } from "@milo-platform/ui/inline-status";
    import { LoadingState } from "@milo-platform/ui/loading-state";
    import type { CardDAVStatus, ContactClient } from "./client";
    import { translator, type Locale } from "./i18n";

    let { client, locale, onChanged }: { client: ContactClient; locale: Locale; onChanged?: () => void } = $props();
    const t = $derived(translator(locale));
    const scope = new AbortController();
    let status = $state.raw<CardDAVStatus>();
    let pending = $state(false);
    let failed = $state(false);
    let confirmation: ConfirmDialog;
    let endpointInput = $state<HTMLInputElement | null>(null);
    let disconnectJob: string | undefined;
    let lastJob = "";
    let request = 0;
    let busy = $derived(pending || status?.state === "running");
    function accept(value: CardDAVStatus) {
        status = value;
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
            let result = await client.cardDAV({ command: disconnectJob ? "status" : "disconnect" }, scope.signal);
            disconnectJob ??= result.job;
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

<SettingsGroup title={t("carddavTitle")} description={t("carddavHelp")}>
    {#if failed}
        <ErrorState message={t("carddavFailed")}>
            {#snippet retry()}<Button variant="outline" disabled={busy} onclick={refresh}>{t("retry")}</Button>{/snippet}
        </ErrorState>
    {/if}
    {#if status?.account}
        <SettingsRow>
            <strong>{status.account.username}</strong>
            <p class="carddav-address">{status.account.endpoint}</p>
            <InlineStatus message={t("carddavConnected")} />
            {#snippet actions()}
                <Button variant="outline" disabled={busy} onclick={() => run({ command: "sync" })}>{t("carddavSync")}</Button>
                <Button variant="ghost" disabled={busy} onclick={(event) => confirmation.show(event.currentTarget)}>{t("carddavDisconnect")}</Button>
            {/snippet}
        </SettingsRow>
    {:else if status}
        <form class="milo-form carddav-form" onsubmit={connect}>
            <FormField label={t("carddavEndpoint")} required>
                {#snippet children(control)}
                    <input {...control} bind:this={endpointInput} name="endpoint" type="url" required maxlength="1024" placeholder="https://…" disabled={busy} autocomplete="off" />
                {/snippet}
            </FormField>
            <FormField label={t("carddavUsername")} required>
                {#snippet children(control)}
                    <input {...control} name="username" required maxlength="256" disabled={busy} autocomplete="username" />
                {/snippet}
            </FormField>
            <FormField label={t("carddavPassword")} required>
                {#snippet children(control)}
                    <input {...control} name="password" type="password" required maxlength="512" disabled={busy} autocomplete="current-password" />
                {/snippet}
            </FormField>
            <div class="carddav-actions"><Button type="submit" disabled={busy}>{t("carddavConnect")}</Button></div>
        </form>
    {:else if !failed}
        <LoadingState message={t("loading")} />
    {/if}
    {#if busy}<InlineStatus message={t("carddavWorking")} />{/if}
    {#if status?.state === "failed"}
        <ErrorState message={t(status.error === "keyring" ? "carddavKeyring" : "carddavFailed")} />
    {:else if status?.state === "done" && status.operation === "sync"}
        <SettingsRow>
            <strong>{t("carddavSynced")}</strong>
            <p>{t("carddavTotal")}: {status.total} · {t("carddavAdded")}: {status.added} · {t("carddavUpdated")}: {status.updated}</p>
            {#if status.conflicts || status.missing}
                <p>{t("carddavConflicts")}: {status.conflicts} · {t("carddavMissing")}: {status.missing}</p>
                <p class="milo-settings-description">{t("carddavConflictHelp")}</p>
            {/if}
        </SettingsRow>
    {/if}
</SettingsGroup>
<ConfirmDialog bind:this={confirmation} title={t("carddavDisconnect")} description={status?.account &&
    status.account.username + " · " + t("carddavDisconnectHelp")} confirmLabel={t("carddavDisconnect")}
    cancelLabel={t("cancel")} errorMessage={t("carddavFailed")} confirm={disconnect} destructive
    fallback={() => endpointInput ?? undefined} />

<style>
    .carddav-form { display: grid; gap: var(--milo-space-3); min-inline-size: 0; }
    .carddav-actions { display: flex; justify-content: flex-end; }
    .carddav-address { overflow-wrap: anywhere; color: var(--muted-foreground); }
</style>
