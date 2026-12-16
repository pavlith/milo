import assert from "node:assert/strict";
import test from "node:test";
import { referenceProviders, referenceMatches, searchResourceReferences, openResourceReference } from "../../sdk/typescript/integrations.ts";

test("reference directory produces canonical bounded matches without trusting provider identity", () => {
    const matches = referenceMatches("pavlith.mail", "message", [
        null, { id: "bad/id", name: "Bad" }, { id: 42, name: "Bad" },
        { id: "42", name: "Subject", owner: "other.plugin" },
        { id: "42", name: " Updated " }, { id: "43", name: "" },
    ]);
    assert.deepEqual(matches, [
        { ref: { owner: "pavlith.mail", type: "message", id: "42" }, uri: "milo://pavlith.mail/message/42", label: "Updated" },
        { ref: { owner: "pavlith.mail", type: "message", id: "43" }, uri: "milo://pavlith.mail/message/43", label: "43" },
    ]);
    assert.equal(referenceMatches("pavlith.drive", "entry", Array.from({length: 30}, (_, i) => ({id: String(i), name: "File"}))).length, 24);
    assert.throws(() => referenceMatches("pavlith.mail", "message", null), /Invalid reference results/);
});

test("shared search and open use only the declared peer provider and canonical target", async () => {
    const calls = [];
    const api = {
        available: async (cap, operation) => { calls.push([cap.id, operation]); return true; },
        call: async (cap, operation, input) => { calls.push([cap.id, operation, input]); return [{id: "42", name: "Subject"}]; },
        open: async (cap, operation, input) => { calls.push([cap.id, operation, input]); return true; },
    };
    const [match] = await searchResourceReferences(api, referenceProviders.message, " subject ");
    await openResourceReference(api, match.ref);
    assert.deepEqual(calls, [
        ["mail.references", "search"], ["mail.references", "search", {search: "subject"}],
        ["mail.references", "open"], ["mail.references", "open", {id: "42"}],
    ]);
    await assert.rejects(openResourceReference(api, {...match.ref, owner: "pavlith.drive"}), /Resource unavailable/);
    await assert.rejects(openResourceReference({...api, open: async () => false}, match.ref), /Resource unavailable/);
    await assert.rejects(searchResourceReferences({...api, available: async () => false}, referenceProviders.message, "x"), /Provider unavailable/);
    await assert.rejects(searchResourceReferences(api, referenceProviders.message, "я".repeat(97)), /Invalid search/);
    const controller = new AbortController();
    controller.abort();
    await assert.rejects(searchResourceReferences(api, referenceProviders.message, "x", controller.signal), {name: "AbortError"});
});
