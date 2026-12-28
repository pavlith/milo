import assert from "node:assert/strict";
import test from "node:test";
import { get } from "svelte/store";
import { ContributionRegistry } from "@milo-platform/workbench/contributions";
import { ActionRegistry } from "@milo-platform/workbench/actions/registry";
import { pluginPollInterval, createPluginRefreshScope, pluginRefresh } from "../src/lib/modules/plugins/catalog.ts";
import { applyLogChange, atLogBottom, copyText, fieldsText, filterLogs } from "../src/lib/modules/logger/records.ts";
import { applyNotificationChange, filterNotifications, notificationContent, notificationDelivery } from "../src/lib/modules/notify/inbox.ts";
import { runGuarded } from "../src/lib/modules/operation-guard.ts";
import { SearchRegistry } from "@milo-platform/workbench/search/registry";
import {
    applySettings,
    availableSettingsCategory,
    desktopSettingsCategories,
    desktopGeneralGroups,
    filterSettings,
    settingsIndex, searchSettings,
    highlightSettingMatch,
    loadSettingsCategory,
    saveSettingsCategory,
    settingsSearchTerms,
} from "../src/lib/modules/settings/entries.ts";

test("settings search returns a matching plugin section with its destination", () => {
    const page = { id: "fixture.settings", title: "Mail", pluginName: "Mail",
        sections: [{ id: "smtp", title: { en: "Outgoing mail", ru: "Исходящая почта" } }, { id: "sync", title: "Synchronization" }] };
    const translate = text => typeof text === "string" ? text : text.ru;
    const index = settingsIndex([], [page], [], translate);
    for (const query of ["smtp", "исходящая"]) {
        const [result] = searchSettings(index, query);
        assert.equal(result.category, page.id);
        assert.equal(result.section, "smtp");
        assert.equal(result.plugin, true);
    }
    assert.deepEqual(searchSettings(index, "unrelated"), []);
});
import {
    acknowledgeTaskCancellations,
    aggregateProgress,
    applyTaskChange,
    requestTaskCancellation,
    taskElapsed,
    taskReconcileInterval,
} from "../src/lib/modules/task/tasks.ts";
import { createSettingsNavigation, settingsOpen } from "../src/lib/modules/settings/dialog.ts";
import { registerWorkbenchMenu } from "../src/lib/workbench-menu.ts";

test("settings search matches labels, categories and identifiers, and reset replaces an override", () => {
    const schema = {
        id: "settings.appearance.theme",
        label: "theme",
        category: "appearance",
        description: "description",
    };
    const earlier = { revision: 1, entries: [{ schema, value: { text: "dark" }, overridden: true }] };
    const current = applySettings(earlier, {
        revision: 2,
        upsert: [{ schema, value: { text: "system" }, overridden: false }],
    });
    assert.equal(filterSettings(current.entries, "appearance theme", (key) => key)[0].value.text, "system");
    assert.equal(current.entries[0].overridden, false);
    assert.equal(filterSettings(current.entries, "appearance notifications", (key) => key).length, 0);
});

test("Output filtering and copying are limited to visible records", () => {
    const base = { time: "2026-01-01T00:00:00Z", owner: "core", message: "started" };
    const records = [
        { ...base, id: 1, level: "debug" },
        { ...base, id: 2, level: "warn", fields: { state: "retry" } },
        { ...base, id: 3, level: "error", fields: { state: "retry" } },
        { ...base, id: 4, owner: "other", level: "error", fields: { state: "retry" } },
    ];
    const visible = filterLogs(records, "warn", "core", "RETRY");
    assert.deepEqual(
        visible.map(({ id }) => id),
        [2, 3]
    );
    assert.match(copyText(visible, new Set([3, 4])), /ERROR core/);
    assert.doesNotMatch(copyText(visible, new Set([3, 4])), /WARN|other/);
    assert.match(copyText(visible, new Set([4])), /WARN/);
});

test("notification updates keep one row per ID and reflect read, dismissal and clearing", () => {
    let inbox = { revision: 1, items: [{ id: "old", read: false }] };
    inbox = applyNotificationChange(inbox, { revision: 2, added: { id: "new", read: false }, removed: "old" });
    inbox = applyNotificationChange(inbox, { revision: 3, added: { id: "new", read: false } });
    inbox = applyNotificationChange(inbox, { revision: 4, read: "new" });
    assert.deepEqual(inbox.items, [{ id: "new", read: true }]);
    inbox = applyNotificationChange(inbox, { revision: 5, cleared: true });
    assert.deepEqual(inbox.items, []);
});

test("Task progress is indeterminate when any operation is indeterminate and a terminal delta moves one run", () => {
    const task = { run: 1, id: "one.task", status: "running", progress: 0 };
    let snapshot = { revision: 1, active: [task], completed: [{ run: 0, id: task.id, status: "succeeded" }] };
    assert.equal(aggregateProgress(snapshot.active), 0);
    const second = { run: 2, id: "two.task", status: "running" };
    snapshot = applyTaskChange(snapshot, { revision: 2, task: second });
    assert.equal(aggregateProgress(snapshot.active), undefined);
    snapshot = applyTaskChange(snapshot, { revision: 3, task: { ...second, progress: 0.5 } });
    assert.equal(aggregateProgress(snapshot.active), 0.25);
    snapshot = applyTaskChange(snapshot, { revision: 4, task: { ...task, status: "cancelled" }, evicted: 0 });
    assert.deepEqual(
        snapshot.active.map(({ run }) => run),
        [2]
    );
    assert.deepEqual(
        snapshot.completed.map(({ run, status }) => [run, status]),
        [[1, "cancelled"]]
    );
});

test("system menu placements carry the module action IDs and dispose together", () => {
    const registry = new ContributionRegistry(
        new ActionRegistry(
            () => ({}),
            () => {}
        ),
        new SearchRegistry()
    );
    const { menus: menu } = registry;
    const dispose = registerWorkbenchMenu(
        registry,
        () => false,
        () => false
    );
    const roots = get(menu).get(undefined);
    assert.deepEqual(roots.filter((entry) => entry.visible?.() !== false).map(({ id }) => id), [
        "milo.workbench.file", "milo.workbench.view",
    ]);
    assert.deepEqual(get(menu).get("milo.workbench.file").map(({ action }) => action), ["milo.workbench.quit"]);
    const hidden = registry.register("example", "menu", {
        id: "example.menu", kind: "item", parent: "milo.workbench.edit", action: "example.open",
    }, {});
    assert.equal(menu.isEnabled(get(menu).get("milo.workbench.edit")[0]), false);
    hidden();
    const items = get(menu).get("milo.workbench.view.system");
    assert.deepEqual(
        items.map(({ action, owner }) => [action, owner]),
        [
            ["milo.logger.open", "milo.logger"],
            ["milo.notify.open", "milo.notify"],
        ]
    );
    dispose();
    assert.equal(get(menu).get("milo.workbench.view.system"), undefined);
});

test("opening Plugins independently does not replace the last Settings category", () => {
    const values = new Map();
    const storage = {
        getItem: (key) => values.get(key) ?? null,
        setItem: (key, value) => values.set(key, value),
    };
    saveSettingsCategory("appearance", storage);
    const navigation = createSettingsNavigation(storage);
    settingsOpen.set(true); // Do not request DOM focus in this unit test.
    try {
        navigation.openCategory("plugins");
        assert.equal(get(navigation.selectedCategory), "plugins");
        assert.equal(loadSettingsCategory(storage), "appearance");
        navigation.openCategory();
        assert.equal(get(navigation.selectedCategory), "appearance");
        saveSettingsCategory("plugins", storage);
        assert.equal(get(createSettingsNavigation(storage).selectedCategory), "general");
    } finally {
        settingsOpen.set(false);
    }
});

test("Output pauses away from the bottom and resumes within rounding tolerance", () => {
    const viewport = { scrollHeight: 600, clientHeight: 200, scrollTop: 400 };
    assert.equal(atLogBottom(viewport), true);
    viewport.scrollTop = 320;
    assert.equal(atLogBottom(viewport), false);
    viewport.scrollTop = 399.5;
    assert.equal(atLogBottom(viewport), true);
    viewport.scrollHeight = 100;
    viewport.scrollTop = 0;
    assert.equal(atLogBottom(viewport), true);
});

test("Output shares structured field serialization between display, filtering and copy", () => {
    let calls = 0;
    const record = {
        level: "info",
        id: 1,
        time: "2026-01-01T00:00:00Z",
        owner: "test",
        message: "Ready",
        fields: {
            state: {
                toJSON() {
                    calls++;
                    return "ready";
                },
            },
        },
    };
    const records = [record];
    assert.equal(filterLogs(records, "", "", ""), records);
    assert.equal(calls, 0);
    assert.equal(fieldsText(record), '{"state":"ready"}');
    assert.equal(filterLogs(records, "", "", "state").length, 1);
    assert.match(copyText(records, new Set()), /"state":"ready"/);
    assert.equal(calls, 1);
});

test("task cancellation stays single-flight until Go projects acknowledgement or completion", async () => {
    const run = { run: 7, id: "test.run", status: "running", canCancel: true };
    const pending = new Set();
    let finish;
    const calls = [];
    const cancel = (id, number) => {
        calls.push([id, number]);
        return new Promise((resolve) => (finish = resolve));
    };
    const request = requestTaskCancellation(run, pending, cancel);
    await requestTaskCancellation(run, pending, cancel);
    finish();
    await request;
    acknowledgeTaskCancellations([run], pending);
    await requestTaskCancellation(run, pending, cancel);
    assert.deepEqual(calls, [[run.id, run.run]]);
    acknowledgeTaskCancellations([{ ...run, cancellationRequested: true }], pending);
    assert.equal(pending.size, 0);
    await requestTaskCancellation({ ...run, cancellationRequested: true }, pending, cancel);
    assert.equal(calls.length, 1);

    await assert.rejects(
        requestTaskCancellation(run, pending, async () => {
            throw Error("offline");
        }),
        /offline/
    );
    assert.equal(pending.size, 0);
    await requestTaskCancellation(run, pending, async () => {});
    acknowledgeTaskCancellations([], pending);
    assert.equal(pending.size, 0);
});

test("completed task duration uses the Go completion time", () => {
    const started = "2026-01-01T00:00:00Z";
    const completed = "2026-01-01T01:02:03Z";
    assert.equal(taskElapsed({ started }, Date.parse(completed)), "1:02:03");
    assert.equal(taskElapsed({ started, completed }, Date.parse(completed) + 60_000), "1:02:03");
});

test("settings remembers an unavailable category and falls back without replacing the saved choice", () => {
    const data = new Map();
    const storage = {
        getItem: (key) => data.get(key),
        setItem: (key, value) => data.set(key, value),
    };
    assert.equal(loadSettingsCategory(storage), "general");
    saveSettingsCategory("local-plugin", storage);
    assert.equal(availableSettingsCategory(["general", "workbench"], loadSettingsCategory(storage)), "general");
    assert.equal(availableSettingsCategory(["other"], loadSettingsCategory(storage)), "other");
    assert.equal(
        availableSettingsCategory(["general", "local-plugin"], loadSettingsCategory(storage)),
        "local-plugin"
    );
    const denied = {
        getItem() {
            throw Error("unavailable");
        },
    };
    assert.equal(loadSettingsCategory(denied), "general");
});

test("settings highlighting handles literal search terms and preserves original text", () => {
    const text = "Theme: [System] or system";
    const terms = settingsSearchTerms(" [SYSTEM]  theme ");
    const parts = highlightSettingMatch(text, terms);
    assert.equal(parts.map(({ text }) => text).join(""), text);
    assert.deepEqual(
        parts.filter(({ match }) => match).map(({ text }) => text),
        ["Theme", "[System]"]
    );
});

test("lifecycle operations for one plugin exclude conflicting operations and release on failure", async () => {
    const pending = new Set();
    const calls = [];
    const activation = Promise.withResolvers();
    const first = runGuarded(pending, ["one.plugin"], () => {
        calls.push("activate");
        return activation.promise;
    });
    await runGuarded(pending, ["one.plugin"], async () => calls.push("uninstall"));
    await runGuarded(pending, ["two.plugin"], async () => calls.push("other"));
    assert.deepEqual(calls, ["activate", "other"]);
    activation.reject(Error("activation failed"));
    await assert.rejects(first, /activation failed/);
    await runGuarded(pending, ["one.plugin"], async () => calls.push("retry"));
    assert.deepEqual(calls, ["activate", "other", "retry"]);
    assert.equal(pending.size, 0);
});

test("plugin refresh joins redundant requests and discards results invalidated during a read", async () => {
    const responses = [];
    const applied = [];
    const errors = [];
    const lifetime = new AbortController();
    const refresh = pluginRefresh(
        () => {
            const response = Promise.withResolvers();
            responses.push(response);
            return response.promise;
        },
        async (entries) => applied.push(entries),
        (error) => errors.push(error),
        lifetime.signal
    );
    const running = refresh();
    assert.equal(refresh(), running);
    await Promise.resolve();
    assert.equal(responses.length, 1);
    assert.equal(refresh(true), running);
    assert.equal(refresh(true), running);
    responses[0].resolve("stale");
    await Promise.resolve();
    assert.equal(responses.length, 2);
    assert.deepEqual(applied, []);
    responses[1].resolve("current");
    await running;
    assert.deepEqual(applied, ["current"]);
    const stopped = refresh();
    await Promise.resolve();
    lifetime.abort();
    responses[2].reject(Error("late"));
    await stopped;
    assert.deepEqual(errors, []);
});

test("inbox filters combine unread and severity without changing the source order", () => {
    const records = [
        { id: "1", read: false, severity: "warning" },
        { id: "2", read: true, severity: "warning" },
        { id: "3", read: false, severity: "error" },
    ];
    const ids = (unread, severity) => filterNotifications(records, unread, severity).map(({ id }) => id);
    assert.deepEqual(ids(false, ""), ["3", "2", "1"]);
    assert.deepEqual(ids(true, ""), ["3", "1"]);
    assert.deepEqual(ids(false, "warning"), ["2", "1"]);
    assert.deepEqual(ids(true, "warning"), ["1"]);
    assert.deepEqual(
        records.map(({ id }) => id),
        ["1", "2", "3"]
    );
});

test("Do Not Disturb dismisses existing notification toasts and suppressed events do not replay", () => {
    const shown = [];
    const dismissed = [];
    const delivery = notificationDelivery(
        (item) => shown.push(item.id),
        (id) => dismissed.push(id)
    );
    delivery.receive({ revision: 1, added: { id: "existing" } }, true);
    delivery.dismissAll();
    delivery.receive({ revision: 2, added: { id: "quiet" } }, false);
    delivery.receive({ revision: 2, added: { id: "quiet" } }, true);
    delivery.receive({ revision: 3, added: { id: "next" } }, true);
    assert.deepEqual(shown, ["existing", "next"]);
    assert.deepEqual(dismissed, ["existing"]);
});

test("notification sources use plugin names and preserve localized content", () => {
    const sources = new Map([["pavlith.mail", { en: "Mail", ru: "Почта" }]]);
    const mail = { owner: "pavlith.mail", title: "Message sent", titleRU: "Письмо отправлено", descriptionKey: "settings.saveError" };
    const notice = notificationContent(mail, sources);
    assert.deepEqual(notice.title, { en: "Message sent", ru: "Письмо отправлено" });
    assert.equal(notice.description, "settings.saveError");
    assert.deepEqual(notice.source, sources.get(mail.owner));
    assert.equal(notice.severity, "info");
    assert.equal(notificationContent({ owner: "milo.settings" }).source.en, "Milo");
    assert.equal(notificationContent({ owner: "milo" }).source.en, "Milo");
    assert.equal(notificationContent({ owner: "example.plugin" }).source.en, "example.plugin");
});

test("reading notifications dismisses their current toasts", () => {
    const dismissed = [];
    const delivery = notificationDelivery(() => {}, id => dismissed.push(id));
    for (const id of ["one", "two", "three"]) delivery.receive({ added: { id } }, true);
    delivery.receive({ read: "one" }, true);
    delivery.reconcile({ items: [{ id: "two", read: true }, { id: "three", read: false }] });
    delivery.receive({ readAll: true }, true);
    assert.deepEqual(dismissed, ["one", "two", "three"]);
});

test("notifications from snapshots and repeated live events are delivered as toasts at most once", () => {
    const shown = [];
    const dismissed = [];
    const delivery = notificationDelivery(
        (item) => shown.push(item.id),
        (id) => dismissed.push(id)
    );
    delivery.reconcile({ revision: 4, items: [{ id: "restored" }] });
    delivery.receive({ revision: 4, added: { id: "restored" } }, true);
    delivery.receive({ revision: 5, added: { id: "live" } }, true);
    delivery.receive({ revision: 5, added: { id: "live" } }, true);
    delivery.reconcile({ revision: 6, items: [] });
    delivery.receive({ revision: 5, added: { id: "live" } }, true);
    assert.deepEqual(shown, ["live"]);
    assert.deepEqual(dismissed, ["live"]);
});


test("task and plugin polling policies retain active fallbacks without idle churn", () => {
    assert.equal(taskReconcileInterval(undefined), 1000);
    assert.equal(taskReconcileInterval({ revision: 1, active: [] }), 15000);
    assert.equal(taskReconcileInterval({ revision: 2, active: [{}] }), 1000);
    assert.equal(pluginPollInterval(false, false, false), 0);
    assert.equal(pluginPollInterval(true, false, false), 0);
    assert.equal(pluginPollInterval(false, true, false), 10000);
    assert.equal(pluginPollInterval(true, true, false), 5000);
    assert.equal(pluginPollInterval(false, false, true), 5000);
});


test("log snapshots retain immutable records and filtering after front eviction", () => {
    const first = { id: 1, level: "info", owner: "milo", message: "Started" };
    const second = { id: 2, level: "warn", owner: "plugin", message: "Retry", fields: { count: 2 } };
    const third = { id: 3, level: "error", owner: "milo", message: "Failed" };
    const before = { revision: 2, records: [first, second] };
    assert.deepEqual(filterLogs(before.records, "", "", "RETRY"), [second]);
    assert.deepEqual(filterLogs(before.records, "", "", "count"), [second]);
    const after = applyLogChange(before, { revision: 3, evicted: 1, added: third });
    assert.deepEqual(after.records, [second, third]);
    assert.deepEqual(before.records, [first, second]);
    assert.equal(after.records[0], second);
    assert.deepEqual(filterLogs(after.records, "", "", "RETRY"), [second]);
    assert.deepEqual(applyLogChange(after, { revision: 4, evicted: 3 }).records, [second]);
});

test("plugin catalog cancels hidden reads and reconnects only once on resume", async () => {
    const lifetime = new AbortController();
    const requests = [];
    const applied = [];
    const errors = [];
    let subscriptions = 0;
    let connections = 0;
    const catalog = createPluginRefreshScope((signal) => {
        connections++;
        subscriptions++;
        return {
            refresh: pluginRefresh(
                () => {
                    const response = Promise.withResolvers();
                    requests.push({ ...response, signal });
                    return response.promise;
                },
                async (entries) => applied.push(entries),
                (error) => errors.push(error),
                signal
            ),
            dispose: () => subscriptions--,
        };
    }, lifetime.signal);

    await catalog.refresh();
    assert.equal(requests.length, 0);
    catalog.setVisible(true);
    catalog.setVisible(true);
    assert.equal(connections, 1);
    assert.equal(subscriptions, 1);
    const stale = catalog.refresh();
    await Promise.resolve();
    assert.equal(requests.length, 1);
    catalog.setVisible(false);
    assert.equal(requests[0].signal.aborted, true);
    assert.equal(subscriptions, 0);
    await catalog.refresh(true);
    assert.equal(requests.length, 1);
    catalog.setVisible(true);
    const fresh = catalog.refresh();
    await Promise.resolve();
    assert.equal(requests.length, 2);
    requests[1].resolve("fresh");
    await fresh;
    requests[0].resolve("stale");
    await stale;
    assert.deepEqual(applied, ["fresh"]);
    assert.deepEqual(errors, []);
    assert.equal(subscriptions, 1);
    lifetime.abort();
    assert.equal(requests[1].signal.aborted, true);
    assert.equal(subscriptions, 0);
    catalog.setVisible(true);
    await catalog.refresh();
    assert.equal(connections, 2);
});


test("desktop settings order general preferences before diagnostics without changing schema identities", () => {
    assert.deepEqual(desktopSettingsCategories(["appearance", "extension", "workbench", "general"]),
        ["general", "appearance", "workbench", "extension"]);
    const entries = ["logger.level", "settings.general.notification-toasts", "settings.general.custom", "settings.general.language"]
        .map((id) => ({ schema: { id } }));
    const groups = desktopGeneralGroups(entries);
    assert.deepEqual(groups.map(({ title }) => title), ["settings.group.preferences", "settings.group.diagnostics"]);
    assert.deepEqual(groups[0].entries, [entries[3], entries[1], entries[2]]);
    assert.deepEqual(groups[1].entries, [entries[0]]);
    assert.deepEqual(desktopGeneralGroups([entries[0]]), [{ title: "settings.group.diagnostics", entries: [entries[0]] }]);
    assert.deepEqual(desktopGeneralGroups([]), []);
});
