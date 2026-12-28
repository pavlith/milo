<script lang="ts">
    import { ErrorState } from "@milo-platform/ui/error-state";
    import { LoadingState } from "@milo-platform/ui/loading-state";
    import { EmptyState } from "@milo-platform/ui/empty-state";
    import { InlineStatus } from "@milo-platform/ui/inline-status";
    import { SettingsAccount, SettingsContent, SettingsGroup, SettingsRow, SettingsChoice } from "@milo-platform/ui/settings";
    import { FormField } from "@milo-platform/ui/form-field";
    import { SvelteSet } from "svelte/reactivity";
    import { onMount, untrack } from "svelte";
    import type { Account, Density, Locale, MailClient, OAuthProvider } from "./shared/client";
    import { dateFormatter, jobLabel, translator, type Label } from "./shared/i18n";
    import { paged } from "@milo-platform/view/pagination";
    import { observeStatus } from "./shared/status.svelte";
    import SMTPForm from "./shared/smtp-form.svelte";
    import AccountForm from "./shared/account-form.svelte";
    import { Button, buttonVariants } from "@milo-platform/ui/button";

    let {
        client,
        locale,
        mobile = false,
        section,
        onStatus,
    }: { client: MailClient; locale: Locale; mobile?: boolean; section?: string; onStatus?: (dirty: boolean, saving: boolean) => void } = $props();
    let t = $derived(translator(locale));
    let date = $derived(dateFormatter(locale));
    let available = $state(false);
    let providers = $state.raw<OAuthProvider[]>([]);
    let oauthAddress = $state("");
    const oauthLifetime = new AbortController();
    function connectOAuth(provider:OAuthProvider, account?:Account){
        const address=(account?.address ?? oauthAddress).trim();
        if(!address || job.busy)return;
        void job.start("oauth",{provider,address,account:account?.id ?? ""});
    }
    let density = $state<Density>();
    let densityPending = $state(false);
    let densityLoadFailed = $state(false);
    let densityRetry = $state<Density>();
    let densityRevision = 0;
    let demo = $state<"" | "running" | "done" | "failed">("");
    let invalidPassword = $state("");
    let syncAccount = $state("");
    let addForm = $state(untrack(() => section === "add"));

    const drafts = new SvelteSet<string>();
    const formKey = (kind: string, id = "") => kind + ":" + id;
    function edit(key: string, dirty: boolean) {
        if (!onStatus) return;
        if (dirty) drafts.add(key);
        else drafts.delete(key);
    }
    $effect(() => {
        if (!mobile && section === "add") addForm = true;
    });
    $effect(() => {
        if (!onStatus) return;
        const current = job.current;
        const mine = current?.id && current.id === job.lastStarted;
        if (mine && current.state === "done" && current.kind) {
            drafts.delete(formKey(current.kind, current.kind === "add" ? "" : current.accountId));
            if (current.kind === "oauth") oauthAddress = "";
        }
    });
    $effect(() => {
        const kind = job.pending || (job.current?.id === job.lastStarted && job.current?.state === "running" && job.current.kind);
        onStatus?.(!!drafts.size || !!oauthAddress, !!kind && ["add", "update", "password", "smtp", "oauth"].includes(kind));
    });

    const list = paged(
        async (after, signal) => {
            const page = await client.accounts(after, true, signal);
            if (!after && !signal.aborted) available = page.available;
            return { items: page.accounts, next: page.next };
        },
        "",
        (item: Account) => item.id
    );

    async function reload() {
        await list.refresh();
    }
    const job = observeStatus(
        untrack(() => client),
        () => {
            void reload();
            void loadDensity();
        }
    );

    async function loadDensity() {
        if (densityPending) return;
        const request = ++densityRevision;
        try {
            const value = await client.density();
            if (request === densityRevision) { density = value; densityLoadFailed = false; }
        } catch {
            if (request === densityRevision && !density) densityLoadFailed = true;
        }
    }

    async function saveDensity(value: Density) {
        if (densityPending) return;
        densityRevision++;
        densityPending = true;
        densityRetry = undefined;
        try {
            await client.setDensity(value);
            density = value;
        } catch {
            densityRetry = value;
        } finally {
            densityPending = false;
        }
    }

    async function createDemo() {
        demo = "running";
        try {
            await client.demo();
            demo = "done";
        } catch {
            demo = "failed";
        }
    }

    function replacePassword(event: SubmitEvent & { currentTarget: HTMLFormElement }, account: string) {
        event.preventDefault();
        const input = event.currentTarget.querySelector<HTMLInputElement>("input[type=password]")!;
        const password = input.value;
        input.value = "";
        invalidPassword = !password || new TextEncoder().encode(password).length > 512 || /[\r\n\0]/.test(password) ? account : "";
        if (!invalidPassword) void job.start("password", { account, password });
    }

    const rejected: Record<NonNullable<typeof job.rejected>, Label> = {
        sync: "syncStartFailed",
        add: "saveFailed",
        update: "connectionFailed",
        password: "passwordFailed",
        cancel: "cancelFailed",
        seen: "seenFailed",
        favorite: "favoriteFailed",
        move: "moveFailed",
        smtp: "smtpFailed",
        send: "sendFailed",
        hydrate: "contentFailed",
        attachment: "contentFailed",
        folder: "folderOperationFailed",
        oauth: "oauthFailed",
    };
    onMount(() => {
        void reload();
        void loadDensity();
        if(!mobile)void client.oauthProviders(oauthLifetime.signal).then(result=>{
            if(!oauthLifetime.signal.aborted)providers=result;
        }).catch(()=>{});
        return () => {list.invalidate();oauthLifetime.abort();};
    });
</script>

<SettingsContent {mobile} focus={section === "density" || section === "developers" ? section : undefined} class={["mail-ui milo-form mail-settings", mobile && "mail-touch"].filter(Boolean).join(" ")}>
    <SettingsGroup title={t("accounts")} focusOnMount={section === "add" || section === "smtp" || (!mobile && section === "synchronization")}>
        {#snippet actions()}
            {#if available}
                <Button variant="primary" aria-expanded={addForm} aria-controls="mail-add-account" onclick={() => (addForm = !addForm)}>
                    <span aria-hidden="true">{addForm ? "−" : "+"}</span>{t("add")}
                </Button>
            {/if}
        {/snippet}
        {#if list.loading && !list.loaded}<LoadingState message={t("loading")} />{/if}
        {#if list.failed}
            <ErrorState class="mail-error" message={t("accountsFailed")}>
                {#snippet retry()}<Button variant="outline" onclick={reload}>{t("retry")}</Button>{/snippet}
            </ErrorState>
        {:else if list.loaded}
            {#if available}<InlineStatus message={t("storageReady")} />
            {:else}<ErrorState class="mail-error" message={t("storageUnavailable")}>
                {#snippet retry()}<Button variant="outline" onclick={reload}>{t("retry")}</Button>{/snippet}
            </ErrorState>{/if}
            {#if !list.items.length && !addForm}<EmptyState class="mail-settings-empty" message={t("noAccounts")} />{/if}
        {/if}

        {#if job.rejected && job.rejected !== "sync" && job.rejected !== "cancel"}
            <ErrorState class="mail-error" message={t(rejected[job.rejected])} />
        {:else if job.current?.kind && job.current.kind !== "sync" && job.current.kind !== "seen" && job.current.kind !== "favorite" && job.current.kind !== "move" && job.current.kind !== "send"}
            <p
                class:mail-error={job.current.state === "failed"}
                role={job.current.state === "failed" ? "alert" : "status"}
            >
                {t(jobLabel(job.current))}
            </p>
        {/if}

        {#if job.current?.kind === "oauth" && job.current.state === "running"}
            <Button variant="outline" disabled={!!job.pending} onclick={job.cancel}>{t("cancelSync")}</Button>
        {/if}
        {#if available}
            <div id="mail-add-account" hidden={!addForm}>
                {#if addForm || (!mobile && (drafts.has(formKey("add")) || oauthAddress))}
                    {#if !mobile && providers.length}
                        <div class="mail-settings-form mail-stack">
                            <FormField label={t("oauthAddress")} required>
                                {#snippet children(control)}
                                    <input {...control} type="email" bind:value={oauthAddress} maxlength="254" disabled={job.busy} autocomplete="email" />
                                {/snippet}
                            </FormField>
                            <div class="mail-flex mail-html-controls">
                                {#each providers as provider (provider)}
                                    <Button variant="outline" disabled={job.busy || !oauthAddress.trim()} onclick={()=>connectOAuth(provider)}>{t(provider === "google" ? "oauthGoogle" : "oauthMicrosoft")}</Button>
                                {/each}
                            </div>
                            <p class="mail-muted">{t("oauthBrowserHint")}</p>
                        </div>
                    {/if}
                    <div class="mail-settings-form"><AccountForm onDirty={mobile ? undefined : dirty => edit(formKey("add"), dirty)} {client} {t} disabled={job.busy} save={(args) => void job.start("add", args)} /></div>
                {/if}
            </div>
        {/if}

        {#if !mobile && job.unavailable}<ErrorState message={t("statusFailed")} />{/if}
        {#each list.items as account, index (account.id)}
            {#if mobile}
                <details class="mail-account">
                <summary class="milo-settings-row mail-account-summary">
                    <span class="milo-settings-copy mail-stack">
                        <strong>{account.address}</strong>
                        <span class="mail-muted">{account.host} · TLS {account.port} · {account.username}</span>
                    </span>
                    <span class={buttonVariants({ variant: "outline", class: "mail-manage-label" })}>{t("manage")} <span aria-hidden="true" class="mail-disclosure">⌄</span></span>
                </summary>
                    {@render accountForms(account)}
                </details>
            {:else}
                {@const smtpOpen = section === "smtp" && index === 0}
                {@const sync = job.current?.kind === "sync" && job.current.accountId === account.id ? job.current : undefined}
                <SettingsAccount name={account.address} status={account.lastSync ? t("lastSync") + " · " + date(account.lastSync) : t("noLastSync")}
                    manageLabel={t("manage")} initiallyOpen={smtpOpen}>
                    {#snippet summary()}
                        {#if syncAccount === account.id && (job.rejected === "sync" || job.rejected === "cancel")}
                            <ErrorState message={t(rejected[job.rejected])} />
                        {:else if sync?.state === "failed"}
                            <ErrorState message={t(jobLabel(sync))} />
                        {:else if sync}
                            <InlineStatus message={t(jobLabel(sync))} />
                        {/if}
                    {/snippet}
                    {#snippet actions()}
                        {#if sync?.state === "running"}
                            <Button variant="outline" disabled={!!job.pending} onclick={() => { syncAccount = account.id; void job.cancel(); }}>{t("cancelSync")}</Button>
                        {:else}
                            <Button variant="outline" disabled={!available || job.busy} onclick={() => {
                                syncAccount = account.id;
                                void job.start("sync", { account: account.id });
                            }}>{t("sync")}</Button>
                        {/if}
                    {/snippet}
                    {#snippet details()}
                        <p class="milo-settings-description">{account.host} · TLS {account.port} · {account.username}</p>
                        {@render accountForms(account, smtpOpen)}
                    {/snippet}
                </SettingsAccount>
            {/if}
        {/each}
        {#if list.next}
            <div><Button variant="outline" disabled={list.loading} onclick={list.more}>{t("moreAccounts")}</Button></div>
        {/if}
    </SettingsGroup>
    {#if mobile}<SettingsGroup title={t("synchronization")} focusOnMount={section === "synchronization"}>
        <p class="mail-muted">{t("syncHelp")}</p>
        {#if job.unavailable || job.rejected === "sync" || job.rejected === "cancel"}
            <p class="mail-error" role="alert">{t(job.unavailable ? "statusFailed" : rejected[job.rejected!])}</p>
        {/if}
        {#if job.current?.kind === "sync"}
            <div class="mail-flex">
                <p class:mail-error={job.current.state === "failed"} role="status">
                    {t(jobLabel(job.current))}
                </p>
                {#if job.current.state === "running"}
                    <Button variant="outline" disabled={!!job.pending} onclick={job.cancel}>{t("cancelSync")}</Button>
                {/if}
            </div>
        {/if}
        {#each list.items as account (account.id)}
            <SettingsRow>
                    <strong>{account.address}</strong>
                    <p class="mail-muted">{account.lastSync ? t("lastSync") + " · " + date(account.lastSync) : t("noLastSync")}</p>
                {#snippet actions()}<Button variant="outline" disabled={!available || job.busy} onclick={() => job.start("sync", { account: account.id })}>{t("sync")}</Button>{/snippet}
            </SettingsRow>
        {/each}
    </SettingsGroup>{/if}
    <SettingsGroup title={t("appearance")} focusOnMount={section === "appearance"}>
        <SettingsChoice fieldID="density" label={t("density")} value={density ?? "compact"} disabled={!density || densityPending}
            options={[{ value: "compact", label: t("compact") }, { value: "comfortable", label: t("comfortable") }]}
            change={saveDensity}>
            {#snippet feedback()}
                {#if densityLoadFailed || densityRetry}
                    {@const next = densityRetry}
                    <ErrorState class="mail-error" message={t(next ? "densityFailed" : "densityLoadFailed")}>
                        {#snippet retry()}<Button variant="outline" size="sm" onclick={() => next ? saveDensity(next) : loadDensity()}>{t("retry")}</Button>{/snippet}
                    </ErrorState>
                {:else if densityPending}
                    <InlineStatus message={t("savingSettings")} />
                {/if}
            {/snippet}
        </SettingsChoice>
    </SettingsGroup>
    <SettingsGroup title={t("developers")} fieldID="developers">
        <SettingsRow>
            <p class="mail-muted">{t("demoHelp")}</p>
            {#snippet actions()}<Button variant="outline" disabled={demo === "running"} onclick={createDemo}>{t("demo")}</Button>{/snippet}
        </SettingsRow>
        {#if demo === "done"}<InlineStatus message={t("demoDone")} />{/if}
        {#if demo === "failed"}<ErrorState class="mail-error" message={t("demoFailed")} />{/if}
    </SettingsGroup>
</SettingsContent>

{#snippet accountForms(account: Account, smtpOpen = false)}
    <div class="mail-stack mail-settings-form">
        {#if account.provider}
            <p class="mail-muted">{t("oauthProtected")}</p>
            {#if account.reconnectRequired}
                <InlineStatus tone="error" message={t("oauthRefreshInterrupted")} />
            {/if}
            {#if !mobile && available && providers.includes(account.provider)}
                <Button variant="outline" disabled={job.busy} onclick={()=>connectOAuth(account.provider!,account)}>{t("oauthReconnect")}</Button>
            {:else}
                <p class="mail-muted">{t("oauthUnavailable")}</p>
            {/if}
        {:else}
        <details>
            <summary>{t("edit")}</summary>
            {#key account.address + "|" + account.host + "|" + account.port + "|" + account.username}
                <AccountForm onDirty={mobile ? undefined : dirty => edit(formKey("update", account.id), dirty)}
                    {account}
                    {t}
                    disabled={job.busy}
                    save={(args) => void job.start("update", args)}
                />
            {/key}
        </details>
        {#if available}
            <details open={smtpOpen}>
                <summary>{t("smtp")}</summary>
                <SMTPForm onDirty={mobile ? undefined : dirty => edit(formKey("smtp", account.id), dirty)} {client} {account} {t} disabled={job.busy} save={(args) => void job.start("smtp",args)} />
            </details>
            <details>
                <summary>{t("changePassword")}</summary>
                <form novalidate autocomplete="off" onsubmit={(event) => replacePassword(event, account.id)}>
                    <FormField label={t("newPassword")} required>
                        {#snippet children(control)}
                            <input {...control} oninput={event => edit(formKey("password", account.id), !!event.currentTarget.value)} name="password" type="password" autocomplete="new-password" maxlength="512" />
                        {/snippet}
                    </FormField>
                    {#if invalidPassword === account.id}<p class="mail-error" role="alert">
                            {t("invalidPassword")}
                        </p>{/if}
                    <div class:milo-settings-form-actions={!mobile}>
                        {#if !mobile}
                            <Button variant="ghost" type="reset" disabled={job.busy}
                                onclick={() => edit(formKey("password", account.id), false)}>{t("moveCancel")}</Button>
                        {/if}
                        <Button variant="outline" type="submit" disabled={job.busy}>{t("savePassword")}</Button>
                    </div>
                </form>
            </details>
        {/if}
        {/if}
    </div>
{/snippet}
