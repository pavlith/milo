<script>
    import { readable } from "svelte/store";
    import { provideAppearance, AppearanceRuntime } from "@pavlith/ide/appearance";
    import { provideWorkbenchPresentation } from "@pavlith/ide/presentation/context";
    import { provideUIStyleScope } from "@milo-platform/ui/style-scope";
    import { provideSystemState } from "$lib/modules/system-state";
    import { t } from "$lib/i18n";
    import { createSettingsNavigation } from "$lib/modules/settings/dialog";
    import SettingsDialog from "$lib/modules/settings/settings-dialog.svelte";
    import PluginFrame from "$lib/modules/plugins/frame.svelte";
    import { registerAudio } from "$lib/modules/audio/contributions";
    import { graphSections } from "$lib/modules/graph/settings-fields";
    import { configureGraphPreferences } from "$lib/modules/graph/preferences";
    import { registerAgent } from "$lib/modules/agent/contributions";
    import { audioAPI } from "$lib/platform/desktop/audio";
    import { agentAPI } from "$lib/platform/desktop/agent";

    const params = new URLSearchParams(location.search);
    const appearance = new AppearanceRuntime({ settings: {
        locale: "ru", theme: params.get("theme"), density: params.get("density"),
    } });
    provideAppearance(appearance);
    provideUIStyleScope({ className: "fixture", style: () => appearance.variables, density: () => appearance.prefs.density });
    provideWorkbenchPresentation({ translate: t, preferences: localStorage });
    const navigation = createSettingsNavigation(localStorage);
    const entries = ["general", "appearance", "workbench"].map(category => ({
        schema: { id: category === "appearance" ? "settings.appearance.theme" : category,
            category, kind: "choice", label: "settings.theme", options: ["system", "dark"], default: { text: "system" } },
        value: { text: "system" },
    }));
    provideSystemState({
        settings: readable({ status: "ready", value: { entries } }),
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
        accounts: async () => [{ clientId: "test", connected: true }],
        models: async () => [{ slug: "demo", display_name: "Demo" }],
    });
    const pages = [];
    const registry = { activate: (owner, run) => run((kind, metadata, runtime) => {
        if (kind === "settingsPage") pages.push({ owner, ...metadata, ...runtime });
    }) };
    registerAudio(registry, () => {});
    registerAgent(registry, () => {}, () => {});
    configureGraphPreferences(localStorage);
    pages.push({ id: "graph", title: "knowledge.title", pluginName: "knowledge.title", category: "core",
        sections: graphSections, load: () => import("$lib/modules/graph/settings.svelte") });
    pages.push({ id: "ext", pluginName: "Test", title: "Аудио плагина", owner: "ext", category: "plugin" });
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
        pages.push({ ...window.pluginPage, pluginName: title, category: "plugin",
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
<SettingsDialog {...navigation} pages={readable(pages)} />
