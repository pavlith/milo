<script lang="ts">
    import type { Snippet } from "svelte";

    type Reference = { id: string; args: Record<string, string> };
    type Account = { id: string; address: string; host: string; port: number };
    type AccountPage = { accounts: Account[]; next: string; available: boolean };
    type Job = { id?: string; kind?: string; state: "" | "running" | "done" | "failed" | "cancelled"; error?: string; folderId?: string };
    type Control = { disabled?: boolean; onclick?: () => void; type?: "submit" };

    const { query, invoke, onSynced, button }: {
        query: <T>(id: string, input: Record<string, unknown>) => Promise<T>;
        invoke: (reference: Reference) => Promise<boolean>;
        onSynced: (folder: string) => void;
        button: Snippet<[string, Control]>;
    } = $props();

    let accounts = $state<Account[]>([]);
    let next = $state("");
    let available = $state(false);
    let settled = $state(false);
    let sending = $state(false);
    let job = $state<Job>({ state: "" });
    let error = $state("");
    let busy = $derived(sending || job.state === "running");
    let follow = "";
    let alive = false;
    let timer: ReturnType<typeof setTimeout> | undefined;

    async function readAccounts(append = false) {
        const page = await query<AccountPage>("pavlith.mail.imap-accounts", { after: append ? next : "" });
        if (!alive) return;
        accounts = append ? [...accounts, ...page.accounts] : page.accounts;
        next = page.next;
        available = page.available;
        settled = true;
    }

    async function readStatus() {
        clearTimeout(timer);
        const result = await query<Job>("pavlith.mail.imap-status", {});
        if (!alive) return;
        job = result;
        if (result.state === "running") {
            follow = result.id ?? "";
            timer = setTimeout(() => void readStatus().catch(report), 600);
        } else if (follow && result.id === follow) {
            follow = "";
            if (result.state === "done") {
                if (result.kind === "add") await readAccounts();
                if (alive && result.folderId) onSynced(result.folderId);
            }
        }
    }

    function report(cause: unknown) {
        if (!alive) return;
        error = cause instanceof Error ? cause.message : "Mail request failed";
    }

    async function start(kind: string, args: Record<string, string>) {
        if (busy) return;
        error = "";
        sending = true;
        const request = Array.from(crypto.getRandomValues(new Uint32Array(4)), (word) => word.toString(36)).join("-");
        try {
            if (!(await invoke({ id: "pavlith.mail.imap-" + kind, args: { ...args, job: request } }))) {
                throw new Error("Could not start the Mail operation");
            }
            follow = request;
            if (alive) await readStatus();
        } catch (cause) {
            report(cause);
        } finally {
            if (alive) sending = false;
        }
    }

    async function cancel() {
        if (!job.id || sending) return;
        sending = true;
        try {
            if (!(await invoke({ id: "pavlith.mail.imap-cancel", args: { job: job.id } }))) {
                throw new Error("Could not cancel the Mail sync");
            }
        } catch (cause) {
            report(cause);
        } finally {
            if (alive) sending = false;
        }
    }

    function addAccount(event: SubmitEvent & { currentTarget: HTMLFormElement }) {
        event.preventDefault();
        const form = event.currentTarget;
        const data = new FormData(form);
        const value = (name: string) => String(data.get(name) ?? "");
        const address = value("address").trim();
        void start("add", { address, host: value("host").trim(), username: value("username") || address,
            port: value("port"), password: value("password") });
        form.querySelector<HTMLInputElement>("input[type=password]")!.value = "";
    }

    function updatePassword(event: SubmitEvent & { currentTarget: HTMLFormElement }, account: string) {
        event.preventDefault();
        const input = event.currentTarget.querySelector<HTMLInputElement>("input[type=password]")!;
        void start("password", { account, password: input.value });
        input.value = "";
    }

    $effect(() => {
        alive = true;
        void readAccounts().catch(report);
        void readStatus().catch(report);
        return () => { alive = false; clearTimeout(timer); };
    });
</script>

<details class="rounded-md border p-3">
    <summary class="cursor-pointer font-semibold">IMAP accounts</summary>
    <div class="mt-3 grid gap-3">
        {#if error}
            <p role="alert">{error}</p>
            <div>{@render button("Refresh account status", { onclick: () => { error = ""; void readAccounts().catch(report); void readStatus().catch(report); } })}</div>
        {/if}
        {#if job.state === "failed"}
            <p role="alert">{job.error}</p>
        {:else if job.state === "running"}
            <div class="flex flex-wrap items-center gap-2">
                <p role="status">{job.kind === "sync" ? "Syncing Inbox…" : "Saving account…"}</p>
                {#if job.kind === "sync"}{@render button("Cancel sync", { disabled: sending, onclick: () => void cancel() })}{/if}
            </div>
        {:else if job.state === "cancelled"}
            <p role="status">Sync cancelled.</p>
        {:else if job.state === "done"}
            <p role="status">{job.kind === "sync" ? "Inbox synced." : job.kind === "password" ? "Password updated." : "Account saved."}</p>
        {/if}

        {#each accounts as account (account.id)}
            <div class="grid gap-2 rounded-md border p-3">
                <p class="font-medium break-words">{account.address}</p>
                <p class="break-words">{account.host}:{account.port}</p>
                <div>{@render button("Sync Inbox", { disabled: busy, onclick: () => void start("sync", { account: account.id }) })}</div>
                <details>
                    <summary class="cursor-pointer">Change password</summary>
                    <form class="mt-2 grid gap-2" autocomplete="off" onsubmit={(e) => updatePassword(e, account.id)}>
                        <label class="grid gap-1">New IMAP password
                            <input class="min-h-10 rounded-md border bg-transparent px-2 text-base" type="password" name="password" required maxlength="512" autocomplete="new-password" />
                        </label>
                        <div>{@render button("Update password", { disabled: busy, type: "submit" })}</div>
                    </form>
                </details>
            </div>
        {/each}
        {#if next}
            <div>{@render button("More accounts", { onclick: () => void readAccounts(true).catch(report) })}</div>
        {/if}
        {#if available}
            <details>
                <summary class="cursor-pointer font-medium">Add IMAP account</summary>
                <form class="mt-2 grid max-w-lg gap-2" autocomplete="off" onsubmit={addAccount}>
                    <label class="grid gap-1">Email address
                        <input class="min-h-10 rounded-md border bg-transparent px-2 text-base" type="email" name="address" required maxlength="254" />
                    </label>
                    <label class="grid gap-1">IMAP server
                        <input class="min-h-10 rounded-md border bg-transparent px-2 text-base" name="host" required maxlength="253" />
                    </label>
                    <label class="grid gap-1">TLS port
                        <input class="min-h-10 rounded-md border bg-transparent px-2 text-base" type="number" name="port" value="993" required min="1" max="65535" />
                    </label>
                    <label class="grid gap-1">Username (defaults to email address)
                        <input class="min-h-10 rounded-md border bg-transparent px-2 text-base" name="username" maxlength="254" />
                    </label>
                    <label class="grid gap-1">IMAP password
                        <input class="min-h-10 rounded-md border bg-transparent px-2 text-base" type="password" name="password" required maxlength="512" autocomplete="new-password" />
                    </label>
                    <div>{@render button("Save account", { disabled: busy, type: "submit" })}</div>
                </form>
            </details>
        {:else if settled}
            <p>System password storage is unavailable.</p>
        {:else if !error}
            <p role="status">Loading accounts…</p>
        {/if}
    </div>
</details>
