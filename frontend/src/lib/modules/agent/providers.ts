import { get, writable } from "svelte/store";
import { agentAPI } from "$lib/platform/desktop/agent";
import type { PreferenceStorage } from "$lib/platform/types";
import type { ProviderSelection } from "./protocol";

type Account = Awaited<ReturnType<typeof agentAPI.accounts>>[number];
type Model = Awaited<ReturnType<typeof agentAPI.models>>[number];

export const provider = writable<ProviderSelection>({ provider: "chatgpt", account: "", model: "" });
export const accounts = writable<Account[]>([]);
export const models = writable<Model[]>([]);
export const apiConfigured = writable(false);
export const providerBusy = writable(false);
export const agentRunning = writable(false);
export const providerNotice = writable("");
export const providerLoaded = writable(false);
let login: AbortController | undefined;

const selectionKey = "milo.agent.provider.v1";

export function restoreProviderPreferences(storage: PreferenceStorage) {
    let initial: ProviderSelection = { provider: "chatgpt", account: "", model: "" };
    try {
        const raw = storage.getItem(selectionKey);
        if (raw !== null) {
            const saved = JSON.parse(raw);
            if ((saved?.provider !== "api" && saved?.provider !== "chatgpt") ||
                typeof saved.account !== "string" || typeof saved.model !== "string") {
                throw Error("Invalid provider preferences");
            }
            initial = { provider: saved.provider, account: saved.account, model: saved.model };
        }
    } catch {
        providerNotice.set("settings.saveError");
        return () => {};
    }
    provider.set(initial);
    let previous = JSON.stringify(initial);
    return provider.subscribe(({ provider, account, model }) => {
        const next = JSON.stringify({ provider, account, model });
        if (next === previous) return;
        try {
            storage.setItem(selectionKey, next);
            previous = next;
        } catch {
            providerNotice.set("settings.saveError");
        }
    });
}

export function sameProvider(a: ProviderSelection, b: ProviderSelection) {
    return a.provider === b.provider && (a.provider === "api" || (a.account === b.account && a.model === b.model));
}
async function loadModels(account: string) {
    models.set([]);
    if (!account || !get(accounts).some((item) => item.clientId === account && item.connected)) return;
    const items = await agentAPI.models(account);
    models.set(items);
    const current = get(provider);
    if (current.account === account) provider.set({ ...current, model: items.some((item) => item.slug === current.model) ? current.model : items[0]?.slug ?? "" });
}
async function run(operation: () => Promise<void>) {
    if (get(providerBusy) || get(agentRunning)) return;
    providerBusy.set(true);
    providerNotice.set("");
    try { await operation(); } catch { providerNotice.set("agent.providerFailed"); }
    finally { providerBusy.set(false); }
}
async function loadAccounts(preferred?: string) {
    const list = await agentAPI.accounts();
    accounts.set(list);
    const current = get(provider);
    const account = preferred ?? (list.some((item) => item.clientId === current.account) ? current.account : list.find((item) => item.connected)?.clientId ?? list[0]?.clientId ?? "");
    provider.set({ ...current, account, model: current.account === account ? current.model : "" });
    await loadModels(account ?? "");
}
export function refreshProviders() {
    return run(async () => {
        apiConfigured.set(await agentAPI.configured());
        await loadAccounts();
        providerLoaded.set(true);
    });
}
export function chooseProvider(value: string) {
    if (get(providerBusy) || get(agentRunning) || (value !== "api" && value !== "chatgpt")) return;
    provider.update((current) => ({ ...current, provider: value }));
}
export function chooseAccount(value: string) {
    return run(async () => {
        provider.update((current) => ({ ...current, account: value, model: "" }));
        await loadModels(value);
    });
}
export function chooseModel(value: string) {
    if (!get(providerBusy) && !get(agentRunning) && get(models).some((m) => m.slug === value)) provider.update((current) => ({ ...current, model: value }));
}
export function signIn(clientID = "") {
    return run(async () => {
        login = new AbortController();
        try {
            const id = await agentAPI.signIn(clientID, login.signal);
            provider.update((current) => ({ ...current, provider: "chatgpt" }));
            await loadAccounts(id);
            providerLoaded.set(true);
        } finally { login = undefined; }
    });
}
export function cancelSignIn() { login?.abort(); }
export function signOut(clientID: string) {
    return run(async () => {
        const revoked = await agentAPI.signOut(clientID);
        await loadAccounts();
        if (!revoked) providerNotice.set("agent.revocationUnconfirmed");
    });
}
