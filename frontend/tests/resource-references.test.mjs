import assert from "node:assert/strict";
import test from "node:test";
import { pluginIntegrations, discoverResourceReferences, referenceProviderKey, parseReferenceProvider, referenceMatches, searchResourceReferences, openResourceReference } from "../../sdk/typescript/integrations.ts";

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
    const provider = { owner: "pavlith.mail", type: "message" };
    const calls = [];
    const api = {
        available: async (cap, operation) => { calls.push([cap, operation]); return cap.provider === provider.owner && cap.resourceType === provider.type; },
        call: async (cap, operation, input) => { calls.push([cap, operation, input]); return [{id: "42", name: "Subject"}]; },
        open: async (cap, operation, input) => { calls.push([cap, operation, input]); return true; },
    };
    const [match] = await searchResourceReferences(api, provider, " subject ");
    await openResourceReference(api, match.ref);
    const cap = { id: "milo.resource.references", version: 1, provider: provider.owner, resourceType: provider.type };
    assert.deepEqual(calls, [
        [cap, "search"], [cap, "search", {search: "subject"}],
        [cap, "open"], [cap, "open", {id: "42"}],
    ]);
    await assert.rejects(openResourceReference(api, {...match.ref, owner: "pavlith.drive"}), /Resource unavailable/);
    await assert.rejects(openResourceReference({...api, open: async () => false}, match.ref), /Resource unavailable/);
    await assert.rejects(searchResourceReferences({...api, available: async () => false}, provider, "x"), /Provider unavailable/);
    await assert.rejects(searchResourceReferences(api, provider, "я".repeat(97)), /Invalid search/);
    const controller = new AbortController();
    controller.abort();
    await assert.rejects(searchResourceReferences(api, provider, "x", controller.signal), {name: "AbortError"});
});

test("reference selectors survive the integration bridge", async () => {
    const calls = [];
    const api = pluginIntegrations(async (method, params) => {
        calls.push([method, JSON.parse(JSON.stringify(params))]);
        return method === "integration.available" ? true : { value: [{ id: "r1", name: "Record" }], opened: true };
    });
    const [match] = await searchResourceReferences(api, { owner: "example.custom", type: "record" }, "record");
    await openResourceReference(api, match.ref);
    const selector = { id: "milo.resource.references", version: 1, provider: "example.custom", resourceType: "record" };
    assert.deepEqual(calls, [
        ["integration.available", { ...selector, operation: "search" }],
        ["integration.call", { ...selector, operation: "search", input: { search: "record" } }],
        ["integration.available", { ...selector, operation: "open" }],
        ["integration.call", { ...selector, operation: "open", input: { id: "r1" } }],
    ]);
});

test("discovery preserves distinct owners and rejects invalid identities", async () => {
    const api = pluginIntegrations(async (method, params) => {
        assert.equal(method, "integration.discover");
        assert.deepEqual(params, { id: "milo.resource.references", version: 1 });
        return [
            { owner: "example.alpha", type: "record", session: "hidden" },
            { owner: "example.beta", type: "record" },
            { owner: "example.alpha", type: "record" },
            { owner: "bad/owner", type: "record" }, null,
        ];
    });
    const providers = await discoverResourceReferences(api);
    assert.deepEqual(providers, [{ owner: "example.alpha", type: "record" }, { owner: "example.beta", type: "record" }]);
    assert.deepEqual(providers.map(p => parseReferenceProvider(referenceProviderKey(p))), providers);
    assert.equal(parseReferenceProvider("example.alpha/bad/type"), undefined);
    const aborted = new AbortController();
    aborted.abort();
    await assert.rejects(discoverResourceReferences(api, aborted.signal), { name: "AbortError" });
});
