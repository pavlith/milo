<script lang="ts">
    import { onMount } from "svelte";
    import { SvelteMap, SvelteSet } from "svelte/reactivity";
    import { Button } from "@milo-platform/ui/button";
    import { FormField } from "@milo-platform/ui/form-field";
    import { ConfirmDialog } from "@milo-platform/ui/confirm-dialog";
    import { Input } from "@milo-platform/ui/input";
    import { InlineStatus } from "@milo-platform/ui/inline-status";
    import { SettingsAccount, SettingsContent, SettingsGroup, SettingsRow, SettingsChoice, SettingsToggle } from "@milo-platform/ui/settings";
    import { ColumnControls } from "@milo-platform/view/table";
    import { Toolbar } from "@milo-platform/ui/toolbar";
    import { ErrorState } from "@milo-platform/ui/error-state";
    import { LoadingState } from "@milo-platform/ui/loading-state";
    import { sizeLabel } from "../../shared/client";
    import { DriveError, driveColumns, defaultDriveColumns, type DriveColumn, type SyncStatus, type Account, type Bridge, type DesktopClient, type Layout, type Preferences } from "../../shared/desktop-client";
    import { errorLabel } from "../../shared/desktop-presentation";
    import { translator, type Key, type Locale } from "../../shared/i18n";

    let { bridge, client, locale, section }: { section?: string; bridge: Bridge; client: DesktopClient; locale: Locale } = $props();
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
    type Operation = "load" | "account" | "cache";
    const operationErrors = new SvelteMap<Operation, { message: string; retry: () => void }>();
    let notice = $state<Key>();
    let disconnectConfirmation: ConfirmDialog;
    let connectButton = $state<HTMLButtonElement | null>(null);
    let disconnectError = $state("");
    type PreferenceKey = keyof Preferences;
    const saving = new SvelteSet<PreferenceKey>();
    const saveErrors = new SvelteMap<PreferenceKey, { message: string; retry: () => void }>();
    const scope = new AbortController();
    $effect(() => {
        const dirty = (!!settings && path !== settings.downloadDir) || !!(code || clientSecret || address || (auth && clientID));
        bridge.setDialogStatus(dirty, !!saving.size || (busy && auth));
    });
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
    async function run(operation: () => Promise<void>, target: Operation = "load") {
        if (busy) return;
        busy = true;
        operationErrors.delete(target);
        if (target === "cache") notice = undefined;
        try { await operation(); }
        catch (error) {
            if (!scope.signal.aborted) operationErrors.set(target, { message: errorLabel(error, t), retry: () => void run(operation, target) });
        }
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
        return writes;
    }
    async function finish() {
        await client.finishAuth(code, clientSecret);
        clientSecret = "";
        code = ""; address = ""; auth = false;
        try { await refresh(); }
        catch (error) {
            if (!scope.signal.aborted) operationErrors.set("load", { message: errorLabel(error, t), retry: () => void run(refresh) });
        }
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
    const columnPreferences = {
        get entries() {
            const visible = settings?.columns ?? defaultDriveColumns;
            return [...visible, ...driveColumns.filter(id => !visible.includes(id))].map(id => ({
                visible: visible.includes(id),
                column: { id, title: t(id), reorderable: id !== "name" && visible.includes(id) },
            }));
        },
        canToggle({ column }: { column: { id: string } }) { return column.id !== "name"; },
        toggle(id: string) {
            const column = driveColumns.find(key => key === id);
            if (!settings || !column || column === "name") return;
            const visible = settings.columns ?? defaultDriveColumns;
            patch("columns", visible.includes(column) ? visible.filter(key => key !== column) : [...visible, column]);
        },
        move(id: string, before: string) {
            const visible = [...(settings?.columns ?? defaultDriveColumns)];
            const from = visible.findIndex(column => column === id);
            const target = visible.findIndex(column => column === before);
            if (from < 1 || target < 1 || from === target) return;
            const [column] = visible.splice(from, 1);
            visible.splice(target, 0, column);
            return patch("columns", visible);
        },
        reset() { patch("columns", [...defaultDriveColumns]); },
    };
    onMount(() => {
        let pending = false;
        async function poll() {
            if (pending || account?.status !== "connected") return;
            pending = true;
            try { const value = await client.syncStatus(scope.signal); if (!scope.signal.aborted) syncStatus = value; }
            catch { /* Account settings report connection problems. */ }
            finally { pending = false; }
        }
        void run(refresh).then(poll);
        const release = bridge.onVisibleDataChanged(() => { if (!busy) void run(refresh); });
        const stopPoll = bridge.pollWhileVisible(5000, poll);
        return () => { scope.abort(); stopPoll(); release(); };
    });
</script>

<SettingsContent focus={section}>
    {@render operationFeedback("load")}
    {#if !account || !settings}
        {#if busy}<LoadingState message={t("loading")} />
        {/if}
    {:else}
        {@const currentAccount = account}
        {@const currentSettings = settings}
        <SettingsGroup title={t("account")} fieldID="account">
            <SettingsAccount name={currentAccount.displayName || currentAccount.login || t("yandex")} status={t(currentAccount.status)}
                identity={currentAccount.displayName && currentAccount.login ? currentAccount.login : undefined}>
                {#snippet summary()}
                    {@render operationFeedback("account")}
                    {#if currentAccount.status === "connected"}
                        {#if currentAccount.total !== undefined && currentAccount.used !== undefined}
                            <p>{t("usedSpace")} {sizeLabel(currentAccount.used, locale)} · {t("freeSpace")} {sizeLabel(Math.max(0, currentAccount.total - currentAccount.used), locale)}</p>
                        {/if}
                        {#if syncStatus}
                            <InlineStatus message={t(syncLabels[syncStatus.state])} />
                            <p>{t("syncPages")}: {syncStatus.pages}</p>
                            {#if syncStatus.capped}<p>{t("syncCapped")}</p>{/if}
                            {#if syncStatus.lastComplete}<p>{t("syncLastComplete")}: {new Date(syncStatus.lastComplete).toLocaleString(locale)}</p>{/if}
                            {#if syncStatus.error}<ErrorState message={errorLabel(new DriveError(syncStatus.error), t)} />{/if}
                        {/if}
                    {/if}
                {/snippet}
                {#snippet actions()}
                    <Button bind:ref={connectButton} disabled={busy} variant="outline" onclick={() => { auth = !auth; }}>
                        {t(currentAccount.status === "disconnected" || currentAccount.status === "keyring" ? "connect" : "reauthorize")}
                    </Button>
                    {#if currentAccount.status !== "disconnected" && currentAccount.status !== "keyring"}
                        <Button disabled={busy} variant="outline" onclick={(event: MouseEvent & { currentTarget: HTMLElement }) => disconnectConfirmation.show(event.currentTarget)}>{t("disconnect")}</Button>
                    {/if}
                {/snippet}
            </SettingsAccount>
            {#if auth}
                <form class="plugin-stack" onsubmit={(event) => {
                    event.preventDefault();
                    void run(address ? finish : async () => { address = await client.beginAuth(clientID); }, "account");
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
                    <Toolbar class="milo-settings-form-actions">
                        <Button type="submit" disabled={busy || !(address ? code : clientID).trim()}>{t(address ? "connect" : "authorize")}</Button>
                        <Button variant="outline" disabled={busy} onclick={() => { address = ""; code = ""; clientSecret = ""; auth = false; }}>{t("cancel")}</Button>
                    </Toolbar>
                </form>
            {/if}
        </SettingsGroup>
        <SettingsGroup title={t("transfers")} fieldID="transfers">
            <form class="plugin-stack" onsubmit={(event) => { event.preventDefault(); patch("downloadDir", path.trim()); }}>
                <FormField fieldID="download-folder" label={t("downloadFolder")} required disabled={saving.has("downloadDir")}>
                    {#snippet children(control)}
                        <Input {...control} bind:value={path} maxlength={4096} oninput={() => saveErrors.delete("downloadDir")} />
                    {/snippet}
                </FormField>
                {@render preferenceFeedback("downloadDir")}
                <Toolbar class="milo-settings-form-actions">
                    <Button type="button" variant="ghost" disabled={saving.has("downloadDir") || path === currentSettings.downloadDir}
                        onclick={() => { path = currentSettings.downloadDir; saveErrors.delete("downloadDir"); }}>{t("cancel")}</Button>
                    <Button type="submit" variant="outline" disabled={!path.trim() || path.trim() === currentSettings.downloadDir}
                        loading={saving.has("downloadDir")}>{t("save")}</Button>
                </Toolbar>
            </form>
            {@render option("askDownload", currentSettings.askDownload, !currentAccount.picker)}
            {#if !currentAccount.picker}<InlineStatus message={t("pickerUnavailable")} />{/if}
        </SettingsGroup>
        <SettingsGroup title={t("display")} fieldID="display">
            <SettingsChoice label={t("defaultView")} fieldID="layout" value={currentSettings.layout} disabled={saving.has("layout")}
                options={layouts.map(value => ({ value, label: t(value) }))} change={layout => patch("layout", layout)}>
                {#snippet feedback()}{@render preferenceFeedback("layout")}{/snippet}
            </SettingsChoice>
            {@render option("foldersFirst", currentSettings.foldersFirst)}
            {@render option("images", currentSettings.images)}
            {@render option("restoreFolder", currentSettings.restoreFolder)}
        </SettingsGroup>
        <SettingsGroup title={t("columns")} fieldID="columns">
            <ColumnControls columns={columnPreferences} disabled={saving.has("columns")} resetLabel={t("resetColumns")}
                moveLabel={title => t("moveColumn") + " · " + title} hint={t("moveColumnHint")} />
            {@render preferenceFeedback("columns")}
        </SettingsGroup>
        <SettingsGroup title={t("advanced")} fieldID="advanced">
            {@render option("confirmTrash", currentSettings.confirmTrash)}
            <SettingsRow fieldID="clear-cache">
                {t("clearCache")}
                {@render operationFeedback("cache")}
                {#if notice}<InlineStatus message={t(notice)} />{/if}
                {#snippet actions()}
                    <Button variant="outline" disabled={busy} onclick={() => run(async () => {
                        await client.clearCache(); notice = "cacheCleared";
                    }, "cache")}>{t("clearCache")}</Button>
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
    <SettingsToggle fieldID={key.replace(/[A-Z]/g, letter => "-" + letter.toLowerCase())} label={t(key)} {checked} disabled={disabled || saving.has(key)} change={value => patch(key, value)}>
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

{#snippet operationFeedback(target: Operation)}
    {@const failed = operationErrors.get(target)}
    {#if failed}
        <ErrorState message={failed.message}>
            {#snippet retry()}<Button variant="outline" size="sm" disabled={busy} onclick={failed.retry}>{t("retry")}</Button>{/snippet}
        </ErrorState>
    {/if}
{/snippet}
