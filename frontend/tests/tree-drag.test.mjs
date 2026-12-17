import assert from "node:assert/strict";
import test from "node:test";
import {
    createTreeDragController,
    readTreeDrag,
    treeDragType,
    treeDropZone,
    writeTreeDrag,
} from "../../pkgs/view/src/collections/tree/drag-controller.ts";

test("tree zones have stable before, inside and after boundaries", () => {
    assert.equal(treeDropZone(101, 100, 28), "before");
    assert.equal(treeDropZone(114, 100, 28), "inside");
    assert.equal(treeDropZone(127, 100, 28), "after");
    assert.equal(treeDropZone(100, 100, 0), "before");
});
test("tree drag payloads stay owner-scoped and reject oversized or malformed data", () => {
    const values = new Map();
    const data = { setData: (k, v) => values.set(k, v), getData: (k) => values.get(k) ?? "" };
    writeTreeDrag(data, "pages", { id: "a".repeat(32), revision: 2, kind: "page" });
    assert.equal(data.effectAllowed, "move");
    assert.deepEqual(readTreeDrag(data, "pages"), { id: "a".repeat(32), revision: 2, kind: "page" });
    assert.equal(readTreeDrag(data, "drive"), undefined);
    for (const value of [
        "bad",
        "x".repeat(1025),
        JSON.stringify({ scope: "pages", item: { id: "x", revision: -1 } }),
    ]) {
        values.set(treeDragType, value);
        assert.equal(readTreeDrag(data, "pages"), undefined);
    }
});
test("tree gesture scrolling and delayed expansion are cancelled with the gesture", async () => {
    const controller = createTreeDragController();
    const viewport = { scrollTop: 100, getBoundingClientRect: () => ({ top: 0, bottom: 400 }) };
    controller.scroll(viewport, 5);
    assert.ok(viewport.scrollTop < 100);
    controller.scroll(viewport, 399);
    assert.ok(viewport.scrollTop > 88);
    let opened = 0;
    controller.hover("first", () => opened++);
    controller.hover("second", () => (opened += 2));
    controller.cancel();
    await new Promise((resolve) => setTimeout(resolve, 700));
    assert.equal(opened, 0);
    controller.hover("third", () => opened++);
    await new Promise((resolve) => setTimeout(resolve, 700));
    assert.equal(opened, 1);
    controller.cancel();
});
