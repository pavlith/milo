import assert from "node:assert/strict";
import test from "node:test";
import { planSurfaceEvictions } from "../../pkgs/ide/src/runtime/shared/surface-cache.ts";
const surface = (id, lastUsedAt, extra = {}) => ({ id, lastUsedAt, active: false, recreatable: true, ...extra });
const policy = { maxInactiveSurfaces: 2, idleTimeoutMs: 100 };
test("LRU evicts oldest inactive recreatable surface first", () => {
    assert.deepEqual(planSurfaceEvictions([surface("b", 50), surface("a", 40), surface("c", 60)], 80, policy), ["a"]);
});
test("persistent views do not force eviction of a recently used recreatable view", () => {
    const persistent = Array.from({ length: 8 }, (_, id) => surface(String(id), 0, { recreatable: false }));
    assert.deepEqual(planSurfaceEvictions([...persistent, surface("contacts", 79)], 80, policy), []);
});
test("idle expiration never evicts active or protected surfaces", () => {
    assert.deepEqual(planSurfaceEvictions([surface("a", 0, { active: true }), surface("b", 0, { protected: true }), surface("c", 0, { recreatable: false }), surface("d", 0)], 100, policy), ["d"]);
});
test("ties are deterministic and invalid policies fail closed", () => {
    assert.deepEqual(planSurfaceEvictions([surface("b", 0), surface("a", 0)], 100, policy), ["a", "b"]);
    assert.deepEqual(planSurfaceEvictions([surface("a", 0)], 100, { ...policy, maxInactiveSurfaces: -1 }), []);
});
