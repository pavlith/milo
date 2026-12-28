<script>
    import { writable } from "svelte/store";
    import { createWorkbenchRuntime } from "@pavlith/ide/runtime";
    import { provideActions } from "@pavlith/ide/runtime/actions/context";
    import { CommandCenter } from "@pavlith/ide/shell";
    import { registerSystemContributions } from "$lib/modules/contributions";
    import { registerBuiltinSearch } from "$lib/modules/search/builtins";
    import { settingsIndex } from "$lib/modules/settings/entries";
    import { profileAppearance } from "$lib/appearance.svelte";
    import { provideAppearance, appearanceFields } from "@pavlith/ide/appearance";
    import { provideWorkbenchPresentation } from "@pavlith/ide/presentation/context";
    import { provideUIStyleScope } from "@milo-platform/ui/style-scope";
    import { provideSystemState } from "$lib/modules/system-state";
    import { t } from "$lib/i18n";
    import SettingsDialog from "$lib/modules/settings/settings-dialog.svelte";
    import PluginFrame from "$lib/modules/plugins/frame.svelte";
    import { registerAudio } from "$lib/modules/audio/contributions";
    import { graphSections } from "$lib/modules/graph/settings-fields";
    import { configureGraphPreferences } from "$lib/modules/graph/preferences";
    import { registerAgent } from "$lib/modules/agent/contributions";
    import { restoreProviderPreferences } from "$lib/modules/agent/providers";
    import { audioAPI } from "$lib/platform/desktop/audio";
    import { agentAPI } from "$lib/platform/desktop/agent";

    const params = new URLSearchParams(location.search);
    const profile = profileAppearance(localStorage);
    const appearance = profile.appearance;
    appearance.prefs.update({ locale: "ru", theme: params.get("theme"), density: params.get("density") });
    $effect(() => profile.save());
    let open = $state(false);
    let query = $state("");
    const runtime = createWorkbenchRuntime({
        context: () => ({ layer: open ? "search" : "workbench", flags: ["workbench"] }),
        report: failure => { throw Error(failure); },
    });
    provideActions(runtime.actions);
    provideAppearance(appearance);
    provideUIStyleScope({ className: "fixture", style: () => appearance.variables, density: () => appearance.prefs.density });
    provideWorkbenchPresentation({ translate: t, preferences: localStorage });
    const entries = ["general", "appearance", "workbench"].map(category => ({
        schema: { id: category === "appearance" ? "settings.appearance.theme" : category,
            category, kind: "choice", label: "settings.theme", options: ["system", "dark"], default: { text: "system" } },
        value: { text: "system" },
    }));
    const settings = writable({ status: "ready", value: { entries } });
    provideSystemState({
        settings,
        settingPending: () => false, resetSettingsCategory: async () => {},
        updateSetting: (_, mutate) => mutate({ Set: async () => {} }),
    });
    let config = { Enabled: true, Endpoint: "", STT: "none", TTS: "none", Realtime: "none",
        Input: "", Output: "", EchoCancellation: true, NoiseSuppression: false, AutoGainControl: true, Volume: 1, Rate: 1, Language: "", AutoSpeak: false };
    Object.assign(audioAPI, {
        preferences: async () => config, providers: async () => [], models: async () => [],
        diagnostics: async () => ({}), localEngines: async () => ({}),
        savePreferences: next => new Promise((resolve, reject) => {
            window.finishSave = ok => { if (ok) { config = next; resolve(); } else reject(Error()); };
        }),
    });
    Object.assign(agentAPI, {
        localAPI: async () => false, configured: async () => true,
        accounts: async () => [{ clientId: "test", connected: true }, { clientId: "second", connected: true }],
        models: async () => [{ slug: "demo", display_name: "Demo" }, { slug: "other", display_name: "Other" }],
    });
    const registry = runtime.contributions;
    const pages = registry.settingsPages;
    const index = () => settingsIndex($settings.value.entries, $pages, appearanceFields(appearance), $t);
    const { navigation } = registerSystemContributions(registry, () => {}, localStorage, index);
    registerBuiltinSearch(registry, () => runtime.actions.list(), () => [], () => runtime.manager.state,
        () => $settings, () => $t, index);
    registerAudio(registry, () => {});
    runtime.lifetime.add(restoreProviderPreferences(localStorage));
    registerAgent(registry, () => {}, () => {});
    configureGraphPreferences(localStorage);
    registry.register("graph", "settingsPage", { id: "graph.settings", title: "knowledge.title", pluginName: "knowledge.title", category: "core",
        sections: graphSections }, { load: () => import("$lib/modules/graph/settings.svelte") });
    registry.register("ext", "settingsPage", { id: "ext.settings", pluginName: "Test", title: "Аудио плагина", category: "plugin" }, { component: () => {} });
    if (window.pluginPage) {
        const { id, title } = window.pluginPage;
        const responses = {
            "desktop-account": { value: { status: "disconnected", picker: true } },
            "desktop-preferences": { value: { downloadDir: "/tmp", layout: "table", askDownload: false,
                foldersFirst: true, images: true, restoreFolder: false, confirmTrash: true } },
            carddav: { state: "" },
            "imap-accounts": { available: true, accounts: window.smtpTest ? [{ id: "test", address: "test@example.org" }] : [], next: "" },
            "smtp-settings": { host: "smtp.example.org", port: 465, mode: "tls", username: "test" },
            "imap-status": { revision: 1, state: "" },
            "oauth-providers": [],
            density: "compact",
        };
        registry.register(window.pluginPage.owner, "settingsPage", { ...window.pluginPage, pluginName: title, category: "plugin" }, {
            component: (anchor, props) => PluginFrame(anchor, {
                title, surface: { kind: "settings", id, section: props.section },
                settingsPage: props, columnPreferences: { snapshot: () => new Map() },
                documentSource: () => fetch("/fixture-plugin.html").then(r => r.text()),
                call: async (_, params) => responses[params.id.split(".").at(-1)],
            }),
        });
    }
</script>

<button onclick={() => navigation.openCategory("appearance")}>Open</button>
<button data-command-center onclick={() => { query = ""; open = true; }}>Search</button>
<CommandCenter bind:open bind:query {runtime} providerScope="settings" />
<SettingsDialog {...navigation} {pages} {index} />
