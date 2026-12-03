<script lang="ts">
    import { onMount, untrack } from "svelte";
    import type { Account, Density, Locale, MailClient } from "./shared/client";
    import { dateFormatter, jobLabel, translator, type Label } from "./shared/i18n";
    import { paged } from "./shared/pages.svelte";
    import { observeStatus } from "./shared/status.svelte";
    import AccountForm from "./shared/account-form.svelte";
    import Button from "./shared/button.svelte";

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
        async (after) => {
            const page = await client.accounts(after, true);
            if (!after) available = page.available;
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
    };
    onMount(() => {
        void reload();
        void loadDensity();
        return () => list.invalidate();
    });
</script>

<div class={["mail-ui mail-settings", mobile && "mail-touch"]}>
    <section>
        <h2>{t("accounts")}</h2>
        {#if list.loading && !list.loaded}<p role="status">{t("loading")}</p>{/if}
        {#if list.failed}
            <p class="mail-error" role="alert">{t("accountsFailed")}</p>
            <div><Button onclick={reload}>{t("retry")}</Button></div>
        {:else if list.loaded}
            <p class="mail-muted">{t(available ? "storageReady" : "storageUnavailable")}</p>
            {#if !available}<div><Button onclick={reload}>{t("retry")}</Button></div>{/if}
            {#if !list.items.length}<p>{t("noAccounts")}</p>{/if}
        {/if}

        {#if job.rejected && job.rejected !== "sync" && job.rejected !== "cancel"}
            <p class="mail-error" role="alert">{t(rejected[job.rejected])}</p>
        {:else if job.current?.kind && job.current.kind !== "sync"}
            <p
                class:mail-error={job.current.state === "failed"}
                role={job.current.state === "failed" ? "alert" : "status"}
            >
                {t(jobLabel(job.current))}
            </p>
        {/if}

        {#if available}
            <details bind:open={addForm}>
                <summary>{t("add")}</summary>
                {#if addForm}<AccountForm {t} disabled={job.busy} save={(args) => void job.start("add", args)} />{/if}
            </details>
        {/if}

        {#each list.items as account (account.id)}
            <div class="mail-account">
                <strong>{account.address}</strong>
                <p class="mail-muted">{account.host} · TLS {account.port} · {account.username}</p>
                <details>
                    <summary>{t("manage")}</summary>
                    <div class="mail-stack">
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
                                    <div><Button type="submit" disabled={job.busy}>{t("savePassword")}</Button></div>
                                </form>
                            </details>
                        {/if}
                    </div>
                </details>
            </div>
        {/each}
        {#if list.next}
            <div><Button disabled={list.loading} onclick={list.more}>{t("moreAccounts")}</Button></div>
        {/if}
    </section>
    <section>
        <h2>{t("synchronization")}</h2>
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
                    <Button disabled={!!job.pending} onclick={job.cancel}>{t("cancelSync")}</Button>
                {/if}
            </div>
        {/if}
        {#each list.items as account (account.id)}
            <div class="mail-flex">
                <Button disabled={!available || job.busy} onclick={() => job.start("sync", { account: account.id })}>
                    {t("sync")} · {account.address}
                </Button>
                <span class="mail-muted">
                    {account.lastSync ? t("lastSync") + " · " + date(account.lastSync) : t("noLastSync")}
                </span>
            </div>
        {/each}
    </section>
    <section>
        <h2>{t("appearance")}</h2>
        {#if densityFailed}<p class="mail-error" role="alert">{t("densityFailed")}</p>{/if}
        <label class="mail-select-label">
            {t("density")}
            <select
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
            </select>
        </label>
    </section>
    <section>
        <h2>{t("developers")}</h2>
        <p class="mail-muted">{t("demoHelp")}</p>
        <div><Button disabled={demo === "running"} onclick={createDemo}>{t("demo")}</Button></div>
        {#if demo === "done"}<p role="status">{t("demoDone")}</p>{/if}
        {#if demo === "failed"}<p class="mail-error" role="alert">{t("demoFailed")}</p>{/if}
    </section>
</div>
