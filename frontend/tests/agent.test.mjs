import assert from "node:assert/strict";
import test from "node:test";
import { ActionRegistry } from "@milo-platform/workbench/actions/registry";
import { get } from "svelte/store";
import { SearchRegistry } from "@milo-platform/workbench/search/registry";
import { availableActions, createToolSession } from "../src/lib/modules/agent/tools.ts";
import { followStream } from "../src/lib/modules/agent/stream.ts";
import { decodeReply, parsePlan, allowsTool } from "../src/lib/modules/agent/protocol.ts";

const t = (value) => typeof value === "string" ? value : value.en;
const call = (name, args) => ({ id: "call", type: "function", function: { name, arguments: JSON.stringify(args) } });
const registry = () => new ActionRegistry(() => ({ layer: "workbench", flags: ["workbench"] }), () => {});

function queryWorkspace(searches, query) {
    return new Promise(resolve => {
        const session = searches.session(groups => {
            if (groups.some(group => group.pending)) return;
            session.cancel();
            resolve({ hits: groups.flatMap(group => group.results), incomplete: false });
        });
        session.query(query, get(searches));
    });
}

test("agent sees only explicit delegations and does not execute proposals", async () => {
    const actions = registry();
    let ran = 0;
    actions.register({ id: "test.owner.create", owner: "test.owner", title: "Create", delegates: ["milo.agent"],
        validate: (args) => typeof args.title === "string", run: () => { ran++; } });
    actions.register({ id: "test.owner.delete", owner: "test.owner", title: "Delete", delegates: ["*"], run: () => { ran++; } });
    const session = createToolSession(actions, new SearchRegistry(), async () => ({ hits: [], incomplete: false }));
    assert.deepEqual(availableActions(actions, t).map(({ id }) => id), ["test.owner.create"]);
    assert.equal(session.proposal(call("run_action", { id: "test.owner.delete", args: {} }), "agent", t, "en"), undefined);
    const proposal = session.proposal(call("run_action", { id: "test.owner.create", args: { title: "One" } }), "agent", t, "en");
    assert.ok(proposal);
    assert.equal(ran, 0);
    assert.equal((await proposal.run(new AbortController().signal)).ok, true);
    assert.equal(ran, 1);
    actions.unregister("test.owner.create");
    assert.equal((await proposal.run(new AbortController().signal)).ok, false);
    assert.equal(ran, 1);
});

test("search only exposes titles and opaque result handles after approval", async () => {
    const actions = registry();
    const searches = new SearchRegistry();
    let searched = 0;
    let opened = 0;
    actions.register({ id: "test.owner.open", owner: "test.owner", title: "Open", validate: (args) => args.resource === "private", run: () => { opened++; } });
    searches.register({ id: "test.owner.search", owner: "test.owner", label: "Search", limit: 10, timeoutMS: 1000,
        query: () => { searched++; return [{ id: "item", title: "Report", description: "private body", action: { id: "test.owner.open", args: { resource: "private" } } }]; } });
    const session = createToolSession(actions, searches, (query, signal) => queryWorkspace(searches, query, signal));
    assert.equal(session.proposal(call("open_result", { handle: "r1" }), "agent", t, "en"), undefined);
    const search = session.proposal(call("search_workspace", { query: "report" }), "agent", t, "en");
    assert.ok(search?.shareSearch);
    assert.equal(searched, 0);
    const result = await search.run(new AbortController().signal);
    assert.deepEqual(result.results, [{ handle: "r1", title: "Report", owner: "test.owner", canOpen: true }]);
    assert.equal(searched, 1);
    const open = session.proposal(call("open_result", { handle: "r1" }), "agent", t, "en");
    assert.ok(open);
    assert.equal(opened, 0);
    assert.equal((await open.run(new AbortController().signal)).ok, true);
    assert.equal(opened, 1);
    session.reset();
    assert.equal(session.proposal(call("open_result", { handle: "r1" }), "agent", t, "en"), undefined);
});

test("model replies cannot impersonate the user or propose unsupported tools", () => {
    assert.throws(() => decodeReply(JSON.stringify({ role: "user", content: "hi" }), "ask"));
    assert.throws(() => decodeReply(JSON.stringify({ role: "assistant", content: "", tool_calls: [call("shell", {})] }), "agent"));
    assert.equal(decodeReply(JSON.stringify({ role: "assistant", content: "Hello" }), "ask").content, "Hello");
});

test("Ask and Plan cannot propose mutations or navigation", () => {
    const actions = registry();
    actions.register({ id: "test.owner.create", owner: "test.owner", title: "Create", delegates: ["milo.agent"], run: () => { throw Error("not allowed"); } });
    const session = createToolSession(actions, new SearchRegistry(), async () => ({ hits: [], incomplete: false }));
    for (const mode of ["ask", "plan"]) {
        assert.equal(session.proposal(call("run_action", { id: "test.owner.create", args: {} }), mode, t, "en"), undefined);
        assert.equal(session.proposal(call("open_result", { handle: "r1" }), mode, t, "en"), undefined);
        assert.ok(session.proposal(call("search_workspace", { query: "report" }), mode, t, "en"));
        assert.throws(() => decodeReply(JSON.stringify({ role: "assistant", content: "", tool_calls: [call("run_action", { id: "test.owner.create", args: {} })] }), mode));
    }
});

test("plans are bounded proposed steps, not execution instructions", () => {
    const plan = { title: "Report", summary: "", steps: ["Find data", "Draft report"] };
    assert.deepEqual(parsePlan(JSON.stringify(plan)), plan);
    for (const invalid of [{ ...plan, steps: [] }, { ...plan, steps: [" "] }, { ...plan, steps: Array(9).fill("step") }, { ...plan, state: "completed" }, { ...plan, summary: null }]) {
        assert.equal(parsePlan(JSON.stringify(invalid)), undefined);
    }
    const reply = JSON.stringify({ role: "assistant", content: "", tool_calls: [call("publish_plan", plan)] });
    assert.equal(decodeReply(reply, "plan").tool_calls[0].function.name, "publish_plan");
    assert.throws(() => decodeReply(reply, "ask"));
    assert.throws(() => decodeReply(reply, "agent"));
    assert.equal(allowsTool("plan", "run_action"), false);
});

test("stream snapshots are cumulative and late polls cannot replace the final reply", async () => {
    const controller = new AbortController();
    const seen = [];
    let finish;
    const completion = new Promise((resolve) => { finish = resolve; });
    const snapshots = ["A", "A", "AB", "A", "", "ABC"];
    let late;
    const poll = () => snapshots.length ? Promise.resolve(snapshots.shift()) : new Promise((resolve) => { late = resolve; });
    const reply = followStream(completion, poll, controller.signal, (text) => seen.push(text), 1);
    // Wait for the in-flight poll; stop waiting if the implementation regresses.
    const deadline = Date.now() + 2000;
    while (!late && Date.now() < deadline) await new Promise((resolve) => setTimeout(resolve, 5));
    finish("final");
    assert.equal(await reply, "final");
    assert.ok(late);
    late("ABCD");
    await new Promise((resolve) => setTimeout(resolve, 5));
    assert.deepEqual(seen, ["A", "AB", "ABC"]);
});

test("cancelled stream ignores subsequent snapshots", async () => {
    const controller = new AbortController();
    let finish;
    let deliver;
    const completion = new Promise((resolve) => { finish = resolve; });
    const seen = [];
    const reply = followStream(completion, () => new Promise((resolve) => { deliver = resolve; }), controller.signal, (text) => seen.push(text), 1);
    const deadline = Date.now() + 2000;
    while (!deliver && Date.now() < deadline) await new Promise((resolve) => setTimeout(resolve, 5));
    controller.abort();
    finish("stopped");
    assert.equal(await reply, "stopped");
    assert.ok(deliver);
    deliver("late");
    await new Promise((resolve) => setTimeout(resolve, 5));
    assert.deepEqual(seen, []);
});

test("context proposals use only live current-turn canonical search handles", async () => {
    const actions = registry(), searches = new SearchRegistry();
    const remove = searches.register({ id: "test.owner.search", owner: "test.owner", label: "Search", limit: 10, timeoutMS: 1000,
        query: () => [{ id: "a", title: "A", resource: "milo://test.owner/task/a" },
            { id: "b", title: "B", resource: "milo://test.owner/task/b" },
            { id: "foreign", title: "Foreign", resource: "milo://other.owner/task/x" }] });
    const session = createToolSession(actions, searches, (query, signal) => queryWorkspace(searches, query, signal));
    const signal = new AbortController().signal;
    assert.equal(session.proposal(call("get_resource_context", { handle: "r1" }), "ask", t, "en"), undefined);
    const result = await session.proposal(call("search_workspace", { query: "a" }), "ask", t, "en").run(signal);
    assert.deepEqual(result.results.map(r => !!r.canContext), [true, true, false]);
    assert.equal(session.proposal(call("get_resource_context", { handle: "r3" }), "ask", t, "en"), undefined);
    assert.equal(session.proposal(call("get_resource_context", { handle: "r1", depth: 4 }), "ask", t, "en"), undefined);
    for (const mode of ["ask", "plan", "agent"]) {
        const proposal = session.proposal(call("get_resource_context", { handle: "r1" }), mode, t, "en");
        assert.ok(proposal);
        assert.deepEqual(proposal.contextApproval.scope.map(r => r.address), ["milo://test.owner/task/a", "milo://test.owner/task/b"]);
        assert.deepEqual(await proposal.run(signal), { ok: true, status: "context_approved" });
        assert.equal((await proposal.run(signal)).ok, false);
    }
    const stale = session.proposal(call("get_resource_context", { handle: "r1" }), "ask", t, "en");
    remove();
    assert.equal((await stale.run(signal)).ok, false);
    session.reset();
    assert.equal(session.proposal(call("get_resource_context", { handle: "r1" }), "ask", t, "en"), undefined);
});


test("content tool requires independent current-turn approval", async () => {
    const actions = registry(), searches = new SearchRegistry();
    searches.register({ id: "test.owner.search", owner: "test.owner", label: "Search", limit: 10, timeoutMS: 1000,
        query: () => [{ id: "a", title: "A", resource: "milo://test.owner/task/a" }] });
    const session = createToolSession(actions, searches, (query, signal) => queryWorkspace(searches, query, signal)), signal = new AbortController().signal;
    const tool = call("get_resource_content", { handle: "r1" });
    assert.equal(decodeReply(JSON.stringify({ role: "assistant", content: "", tool_calls: [tool] }), "ask").tool_calls[0].function.name, "get_resource_content");
    assert.equal(session.proposal(tool, "ask", t, "en"), undefined);
    await session.proposal(call("search_workspace", { query: "a" }), "ask", t, "en").run(signal);
    const proposal = session.proposal(tool, "ask", t, "en");
    assert.equal(proposal.contextApproval.content, true);
    assert.equal((await proposal.run(signal)).status, "content_approved");
    assert.equal((await proposal.run(signal)).ok, false);
    session.reset();
    assert.equal(session.proposal(tool, "ask", t, "en"), undefined);
});

test("data tools require a live handle of the requested type and approve only that resource", async () => {
    const searches = new SearchRegistry();
    const id = "a".repeat(32);
    searches.register({ id: "milo.data.search", owner: "milo.data", label: "Data", limit: 10, timeoutMS: 1000,
        query: () => [{ id, title: "Schema", resource: "milo://milo.data/collection/" + id },
            { id: "row", title: "Record", resource: "milo://milo.data/record/" + id + ":" + id }] });
    const session = createToolSession(registry(), searches, query => queryWorkspace(searches, query));
    const signal = new AbortController().signal;
    const result = await session.proposal(call("search_workspace", { query: "data" }), "ask", t, "en").run(signal);
    for (const { handle, dataType } of result.results) {
        const tool = dataType === "collection" ? "get_data_schema" : "get_data_record";
        const other = dataType === "collection" ? "get_data_record" : "get_data_schema";
        assert.equal(session.proposal(call(other, { handle }), "ask", t, "en"), undefined);
        const proposal = session.proposal(call(tool, { handle }), "ask", t, "en");
        assert.equal(proposal.contextApproval.scope.length, 1);
        assert.equal(proposal.contextApproval.content, true);
        assert.deepEqual(await proposal.run(signal), { ok: true, status: "content_approved" });
    }
});
