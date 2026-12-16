import assert from "node:assert/strict";
import test from "node:test";
import { get } from "svelte/store";
import { createChatHistory } from "../src/lib/modules/agent/chat-history.ts";

function snapshot(content, extra = {}) {
    return {
        messages: content ? [{ role: "user", content }] : [],
        provider: { provider: "chatgpt", account: "account-a", model: "model-a" },
        mode: "ask", prompt: "", audit: {}, outcomes: {}, receipts: {},
        plans: {}, interrupted: {}, feedback: "", failure: "", ...extra,
    };
}

test("assistant history keeps conversations and provider selections independent", () => {
    const history = createChatHistory();
    const first = snapshot("First\n  request", { receipts: { 1: { callId: "receipt-a" } } });
    const second = snapshot("Second request", { provider: { provider: "api" }, mode: "plan" });
    history.setCurrent("a");
    history.save("a", first);
    history.save("b", second);
    assert.deepEqual(get(history.entries).map(({ id, title }) => [id, title]), [
        ["b", "Second request"], ["a", "First request"],
    ]);
    history.setCurrent("b");
    assert.equal(get(history.current), "b");
    const updatedAt = get(history.entries).find(item => item.id === "a").updatedAt;
    history.save("a", first);
    assert.equal(get(history.entries)[0].id, "b");
    assert.equal(get(history.entries).find(item => item.id === "a").updatedAt, updatedAt);
    assert.deepEqual(history.read("a"), first);
    assert.deepEqual(history.read("b"), second);
    assert.equal(history.read("missing"), undefined);
});

test("blank chats are not listed and updates do not duplicate conversations", () => {
    const history = createChatHistory();
    history.save("blank", snapshot(""));
    assert.equal(get(history.entries).length, 0);
    history.save("draft", snapshot("", { prompt: "Unsent draft" }));
    history.save("draft", snapshot("Submitted message"));
    assert.deepEqual(get(history.entries).map(({ id, title }) => [id, title]), [
        ["draft", "Submitted message"],
    ]);
    history.save("draft", snapshot(""));
    assert.equal(get(history.entries).length, 0);
    assert.equal(history.read("draft"), undefined);
});
