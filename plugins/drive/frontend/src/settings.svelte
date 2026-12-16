<script lang="ts">
    import { onMount } from "svelte";
    import { SvelteMap, SvelteSet } from "svelte/reactivity";
    import { Button } from "@milo-platform/ui/button";
    import { FormField } from "@milo-platform/ui/form-field";
    import { ConfirmDialog } from "@milo-platform/ui/confirm-dialog";
    import { Input } from "@milo-platform/ui/input";
    import { InlineStatus } from "@milo-platform/ui/inline-status";
    import { SettingsContent, SettingsGroup, SettingsRow, SettingsChoice, SettingsToggle } from "@milo-platform/ui/settings";
    import { Checkbox } from "@milo-platform/ui/checkbox";
    import { ArrowUp, ArrowDown } from "@lucide/svelte";
    import { Toolbar } from "@milo-platform/ui/toolbar";
    import { ErrorState } from "@milo-platform/ui/error-state";
    import { LoadingState } from "@milo-platform/ui/loading-state";
    import { sizeLabel } from "../../shared/client";
    import { DriveError, driveColumns, defaultDriveColumns, type DriveColumn, type SyncStatus, type Account, type Bridge, type DesktopClient, type Layout, type Preferences } from "../../shared/desktop-client";
    import { errorLabel } from "../../shared/desktop-presentation";
    import { translator, type Key, type Locale } from "../../shared/i18n";

    let { bridge, client, locale }: { bridge: Bridge; client: DesktopClient; locale: Locale } = $props();
    let t = $derived(translator(locale));
    let account = $state.raw<Account>();
    let settings = $state.raw<Preferences>();
    let syncStatus = $state.raw<SyncStatus>();
    const syncLabels = { idle: "syncIdle", waiting: "syncWaiting", scanning: "syncScanning", paused: "syncPaused", complete: "syncComplete" } as const;
    let clientID = $state("");
    let code = $state("");
    let clientSecret = $state("");
    let address = $state("");
    let path = $state("");
    let busy = $state(false);
    let auth = $state(false);
    let failure = $state("");
    let notice = $state<Key>();
    let disconnectConfirmation: ConfirmDialog;
    let connectButton = $state<HTMLButtonElement | null>(null);
    let disconnectError = $state("");
    type PreferenceKey = keyof Preferences;
    const saving = new SvelteSet<PreferenceKey>();
    const saveErrors = new SvelteMap<PreferenceKey, { message: string; retry: () => void }>();
    const scope = new AbortController();
    let preferenceRevision = 0;
    let writes = Promise.resolve();
    const layouts: readonly Layout[] = ["table", "list", "grid"];

    function acceptPreferences(prefs: Preferences, savedPath = false) {
        if (savedPath || !settings || path === settings.downloadDir) path = prefs.downloadDir;
        settings = prefs;
    }
    async function refresh() {
        const revision = saving.size ? undefined : preferenceRevision;
        const [status, prefs] = await Promise.all([client.account(scope.signal), client.preferences(scope.signal)]);
        if (scope.signal.aborted) return;
        account = status;
        if (revision === preferenceRevision) acceptPreferences(prefs);
    }
    async function run(operation: () => Promise<void>) {
        if (busy) return;
        busy = true;
        failure = "";
        notice = undefined;
        try { await operation(); }
        catch (error) { failure = errorLabel(error, t); }
        finally { busy = false; }
    }
    function patch<K extends PreferenceKey>(key: K, value: Preferences[K]) {
        if (saving.has(key)) return;
        saving.add(key);
        saveErrors.delete(key);
        preferenceRevision++;
        // The API returns a complete preference snapshot, so apply writes in request order.
        writes = writes.then(async () => {
            try {
                if (scope.signal.aborted) return;
                const prefs = await client.setPreferences({ [key]: value });
                if (!scope.signal.aborted) acceptPreferences(prefs, key === "downloadDir");
            } catch (error) {
                if (!scope.signal.aborted) saveErrors.set(key, { message: errorLabel(error, t), retry: () => patch(key, value) });
            } finally { saving.delete(key); }
        });
    }
    async function finish() {
        await client.finishAuth(code, clientSecret);
        clientSecret = "";
        code = ""; address = ""; auth = false;
        await refresh();
    }
    async function disconnect() {
        busy = true;
        disconnectError = "";
        try {
            await client.disconnect();
        } catch (error) {
            disconnectError = errorLabel(error, t);
            throw error;
        } finally { busy = false; }
        clientSecret = ""; code = ""; address = ""; auth = false;
        if (account) account = { status: "disconnected", picker: account.picker };
        syncStatus = undefined;
    }
    function toggleColumn(id: DriveColumn, checked: boolean) {
        if (!settings || id === "name") return;
        const columns = settings.columns ?? defaultDriveColumns;
        patch("columns", checked ? [...columns, id] : columns.filter(column => column !== id));
    }
    function moveColumn(id: DriveColumn, delta: number) {
        if (!settings) return;
        const columns = [...(settings.columns ?? defaultDriveColumns)];
        const index = columns.indexOf(id);
        const target = index + delta;
        if (index < 1 || target < 1 || target >= columns.length) return;
        [columns[index], columns[target]] = [columns[target], columns[index]];
        patch("columns", columns);
    }
    onMount(() => {
        let pending = false;
        async function poll() {
            if (pending || document.hidden || account?.status !== "connected") return;
            pending = true;
            try { const value = await client.syncStatus(scope.signal); if (!scope.signal.aborted) syncStatus = value; }
            catch { /* Account settings report connection problems. */ }
            finally { pending = false; }
        }
        void run(refresh).then(poll);
        const release = bridge.onDataChanged(() => { if (!busy) void run(refresh); });
        const timer = setInterval(() => { void poll(); }, 5000);
        return () => { scope.abort(); clearInterval(timer); release(); };
    });
</script>

<SettingsContent>
    {#if failure}<ErrorState message={failure} />{/if}
    {#if notice}<InlineStatus message={t(notice)} />{/if}
    {#if !account || !settings}
        {#if busy}<LoadingState message={t("loading")} />
        {:else}<Button variant="outline" onclick={() => run(refresh)}>{t("retry")}</Button>{/if}
    {:else}
        {@const currentAccount = account}
        {@const currentSettings = settings}
        <SettingsGroup title={t("account")}>
            <SettingsRow>
                <strong>{currentAccount.displayName || currentAccount.login || t("yandex")}</strong>
                <p>{t(currentAccount.status)}{#if currentAccount.displayName && currentAccount.login} · {currentAccount.login}{/if}</p>
                {#if currentAccount.total !== undefined && currentAccount.used !== undefined && currentAccount.status === "connected"}
                    <p>{t("usedSpace")} {sizeLabel(currentAccount.used, locale)} · {t("freeSpace")} {sizeLabel(Math.max(0, currentAccount.total - currentAccount.used), locale)}</p>
                {/if}
                {#snippet actions()}
                    <Button bind:ref={connectButton} disabled={busy} variant="outline" onclick={() => { auth = !auth; }}>
                        {t(currentAccount.status === "disconnected" || currentAccount.status === "keyring" ? "connect" : "reauthorize")}
                    </Button>
                    {#if currentAccount.status !== "disconnected" && currentAccount.status !== "keyring"}
                        <Button disabled={busy} variant="outline" onclick={(event) => disconnectConfirmation.show(event.currentTarget)}>{t("disconnect")}</Button>
                    {/if}
                {/snippet}
            </SettingsRow>
            {#if auth}
                <form class="plugin-stack" onsubmit={(event) => {
                    event.preventDefault();
                    void run(address ? finish : async () => { address = await client.beginAuth(clientID); });
                }}>
                    <FormField label={t("clientID")} description={t("authHelp")} required disabled={busy || !!address}>
                        {#snippet children(control)}<Input {...control} bind:value={clientID} maxlength={128} autocomplete="off" />{/snippet}
                    </FormField>
                    {#if address}
                        <FormField label={t("clientSecret")} description={t("clientSecretHelp")} disabled={busy}>
                            {#snippet children(control)}<Input {...control} type="password" bind:value={clientSecret} maxlength={512} autocomplete="off" />{/snippet}
                        </FormField>
                        <FormField label={t("authCode")} required disabled={busy}>
                            {#snippet children(control)}<Input {...control} bind:value={code} maxlength={128} autocomplete="off" />{/snippet}
                        </FormField>
                        <FormField label={t("authURL")}>
                            {#snippet children(control)}<Input {...control} value={address} readonly onclick={(event) => event.currentTarget.select()} />{/snippet}
                        </FormField>
                    {/if}
                    <Toolbar>
                        <Button type="submit" disabled={busy || !(address ? code : clientID).trim()}>{t(address ? "connect" : "authorize")}</Button>
                        <Button variant="outline" disabled={busy} onclick={() => { address = ""; code = ""; clientSecret = ""; auth = false; }}>{t("cancel")}</Button>
                    </Toolbar>
                </form>
            {/if}
        </SettingsGroup>
        {#if currentAccount.status === "connected" && syncStatus}
            <SettingsGroup title={t("syncTitle")}>
                <SettingsRow>
                    <strong>{t(syncLabels[syncStatus.state])}</strong>
                    <p>{t("syncPages")}: {syncStatus.pages}</p>
                    {#if syncStatus.capped}<p>{t("syncCapped")}</p>{/if}
                    {#if syncStatus.lastComplete}<p>{t("syncLastComplete")}: {new Date(syncStatus.lastComplete).toLocaleString(locale)}</p>{/if}
                    {#if syncStatus.error}<p>{errorLabel(new DriveError(syncStatus.error), t)}</p>{/if}
                </SettingsRow>
            </SettingsGroup>
        {/if}
        <SettingsGroup title={t("transfers")}>
            <form class="plugin-stack" onsubmit={(event) => { event.preventDefault(); patch("downloadDir", path.trim()); }}>
                <FormField label={t("downloadFolder")} required disabled={saving.has("downloadDir")}>
                    {#snippet children(control)}
                        <Input {...control} bind:value={path} maxlength={4096} oninput={() => saveErrors.delete("downloadDir")} />
                    {/snippet}
                </FormField>
                {@render preferenceFeedback("downloadDir")}
                <Toolbar>
                    <Button type="submit" variant="outline" disabled={!path.trim() || path.trim() === currentSettings.downloadDir}
                        loading={saving.has("downloadDir")}>{t("save")}</Button>
                </Toolbar>
            </form>
            {@render option("askDownload", currentSettings.askDownload, !currentAccount.picker)}
            {#if !currentAccount.picker}<InlineStatus message={t("pickerUnavailable")} />{/if}
        </SettingsGroup>
        <SettingsGroup title={t("display")}>
            <SettingsChoice label={t("defaultView")} value={currentSettings.layout} disabled={saving.has("layout")}
                options={layouts.map(value => ({ value, label: t(value) }))} change={layout => patch("layout", layout)}>
                {#snippet feedback()}{@render preferenceFeedback("layout")}{/snippet}
            </SettingsChoice>
            {@render option("foldersFirst", currentSettings.foldersFirst)}
            {@render option("images", currentSettings.images)}
            {@render option("restoreFolder", currentSettings.restoreFolder)}
        </SettingsGroup>
        <SettingsGroup title={t("columns")}>
            {@const visible = currentSettings.columns ?? defaultDriveColumns}
            {#each [...visible, ...driveColumns.filter(id => !visible.includes(id))] as id (id)}
                <SettingsRow>
                    <label class="plugin-row"><Checkbox checked={visible.includes(id)} disabled={saving.has("columns") || id === "name"}
                        onchange={(event) => toggleColumn(id, event.currentTarget.checked)} />{t(id)}</label>
                    {#snippet actions()}
                        {#if id !== "name" && visible.includes(id)}
                            <Button size="icon-sm" variant="ghost" disabled={saving.has("columns") || visible.indexOf(id) <= 1} aria-label={t("moveColumn") + " · " + t(id) + " ↑"} onclick={() => moveColumn(id, -1)}><ArrowUp /></Button>
                            <Button size="icon-sm" variant="ghost" disabled={saving.has("columns") || visible.indexOf(id) === visible.length - 1} aria-label={t("moveColumn") + " · " + t(id) + " ↓"} onclick={() => moveColumn(id, 1)}><ArrowDown /></Button>
                        {/if}
                    {/snippet}
                </SettingsRow>
            {/each}
            <SettingsRow>
                {t("resetColumns")}
                {@render preferenceFeedback("columns")}
                {#snippet actions()}<Button variant="outline" disabled={saving.has("columns")} onclick={() => patch("columns", [...defaultDriveColumns])}>{t("resetColumns")}</Button>{/snippet}
            </SettingsRow>
        </SettingsGroup>
        <SettingsGroup title={t("advanced")}>
            {@render option("confirmTrash", currentSettings.confirmTrash)}
            <SettingsRow>
                {t("clearCache")}
                {#snippet actions()}
                    <Button variant="outline" disabled={busy} onclick={() => run(async () => {
                        await client.clearCache(); notice = "cacheCleared";
                    })}>{t("clearCache")}</Button>
                {/snippet}
            </SettingsRow>
        </SettingsGroup>
    {/if}
</SettingsContent>
<ConfirmDialog bind:this={disconnectConfirmation} title={t("disconnect")}
    description={t("disconnectConfirm", account?.login || account?.displayName || t("yandex"))}
    confirmLabel={t("disconnect")} cancelLabel={t("cancel")} errorMessage={disconnectError || t("actionFailed")}
    confirm={disconnect} destructive fallback={() => connectButton ?? undefined} />

{#snippet option(key: "askDownload" | "foldersFirst" | "images" | "restoreFolder" | "confirmTrash", checked: boolean, disabled = false)}
    <SettingsToggle label={t(key)} {checked} disabled={disabled || saving.has(key)} change={value => patch(key, value)}>
        {#snippet feedback()}{@render preferenceFeedback(key)}{/snippet}
    </SettingsToggle>
{/snippet}

{#snippet preferenceFeedback(key: PreferenceKey)}
    {@const failed = saveErrors.get(key)}
    {#if failed}
        <ErrorState message={failed.message}>
            {#snippet retry()}<Button variant="outline" size="sm" onclick={failed.retry}>{t("retry")}</Button>{/snippet}
        </ErrorState>
    {:else if saving.has(key)}
        <InlineStatus message={t("savingSettings")} />
    {/if}
{/snippet}
