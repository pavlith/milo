import assert from "node:assert/strict";
import test from "node:test";
import { ActionRegistry } from "@milo-platform/workbench/actions/registry";
import { SearchRegistry } from "@milo-platform/workbench/search/registry";
import { availableActions, createToolSession } from "../src/lib/modules/agent/tools.ts";
import { decodeReply, parsePlan, allowsTool } from "../src/lib/modules/agent/protocol.ts";

const t = (value) => typeof value === "string" ? value : value.en;
const call = (name, args) => ({ id: "call", type: "function", function: { name, arguments: JSON.stringify(args) } });
const registry = () => new ActionRegistry(() => ({ layer: "workbench", flags: ["workbench"] }), () => {});

test("agent sees only explicit delegations and does not execute proposals", async () => {
    const actions = registry();
    let ran = 0;
    actions.register({ id: "test.owner.create", owner: "test.owner", title: "Create", delegates: ["milo.agent"],
        validate: (args) => typeof args.title === "string", run: () => { ran++; } });
    actions.register({ id: "test.owner.delete", owner: "test.owner", title: "Delete", delegates: ["*"], run: () => { ran++; } });
    const session = createToolSession(actions, new SearchRegistry());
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
    const session = createToolSession(actions, searches);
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
    const session = createToolSession(actions, new SearchRegistry());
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
