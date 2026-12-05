import assert from "node:assert/strict";
import { readFileSync } from "node:fs";
import test from "node:test";
import { compileModule } from "svelte/compiler";
import ts from "typescript";

// Compile the actual rune module with the server transform: these tests exercise
// request orchestration and state transitions, not browser reactivity.
const source = new URL("../../pkgs/view/src/state/paged.svelte.ts", import.meta.url);
const js = ts.transpileModule(readFileSync(source, "utf8"), {
    compilerOptions: { target: ts.ScriptTarget.ESNext, module: ts.ModuleKind.ESNext },
}).outputText;
const compiled = compileModule(js, { filename: "paged.svelte.js", generate: "server" }).js.code;
const resolved = compiled.replace(/\b(from|import)\s+(['"])([^'"]+)\2/g, (_, keyword, quote, specifier) =>
    keyword + " " + JSON.stringify(specifier.startsWith(".") ? new URL(specifier, source).href : import.meta.resolve(specifier)));
const { paged } = await import("data:text/javascript;base64," + Buffer.from(resolved).toString("base64"));

const key = item => item.id;
const page = (id, next) => ({ items: [{ id }], next });

test("pagination retries the failed append and preserves the previous collection", async () => {
    const calls = [];
    let fail = true;
    const state = paged(async cursor => {
        calls.push(cursor);
        if (cursor === "next" && fail) throw new Error("offline");
        return cursor === "" ? page("a", "next") : page("b", "");
    }, "", key);
    await state.refresh();
    await state.more();
    assert.equal(state.failed, true);
    assert.equal(state.operation, "more");
    assert.deepEqual(state.items, [{ id: "a" }]);
    assert.equal(state.next, "next");
    assert.equal(state.count, 1);
    fail = false;
    await state.retry();
    assert.deepEqual(calls, ["", "next", "next"]);
    assert.deepEqual(state.items, [{ id: "a" }, { id: "b" }]);
    assert.equal(state.count, 2);
    assert.equal(state.failed, false);
});

test("refresh retry preserves the requested page depth and old data", async () => {
    let fail = false;
    const calls = [];
    const state = paged(async cursor => {
        calls.push(cursor);
        if (cursor === "b" && fail) throw new Error("offline");
        return cursor === "" ? page("a", "b") : cursor === "b" ? page("b", "c") : page("c", "");
    }, "", key);
    await state.refresh();
    fail = true;
    await state.refresh(3);
    assert.equal(state.failed, true);
    assert.deepEqual(state.items, [{ id: "a" }]);
    assert.equal(state.next, "b");
    assert.equal(state.count, 1);
    fail = false;
    await state.retry();
    assert.deepEqual(calls, ["", "", "b", "", "b", "c"]);
    assert.deepEqual(state.items, [{ id: "a" }, { id: "b" }, { id: "c" }]);
    assert.equal(state.count, 3);
    assert.equal(state.failed, false);
});

test("superseded and invalidated requests cannot replace current results", async () => {
    const requests = [];
    const state = paged((cursor, signal) => new Promise(resolve => requests.push({ signal, resolve })), "", key);
    const old = state.refresh();
    const newer = state.refresh();
    assert.equal(requests[0].signal.aborted, true);
    requests[1].resolve(page("new", ""));
    await newer;
    requests[0].resolve(page("old", ""));
    await old;
    assert.deepEqual(state.items, [{ id: "new" }]);
    const pending = state.refresh();
    state.invalidate(true);
    assert.equal(requests[2].signal.aborted, true);
    requests[2].resolve(page("stale", ""));
    await pending;
    assert.deepEqual(state.items, []);
    assert.equal(state.loading, false);
    assert.equal(state.loaded, false);
    assert.equal(state.failed, false);
});
