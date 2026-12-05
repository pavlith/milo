<script lang="ts">
    import { Select } from "@milo-platform/ui/select";
    import { onMount, untrack } from "svelte";
    import type { Account, Density, Locale, MailClient } from "./shared/client";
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
    }: { client: MailClient; locale: Locale; mobile?: boolean; section?: string } = $props();
    let t = $derived(translator(locale));
    let date = $derived(dateFormatter(locale));
    let available = $state(false);
    let density = $state<Density>();
    let densityPending = $state(false);
    let densityFailed = $state(false);
    let demo = $state<"" | "running" | "done" | "failed">("");
    let invalidPassword = $state("");
    let addForm = $state(untrack(() => section === "add"));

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
        try {
            density = await client.density();
        } catch {
            densityFailed = true;
        }
    }

    async function saveDensity(value: Density) {
        densityPending = true;
        densityFailed = false;
        try {
            await client.setDensity(value);
            density = value;
        } catch {
            densityFailed = true;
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
    };
    onMount(() => {
        void reload();
        void loadDensity();
        return () => list.invalidate();
    });
</script>

<div class={["mail-ui milo-form mail-settings milo-settings-content", mobile && "mail-touch"]}>
    <section class="milo-settings-group">
        <div class="milo-settings-heading">
            <h2>{t("accounts")}</h2>
            {#if available}
                <Button variant="primary" aria-expanded={addForm} aria-controls="mail-add-account" onclick={() => (addForm = !addForm)}>
                    <span aria-hidden="true">{addForm ? "−" : "+"}</span>{t("add")}
                </Button>
            {/if}
        </div>
        {#if list.loading && !list.loaded}<p role="status">{t("loading")}</p>{/if}
        {#if list.failed}
            <p class="mail-error" role="alert">{t("accountsFailed")}</p>
            <div><Button variant="outline" onclick={reload}>{t("retry")}</Button></div>
        {:else if list.loaded}
            <p class={available ? "mail-muted" : "mail-error"} role={available ? "status" : "alert"}>{t(available ? "storageReady" : "storageUnavailable")}</p>
            {#if !available}<div><Button variant="outline" onclick={reload}>{t("retry")}</Button></div>{/if}
            {#if !list.items.length && !addForm}<p class="mail-settings-empty">{t("noAccounts")}</p>{/if}
        {/if}

        {#if job.rejected && job.rejected !== "sync" && job.rejected !== "cancel"}
            <p class="mail-error" role="alert">{t(rejected[job.rejected])}</p>
        {:else if job.current?.kind && job.current.kind !== "sync" && job.current.kind !== "seen" && job.current.kind !== "favorite" && job.current.kind !== "move" && job.current.kind !== "send"}
            <p
                class:mail-error={job.current.state === "failed"}
                role={job.current.state === "failed" ? "alert" : "status"}
            >
                {t(jobLabel(job.current))}
            </p>
        {/if}

        {#if available}
            <div id="mail-add-account" hidden={!addForm}>
                {#if addForm}
                    <div class="mail-settings-form"><AccountForm {t} disabled={job.busy} save={(args) => void job.start("add", args)} /></div>
                {/if}
            </div>
        {/if}

        {#each list.items as account (account.id)}
            <details class="mail-account">
                <summary class="milo-settings-row mail-account-summary">
                    <span class="milo-settings-copy mail-stack">
                        <strong>{account.address}</strong>
                        <span class="mail-muted">{account.host} · TLS {account.port} · {account.username}</span>
                    </span>
                    <span class={buttonVariants({ variant: "outline", class: "mail-manage-label" })}>{t("manage")} <span aria-hidden="true" class="mail-disclosure">⌄</span></span>
                </summary>
                <div class="mail-stack mail-settings-form">
                        <details>
                            <summary>{t("edit")}</summary>
                            {#key account.address + "|" + account.host + "|" + account.port + "|" + account.username}
                                <AccountForm
                                    {account}
                                    {t}
                                    disabled={job.busy}
                                    save={(args) => void job.start("update", args)}
                                />
                            {/key}
                        </details>
                        {#if available}
                            <details>
                                <summary>{t("smtp")}</summary>
                                <SMTPForm {client} {account} {t} disabled={job.busy} save={(args) => void job.start("smtp",args)} />
                            </details>
                            <details>
                                <summary>{t("changePassword")}</summary>
                                <form novalidate autocomplete="off" onsubmit={(event) => replacePassword(event, account.id)}>
                                    <label>
                                        {t("newPassword")}
                                        <input
                                            name="password"
                                            type="password"
                                            autocomplete="new-password"
                                            required
                                            maxlength="512"
                                        />
                                    </label>
                                    {#if invalidPassword === account.id}<p class="mail-error" role="alert">
                                            {t("invalidPassword")}
                                        </p>{/if}
                                    <div><Button variant="outline" type="submit" disabled={job.busy}>{t("savePassword")}</Button></div>
                                </form>
                            </details>
                        {/if}
                </div>
            </details>
        {/each}
        {#if list.next}
            <div><Button variant="outline" disabled={list.loading} onclick={list.more}>{t("moreAccounts")}</Button></div>
        {/if}
    </section>
    <section class="milo-settings-group">
        <div class="milo-settings-heading"><h2>{t("synchronization")}</h2></div>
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
            <div class="milo-settings-row">
                <div class="milo-settings-copy">
                    <strong>{account.address}</strong>
                    <p class="mail-muted">{account.lastSync ? t("lastSync") + " · " + date(account.lastSync) : t("noLastSync")}</p>
                </div>
                <div class="milo-settings-actions"><Button variant="outline" disabled={!available || job.busy} onclick={() => job.start("sync", { account: account.id })}>{t("sync")}</Button></div>
            </div>
        {/each}
    </section>
    <section class="milo-settings-group">
        <div class="milo-settings-heading"><h2>{t("appearance")}</h2></div>
        {#if densityFailed}<p class="mail-error" role="alert">{t("densityFailed")}</p>{/if}
        <div class="milo-settings-row">
            <label class="milo-settings-copy" for="mail-density">{t("density")}</label>
            <div class="milo-settings-actions"><Select id="mail-density" class="milo-settings-select"
                value={density}
                disabled={!density || densityPending}
                onchange={(event) => {
                    const value = event.currentTarget.value as Density;
                    event.currentTarget.value = density!;
                    void saveDensity(value);
                }}
            >
                <option value="compact">{t("compact")}</option>
                <option value="comfortable">{t("comfortable")}</option>
            </Select></div>
        </div>
    </section>
    <section class="milo-settings-group">
        <div class="milo-settings-heading"><h2>{t("developers")}</h2></div>
        <div class="milo-settings-row">
            <p class="mail-muted milo-settings-copy">{t("demoHelp")}</p>
            <div class="milo-settings-actions"><Button variant="outline" disabled={demo === "running"} onclick={createDemo}>{t("demo")}</Button></div>
        </div>
        {#if demo === "done"}<p role="status">{t("demoDone")}</p>{/if}
        {#if demo === "failed"}<p class="mail-error" role="alert">{t("demoFailed")}</p>{/if}
    </section>
</div>
