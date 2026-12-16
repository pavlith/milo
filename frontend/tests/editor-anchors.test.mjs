import assert from "node:assert/strict";
import test from "node:test";
import { createEditorAnchors, validEditorAnchor } from "../src/lib/modules/plugins/editor-anchors.ts";

test("pending anchor replays after mount and is scoped to the tab context", () => {
    const mailbox = createEditorAnchors(), a = {}, b = {};
    mailbox.publish(a, "first");
    const seen = [];
    const stop = mailbox.subscribe(a, value => seen.push(value));
    mailbox.subscribe(b, () => assert.fail("other tab received anchor"));
    assert.equal(seen[0].value, "first");
    stop();
    mailbox.subscribe(a, value => seen.push(value));
    assert.equal(seen.length, 2);
    mailbox.acknowledge(a, seen[1].id);
    mailbox.subscribe(a, () => assert.fail("consumed anchor replayed"));
});

test("last anchor wins and stale acknowledgements cannot consume it", () => {
    const mailbox = createEditorAnchors(), a = {};
    const seen = [];
    const stop = mailbox.subscribe(a, value => seen.push(value));
    mailbox.publish(a, "first");
    mailbox.publish(a, "second");
    mailbox.acknowledge(a, seen[0].id);
    stop();
    mailbox.subscribe(a, value => seen.push(value));
    assert.equal(seen.at(-1).value, "second");
    for (const bad of [null, "", "a\n", "x".repeat(257)]) assert.equal(validEditorAnchor(bad), false);
    assert.throws(() => mailbox.publish(a, ""));
});
