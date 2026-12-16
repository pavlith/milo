import assert from "node:assert/strict";
import test from "node:test";
import { get } from "svelte/store";
import { createViewRefresh } from "@milo-platform/workbench/shared/view-refresh";

test("refresh is exposed only while a view has an attached listener", () => {
    const { refresh, attach } = createViewRefresh();
    let calls = 0;
    assert.equal(get(refresh.enabled), false);
    refresh.run();
    const detach = attach(() => calls++);
    assert.equal(get(refresh.enabled), true);
    refresh.run();
    assert.equal(calls, 1);
    detach();
    assert.equal(get(refresh.enabled), false);
    refresh.run();
    assert.equal(calls, 1);
});

test("old frame cleanup cannot remove the replacement view listener", () => {
    const { refresh, attach } = createViewRefresh();
    const calls = [];
    const old = attach(() => calls.push("old"));
    const replacement = attach(() => calls.push("new"));
    old();
    refresh.run();
    assert.deepEqual(calls, ["new"]);
    replacement();
    assert.equal(get(refresh.enabled), false);
});

test("refresh stays isolated to its own view", () => {
    const first = createViewRefresh();
    const second = createViewRefresh();
    const calls = [];
    first.attach(() => calls.push("first"));
    second.attach(() => calls.push("second"));
    first.refresh.run();
    assert.deepEqual(calls, ["first"]);
});

test("an asynchronous refresh blocks repeats and a stale completion cannot clear replacement busy state", async () => {
    const { refresh, attach } = createViewRefresh();
    const completion = Promise.withResolvers();
    const replacement = Promise.withResolvers();
    let calls = 0;
    attach(() => {
        calls++;
        return completion.promise;
    });
    refresh.run();
    refresh.run();
    assert.equal(calls, 1);
    assert.equal(get(refresh.busy), true);

    attach(() => replacement.promise);
    refresh.run();
    completion.resolve();
    await completion.promise;
    assert.equal(get(refresh.busy), true);
    replacement.resolve();
    await replacement.promise;
    assert.equal(get(refresh.busy), false);
});
