import assert from "node:assert/strict";
import test from "node:test";
import { get } from "svelte/store";
import { connect, createTranslator, normalizeLocale } from "../../sdk/typescript/index.ts";
import { EditorManager } from "@milo-platform/workbench/editors/manager";
import { EditorRegistry } from "@milo-platform/workbench/editors/registry";
import { createLocaleState, dateTime, language, numberFormat, setLanguagePreference, t } from "../src/lib/i18n.ts";
import { extensionText } from "../src/lib/modules/extensions/localization.ts";

test("locale normalization and dictionary fallback preserve placeholders and literal keys", () => {
    for (const locale of ["ru", "ru-RU", "ru_RU", "RU"]) assert.equal(normalizeLocale(locale), "ru");
    for (const locale of ["en", "en-US", "en-GB", "de-DE", "cs-CZ", "unknown", null]) {
        assert.equal(normalizeLocale(locale), "en");
    }
    const translate = createTranslator(
        { greeting: "Hello, {0}!", remaining: "{0} of {1}" },
        { greeting: "Привет, {0}!" }
    );
    assert.equal(translate("ru")("greeting", "Milo"), "Привет, Milo!");
    assert.equal(translate("ru")("remaining", 0), "0 of {1}");
    assert.equal(translate("ru")("toString"), "toString");
});

test("system preference updates reactively and invalid values restore the device locale", () => {
    const device = Object.assign(new EventTarget(), { navigator: { language: "ru_RU" } });
    const applied = [];
    const state = createLocaleState(device, (locale) => applied.push(locale));
    const stop = state.start();
    state.setPreference("en");
    device.navigator.language = "en-GB";
    device.dispatchEvent(new Event("languagechange"));
    state.setPreference("ru");
    state.setPreference("old-unsupported-value");
    assert.deepEqual(applied, ["ru", "en", "ru", "en"]);
    assert.equal(get(state.language), "en");
    stop();
    device.navigator.language = "ru";
    device.dispatchEvent(new Event("languagechange"));
    assert.deepEqual(applied, ["ru", "en", "ru", "en"]);
});

test("localized contribution labels do not change active editor or resource identity", () => {
    const first = extensionText({ en: { title: "Inbox" }, ru: { title: "Входящие" } }, "title");
    const second = extensionText({ en: { title: "Other inbox" } }, "title");
    const legacy = extensionText(undefined, undefined, "tab.welcome");
    const registry = new EditorRegistry();
    const manager = new EditorManager(registry);
    const id = "test.mail.editor";
    const release = registry.register({
        id,
        ownerId: "test.mail",
        title: first,
        kind: "resource",
        describe: () => ({ title: first }),
        load: async () => ({ default() {} }),
    });
    try {
        setLanguagePreference("en");
        const tab = manager.open({ editorTypeId: id, resource: "opaque.123" });
        const state = manager.state;
        assert.equal(get(t)(tab.title), "Inbox");
        setLanguagePreference("ru");
        assert.equal(get(language), "ru");
        assert.equal(get(dateTime)().resolvedOptions().locale, "ru");
        assert.equal(get(numberFormat)().resolvedOptions().locale, "ru");
        assert.equal(get(t)(tab.title), "Входящие");
        assert.equal(get(t)(second), "Other inbox");
        assert.equal(get(t)(legacy), "tab.welcome");
        assert.equal(get(t)("tab.welcome"), "Добро пожаловать");
        assert.equal(manager.state, state);
        assert.equal(manager.state.groups[0].activeId, tab.id);
        assert.equal(tab.resource, "opaque.123");
        assert.equal(manager.open({ editorTypeId: id, resource: "opaque.123" }).id, tab.id);
    } finally {
        setLanguagePreference("system");
        release();
    }
});

test("extension handshake exposes locale and delivers live locale changes over the appearance port", async () => {
    let host;
    let connections = 0;
    const surface = { kind: "editor", id: "test.mail.editor", resource: "opaque.123", theme: "dark", locale: "ru" };
    const appearance = { theme: "dark", locale: "ru", colors: {} };
    globalThis.document = { querySelector: () => ({ content: "nonce" }) };
    globalThis.window = {
        parent: {
            postMessage(data, origin, [port]) {
                assert.deepEqual(data, { type: "milo.connect", version: "1", nonce: "nonce" });
                assert.equal(origin, "*");
                host = port;
                connections++;
                // An older host may only send the locale in the appearance object.
                host.postMessage({
                    type: "milo.connected",
                    version: "1",
                    surface: { ...surface, locale: undefined },
                    appearance,
                });
            },
        },
    };
    let bridge;
    try {
        bridge = await connect();
        assert.deepEqual(bridge.surface, surface);
        const locales = [];
        const unsubscribe = bridge.onLocale((locale) => locales.push(locale));
        const updated = new Promise((resolve) =>
            bridge.onAppearance(({ theme }) => {
                if (theme === "light") resolve();
            })
        );
        host.postMessage({ type: "milo.appearance", appearance: { ...appearance, locale: "en" } });
        host.postMessage({ type: "milo.appearance", appearance: { ...appearance, theme: "light", locale: "en" } });
        await updated;
        assert.deepEqual(locales, ["ru", "en"]);
        assert.equal(bridge.surface.resource, "opaque.123");
        assert.equal(connections, 1);
        unsubscribe();
        const finalUpdate = new Promise((resolve) =>
            bridge.onAppearance(({ locale }) => {
                if (locale === "ru") resolve();
            })
        );
        host.postMessage({ type: "milo.appearance", appearance });
        await finalUpdate;
        assert.deepEqual(locales, ["ru", "en"]);
    } finally {
        bridge?.close();
        host?.close();
        delete globalThis.window;
        delete globalThis.document;
    }
});

test("failed MessagePort serialization releases the request slot immediately", async () => {
    let host;
    globalThis.document = { querySelector: () => ({ content: "nonce" }) };
    globalThis.window = {
        parent: {
            postMessage(_data, _origin, [port]) {
                host = port;
                host.onmessage = ({ data }) => host.postMessage({ id: data.id, result: "light" });
                host.postMessage({
                    type: "milo.connected",
                    version: "1",
                    surface: { kind: "view", id: "test.fixture.view", theme: "light", locale: "en" },
                });
            },
        },
    };
    let bridge;
    try {
        bridge = await connect();
        for (let i = 0; i < 8; i++) {
            await assert.rejects(bridge.query("test.fixture.read", { uncloneable: () => {} }), {
                name: "DataCloneError",
            });
        }
        assert.equal(await bridge.themePreference(), "light");
    } finally {
        bridge?.close();
        host?.close();
        delete globalThis.window;
        delete globalThis.document;
    }
});
