import assert from "node:assert/strict";
import test from "node:test";
import { connectProjection } from "../src/lib/modules/projection.ts";

const flush = () => new Promise((resolve) => setImmediate(resolve));

test("snapshot and live events reconcile without rendering duplicate deltas", async () => {
    let complete;
    let receive;
    let value;
    let disposed = false;
    const applied = [];
    const stop = connectProjection(
        () => new Promise((resolve) => (complete = resolve)),
        (handler) => {
            receive = handler;
            return () => (disposed = true);
        },
        (current, delta) => ({ revision: delta.revision, entries: [...current.entries, delta.entry] }),
        (state) => (value = state.value),
        (delta) => applied.push(delta.entry)
    );
    receive({ revision: 2, entry: "two" });
    receive({ revision: 1, entry: "one" });
    complete({ revision: 1, entries: ["one"] });
    await flush();
    receive({ revision: 2, entry: "duplicate" });
    assert.deepEqual(value, { revision: 2, entries: ["one", "two"] });
    assert.deepEqual(applied, ["two"]);
    stop();
    assert.equal(disposed, true);
    receive({ revision: 3, entry: "late" });
    assert.equal(value.revision, 2);
});

test("a missing revision triggers a fresh snapshot", async () => {
    let receive;
    let value;
    const snapshots = [{ revision: 0 }, { revision: 3 }];
    const stop = connectProjection(
        async () => snapshots.shift(),
        (handler) => {
            receive = handler;
            return () => {};
        },
        (_, delta) => delta,
        (state) => (value = state.value)
    );
    await flush();
    receive({ revision: 3 });
    await flush();
    assert.equal(value.revision, 3);
    stop();
});

test(
    "periodic reconciliation recovers a terminal update when there is no later event",
    { timeout: 1000 },
    async (t) => {
        let snapshot = { revision: 1, active: ["task"], completed: [] };
        const seen = [];
        let complete;
        const updated = new Promise((resolve) => (complete = resolve));
        const stop = connectProjection(
            async () => snapshot,
            () => () => {},
            (_, delta) => delta,
            ({ value }) => {
                seen.push(value.revision);
                if (value.revision === 2) complete(value);
            },
            undefined,
            5
        );
        t.after(stop);
        await flush();
        snapshot = { revision: 2, active: [], completed: ["task"] };
        assert.deepEqual(await updated, snapshot);
        assert.deepEqual(seen, [1, 2]);
    }
);


test("unchanged snapshots and unresolved gaps do not publish or spin", async (t) => {
    t.mock.timers.enable({ apis: ["setTimeout"] });
    let receive;
    let revision = 1;
    let loads = 0;
    const seen = [];
    const stop = connectProjection(
        async () => ({ revision: (loads++, revision) }),
        (handler) => { receive = handler; return () => {}; },
        (_, delta) => delta,
        ({ value }) => seen.push(value.revision),
        undefined,
        1000
    );
    t.after(stop);
    await flush();
    t.mock.timers.tick(1000);
    await flush();
    assert.equal(loads, 2);
    assert.deepEqual(seen, [1]);
    receive({ revision: 3 });
    await flush();
    assert.equal(loads, 3);
    receive({ revision: 4 });
    await flush();
    assert.equal(loads, 3);
    t.mock.timers.tick(249);
    await flush();
    assert.equal(loads, 3);
    t.mock.timers.tick(1);
    await flush();
    assert.equal(loads, 4);
    revision = 4;
    t.mock.timers.tick(499);
    await flush();
    assert.equal(loads, 4);
    t.mock.timers.tick(1);
    await flush();
    assert.equal(loads, 5);
    assert.deepEqual(seen, [1, 4]);
    stop();
    t.mock.timers.tick(10000);
    await flush();
    assert.equal(loads, 5);
});

test("adaptive reconciliation changes cadence on live task start and terminal snapshot", async (t) => {
    t.mock.timers.enable({ apis: ["setTimeout"] });
    let receive;
    let snapshot = { revision: 1, active: [] };
    let loads = 0;
    const seen = [];
    const stop = connectProjection(
        async () => { loads++; return snapshot; },
        (handler) => { receive = handler; return () => {}; },
        (_, delta) => delta,
        ({ value }) => seen.push(value.revision),
        undefined,
        (value) => value?.active.length ? 1000 : 15000
    );
    t.after(stop);
    await flush();
    t.mock.timers.tick(10000);
    await flush();
    assert.equal(loads, 1);
    snapshot = { revision: 2, active: ["task"] };
    receive(snapshot);
    t.mock.timers.tick(999);
    await flush();
    assert.equal(loads, 1);
    snapshot = { revision: 3, active: [] };
    t.mock.timers.tick(1);
    await flush();
    assert.equal(loads, 2);
    assert.deepEqual(seen, [1, 2, 3]);
    t.mock.timers.tick(14999);
    await flush();
    assert.equal(loads, 2);
    t.mock.timers.tick(1);
    await flush();
    assert.equal(loads, 3);
    assert.deepEqual(seen, [1, 2, 3]);
});

test("a failed gap recovery retains the last state and retries without another event", async (t) => {
    t.mock.timers.enable({ apis: ["setTimeout"] });
    let receive;
    let loads = 0;
    const seen = [];
    const stop = connectProjection(
        async () => {
            loads++;
            if (loads === 2) throw Error("temporary failure");
            return { revision: loads === 1 ? 1 : 3 };
        },
        (handler) => { receive = handler; return () => {}; },
        (_, delta) => delta,
        (state) => seen.push(state),
    );
    t.after(stop);
    await flush();
    receive({ revision: 3 });
    await flush();
    assert.deepEqual(seen, [{ status: "ready", value: { revision: 1 } }]);
    t.mock.timers.tick(250);
    await flush();
    assert.equal(loads, 3);
    assert.deepEqual(seen.at(-1), { status: "ready", value: { revision: 3 } });
});

test("native projections share one subscription per instance and cancel in-flight loads on disposal", async () => {
    const { projectService } = await import("../src/lib/modules/backend-store.ts");
    const { get } = await import("svelte/store");
    const { setImmediate } = await import("node:timers/promises");
    const listeners = new Set();
    const requests = [];
    const service = {
        onChanged(receive) {
            listeners.add(receive);
            return () => listeners.delete(receive);
        },
        async connect() {
            return {
                List() {
                    return {
                        cancelOn(signal) {
                            assert.ok(listeners.size, "subscription must precede the snapshot");
                            return new Promise((resolve) => requests.push({ signal, resolve }));
                        },
                    };
                },
            };
        },
    };
    const first = projectService(service, (state, delta) => ({ ...state, ...delta }));
    const second = projectService(service, (state, delta) => ({ ...state, ...delta }));
    const releaseFirst = first.subscribe(() => {});
    const releaseAnother = first.subscribe(() => {});
    const releaseSecond = second.subscribe(() => {});
    await setImmediate();
    assert.equal(listeners.size, 2);
    assert.equal(requests.length, 2);
    requests[0].resolve({ revision: 1, items: ["first"] });
    await setImmediate();
    assert.deepEqual(get(first), { status: "ready", value: { revision: 1, items: ["first"] } });
    assert.equal(get(second).status, "loading");
    releaseFirst();
    assert.equal(listeners.size, 2);
    releaseSecond();
    assert.equal(listeners.size, 1);
    assert.equal(requests[1].signal.aborted, true);
    requests[1].resolve({ revision: 2, items: ["stale"] });
    releaseAnother();
    assert.equal(listeners.size, 0);
});
