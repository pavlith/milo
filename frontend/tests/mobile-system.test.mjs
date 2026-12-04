import assert from "node:assert/strict";
import { test } from "node:test";
import { setImmediate } from "node:timers/promises";
import { get } from "svelte/store";
import { actionIDs, workbenchOwner } from "@milo-platform/workbench/actions/ids";
import { actionReference, connectCommandBackend } from "../src/lib/modules/command-backend.ts";
import { themeID } from "../src/lib/modules/settings/ids.ts";
import { createMobileNavigation } from "@milo-platform/workbench/mobile/navigation";
import { createMobileSearch } from "@milo-platform/workbench/mobile/search";
import { notificationsId, outputId, registerMobileSystem, tasksId } from "../src/lib/workbench/mobile/system.ts";
import { createWorkbenchRuntime } from "@milo-platform/workbench/shared/runtime";

const home = "test.shell.home";
const settings = "test.shell.settings";
const placement = "primary";

function setup(t) {
    const failures = [];
    const runtime = createWorkbenchRuntime({
        context: () => ({ layer: "workbench", flags: ["workbench"] }),
        report: (failure, id) => failures.push([failure, id]),
    });
    t.after(() => runtime.lifetime.dispose());
    for (const id of [home, "test.shell.search", settings]) {
        runtime.contributions.register(
            "test.shell",
            "mobileDestination",
            { id, title: id, placement },
            { component: () => {} }
        );
    }
    const navigation = createMobileNavigation(
        runtime.manager,
        runtime.contributions.mobileDestinations,
        home,
        runtime.lifetime,
        null,
        () => false
    );
    let category;
    registerMobileSystem(
        runtime.contributions,
        navigation.openScreen,
        settings,
        () => [{ schema: { id: themeID, category: "appearance" } }],
        (value) => (category = value),
        {}
    );
    return { runtime, navigation, failures, category: () => category };
}

test("system destinations are owner-scoped and notification action references recheck ownership", async (t) => {
    const {
        runtime: { contributions, actions },
        navigation,
        category,
    } = setup(t);
    const destinations = get(contributions.mobileDestinations);
    assert.deepEqual(
        destinations
            .filter((entry) => entry.placement === placement)
            .map(({ id }) => id)
            .sort(),
        [home, "test.shell.search", settings].sort()
    );
    assert.deepEqual(
        destinations
            .filter((entry) => entry.placement === "screen")
            .map(({ id, owner }) => [id, owner])
            .sort(),
        [
            [notificationsId, "milo.notify"],
            [outputId, "milo.logger"],
            [tasksId, "milo.task"],
        ].sort()
    );

    assert.equal(await actions.invoke({ id: actionIDs.notifications }, workbenchOwner), true);
    assert.equal(get(navigation).current.id, notificationsId);
    assert.equal(await actions.invoke(actionReference({ id: actionIDs.output }), "task"), false);
    assert.equal(get(navigation).current.id, notificationsId);
    assert.equal(await actions.invoke(actionReference({ id: actionIDs.tasks }), "task"), true);
    assert.equal(get(navigation).current.id, tasksId);
    assert.equal(
        await actions.invoke(actionReference({ id: actionIDs.tasks, args: { unexpected: "true" } }), "task"),
        false
    );
    assert.equal(
        await actions.invoke({ id: actionIDs.settings, args: { category: "workbench" } }, "milo.settings"),
        false
    );
    assert.equal(
        await actions.invoke({ id: actionIDs.settings, args: { category: "appearance" } }, "milo.settings"),
        true
    );
    assert.equal(category(), "appearance");
    assert.equal(get(navigation).current.id, settings);
    assert.equal(await navigation.back(), true);
    assert.equal(get(navigation).current.id, tasksId);
});

const call = (operation) => ({ cancelOn: (signal) => operation(signal) });

test("native action and task search catalogs use generated-call contracts and dispose with the mobile runtime", async (t) => {
    const { runtime, navigation, failures } = setup(t);
    const { contributions, actions, searches, lifetime } = runtime;
    const search = createMobileSearch(runtime);
    const catalogListeners = new Set();
    function onChanged(receive) {
        catalogListeners.add(receive);
        return () => catalogListeners.delete(receive);
    }
    let invoked;
    const stop = connectCommandBackend(
        contributions,
        {
            actions: {
                onChanged,
                async connect() {
                    return {
                        List: () =>
                            call(async () => [
                                {
                                    id: actionIDs.clearOutput,
                                    owner: "logger",
                                    title: "output.clear",
                                    delegates: [workbenchOwner],
                                },
                            ]),
                        Invoke: (ref, owner, context) =>
                            call(async () => {
                                invoked = { ref, owner, context };
                                throw new Error(
                                    "Binding call failed: Bound method returned an error: action unavailable"
                                );
                            }),
                    };
                },
            },
            search: {
                onChanged,
                async connect() {
                    return {
                        List: () =>
                            call(async () => [
                                {
                                    id: "task.history",
                                    owner: "task",
                                    label: "task.title",
                                    scope: "tasks",
                                    limit: 12,
                                    timeoutMS: 800,
                                },
                            ]),
                        Query: (id, query, limit) =>
                            call(async (signal) => {
                                assert.equal(id, "task.history");
                                assert.equal(query, "fixture");
                                assert.ok(limit <= 12);
                                assert.equal(signal.aborted, false);
                                return [{ id: "run.1", title: "Fixture task", action: { id: actionIDs.tasks } }];
                            }),
                    };
                },
            },
        },
        () => assert.fail("unexpected catalog failure")
    );
    lifetime.add(stop);
    await setImmediate();

    assert.equal(catalogListeners.size, 2);
    assert.equal(await actions.invoke({ id: actionIDs.clearOutput }, "task"), false);
    assert.equal(invoked, undefined);
    assert.equal(await actions.invoke({ id: actionIDs.clearOutput }, workbenchOwner), false);
    assert.deepEqual(JSON.parse(JSON.stringify(invoked)), {
        ref: { id: actionIDs.clearOutput, args: {} },
        owner: workbenchOwner,
        context: ["workbench"],
    });
    assert.deepEqual(failures.at(-1), ["unavailable", actionIDs.clearOutput]);

    const result = await new Promise((resolve) => {
        const off = search.groups.subscribe((groups) => {
            const match = groups.flatMap(({ results }) => results)[0];
            if (match) {
                off();
                resolve(match);
            }
        });
        search.run("fixture", get(searches));
    });
    assert.equal(result.owner, "task");
    assert.equal(await search.invoke(result), true);
    assert.equal(get(navigation).current.id, tasksId);
    await lifetime.dispose();
    assert.equal(catalogListeners.size, 0);
    assert.equal(actions.lookup(actionIDs.clearOutput), undefined);
});
