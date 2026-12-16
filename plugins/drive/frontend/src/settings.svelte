<script lang="ts">
    import { onMount } from "svelte";
    import { Button } from "@milo-platform/ui/button";
    import { FormField } from "@milo-platform/ui/form-field";
    import { Input } from "@milo-platform/ui/input";
    import { InlineStatus } from "@milo-platform/ui/inline-status";
    import { SettingsContent, SettingsGroup, SettingsRow } from "@milo-platform/ui/settings";
    import { Checkbox } from "@milo-platform/ui/checkbox";
    import { Select } from "@milo-platform/ui/select";
    import { ArrowUp, ArrowDown } from "@lucide/svelte";
    import { Switch } from "@milo-platform/ui/switch";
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
    const id = $props.id();
    const layoutID = id + "-layout";

    async function refresh() {
        const [status, prefs] = await Promise.all([client.account(), client.preferences()]);
        account = status;
        settings = prefs;
        path = prefs.downloadDir;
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
    function patch(value: Partial<Preferences>) {
        return run(async () => { settings = await client.setPreferences(value); });
    }
    async function finish() {
        await client.finishAuth(code, clientSecret);
        clientSecret = "";
        code = ""; address = ""; auth = false;
        await refresh();
    }
    function toggleColumn(id: DriveColumn, checked: boolean) {
        if (!settings || id === "name") return;
        const columns = settings.columns ?? defaultDriveColumns;
        void patch({ columns: checked ? [...columns, id] : columns.filter(column => column !== id) });
    }
    function moveColumn(id: DriveColumn, delta: number) {
        if (!settings) return;
        const columns = [...(settings.columns ?? defaultDriveColumns)];
        const index = columns.indexOf(id);
        const target = index + delta;
        if (index < 1 || target < 1 || target >= columns.length) return;
        [columns[index], columns[target]] = [columns[target], columns[index]];
        void patch({ columns });
    }
    onMount(() => {
        const scope = new AbortController();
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
                    <Button disabled={busy} variant="outline" onclick={() => { auth = !auth; }}>
                        {t(currentAccount.status === "disconnected" || currentAccount.status === "keyring" ? "connect" : "reauthorize")}
                    </Button>
                    {#if currentAccount.status !== "disconnected" && currentAccount.status !== "keyring"}
                        <Button disabled={busy} variant="outline" onclick={() => run(async () => {
                            await client.disconnect(); clientSecret = ""; code = ""; address = ""; auth = false; await refresh();
                        })}>{t("disconnect")}</Button>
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
            <form class="plugin-stack" onsubmit={(event) => { event.preventDefault(); void patch({ downloadDir: path.trim() }); }}>
                <FormField label={t("downloadFolder")} required disabled={busy}>
                    {#snippet children(control)}<Input {...control} bind:value={path} maxlength={4096} />{/snippet}
                </FormField>
                <Button type="submit" variant="outline" disabled={busy || path.trim() === currentSettings.downloadDir}>{t("save")}</Button>
            </form>
            {@render option("askDownload", currentSettings.askDownload, (checked) => patch({ askDownload: checked }), !currentAccount.picker)}
            {#if !currentAccount.picker}<InlineStatus message={t("pickerUnavailable")} />{/if}
        </SettingsGroup>
        <SettingsGroup title={t("display")}>
            <SettingsRow>
                <label for={layoutID}>{t("defaultView")}</label>
                {#snippet actions()}
                    <Select id={layoutID} class="milo-settings-select" disabled={busy} value={currentSettings.layout}
                        onchange={(event) => {
                            const layout = event.currentTarget.value as Layout;
                            event.currentTarget.value = currentSettings.layout;
                            if (!busy && layout !== currentSettings.layout) void patch({ layout });
                        }}>
                        {#each ["table", "list", "grid"] as layout (layout)}
                            <option value={layout}>{t(layout as Layout)}</option>
                        {/each}
                    </Select>
                {/snippet}
            </SettingsRow>
            {@render option("foldersFirst", currentSettings.foldersFirst, (checked) => patch({ foldersFirst: checked }))}
            {@render option("images", currentSettings.images, (checked) => patch({ images: checked }))}
            {@render option("restoreFolder", currentSettings.restoreFolder, (checked) => patch({ restoreFolder: checked }))}
        </SettingsGroup>
        <SettingsGroup title={t("columns")}>
            {@const visible = currentSettings.columns ?? defaultDriveColumns}
            {#each [...visible, ...driveColumns.filter(id => !visible.includes(id))] as id (id)}
                <SettingsRow>
                    <label class="plugin-row"><Checkbox checked={visible.includes(id)} disabled={busy || id === "name"}
                        onchange={(event) => toggleColumn(id, event.currentTarget.checked)} />{t(id)}</label>
                    {#snippet actions()}
                        {#if id !== "name" && visible.includes(id)}
                            <Button size="icon-sm" variant="ghost" disabled={busy || visible.indexOf(id) <= 1} aria-label={t("moveColumn") + " · " + t(id) + " ↑"} onclick={() => moveColumn(id, -1)}><ArrowUp /></Button>
                            <Button size="icon-sm" variant="ghost" disabled={busy || visible.indexOf(id) === visible.length - 1} aria-label={t("moveColumn") + " · " + t(id) + " ↓"} onclick={() => moveColumn(id, 1)}><ArrowDown /></Button>
                        {/if}
                    {/snippet}
                </SettingsRow>
            {/each}
            <SettingsRow>
                {t("resetColumns")}
                {#snippet actions()}<Button variant="outline" disabled={busy} onclick={() => patch({ columns: [...defaultDriveColumns] })}>{t("resetColumns")}</Button>{/snippet}
            </SettingsRow>
        </SettingsGroup>
        <SettingsGroup title={t("advanced")}>
            {@render option("confirmTrash", currentSettings.confirmTrash, (checked) => patch({ confirmTrash: checked }))}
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

{#snippet option(label: Key, checked: boolean, update: (value: boolean) => void, disabled = false)}
    <SettingsRow>
        {t(label)}
        {#snippet actions()}<Switch aria-label={t(label)} disabled={disabled || busy} bind:checked={() => checked, (next) => { if (!disabled && !busy && next !== checked) update(next); }} />{/snippet}
    </SettingsRow>
{/snippet}
