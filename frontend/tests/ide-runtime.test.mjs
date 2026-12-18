import assert from "node:assert/strict";
import test from "node:test";
import { createRequire } from "node:module";
import { EditorManager, EditorRegistry, ActionRegistry, ContributionRegistry, createWorkbenchRuntime } from "@milo-platform/workbench";

// Resolve the dependency from its consuming adapter, as an external host does.
const require = createRequire(import.meta.resolve("@milo-platform/workbench"));
const ide = await import(require.resolve("@pavlith/ide/runtime"));

test("Milo uses the IDE registry graph and editor lifecycle without duplicate implementations", async () => {
    for (const [name, implementation] of Object.entries({ EditorManager, EditorRegistry, ActionRegistry, ContributionRegistry, createWorkbenchRuntime })) {
        assert.strictEqual(implementation, ide[name], name);
    }
    const one = ide.createWorkbenchRuntime({ context: () => ({}), report: () => {} });
    const two = ide.createWorkbenchRuntime({ context: () => ({}), report: () => {} });
    assert.notStrictEqual(one.manager, two.manager);
    assert.notStrictEqual(one.contributions, two.contributions);
    await one.lifetime.dispose();
    assert.equal(one.lifetime.signal.aborted, true);
    assert.equal(two.lifetime.signal.aborted, false);
    await two.lifetime.dispose();
});
