import assert from "node:assert/strict";
import test from "node:test";
import { mailClient } from "../../extensions/mail/shared/client.ts";

test("mail filters are sent to the backend before pagination", async () => {
    const calls = [];
    const client = mailClient({
        async query(id, input) {
            calls.push([id, input]);
            return { Messages: [], NextBeforeID: 0 };
        },
        invoke: async () => true,
        openSettings: async () => true,
    });
    await client.messages("folder", "subject", 42, true, true);
    assert.deepEqual(calls, [["pavlith.mail.messages", {
        folderId: "folder", search: "subject", unreadOnly: true, favoriteOnly: true, beforeId: 42, limit: 20,
    }]]);
    await client.messages("folder", "", 0);
    assert.equal("unreadOnly" in calls[1][1], false);
    assert.equal("favoriteOnly" in calls[1][1], false);
});

test("flag actions use owned identifiers and return their job identity", async () => {
    const actions = [];
    const client = mailClient({
        query: async () => ({}),
        invoke: async (ref) => { actions.push(ref); return true; },
        openSettings: async () => true,
    });
    const args = { folderId: "folder", ids: "[1,2]", unread: "false" };
    const seen = await client.start("seen", args);
    const favorite = await client.start("favorite", { folderId: "folder", ids: "[1]", favorite: "true" });
    assert.ok(seen && favorite && seen !== favorite);
    assert.deepEqual(actions[0], { id: "pavlith.mail.seen-set", args: { ...args, job: seen } });
    assert.equal(actions[1].id, "pavlith.mail.favorite-set");
    assert.equal(actions[1].args.job, favorite);
});
