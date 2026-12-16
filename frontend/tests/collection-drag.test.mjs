import assert from "node:assert/strict";
import test from "node:test";
import { createCollectionDrag, dropPlacement } from "../../pkgs/view/src/collections/board/drag.ts";

function event(y = 0) {
    return {
        clientY: y,
        currentTarget: { getBoundingClientRect: () => ({ top: 10, height: 20 }) },
        dataTransfer: { effectAllowed: "", dropEffect: "", setData() {} },
        prevented: false,
        stopped: false,
        preventDefault() { this.prevented = true; },
        stopPropagation() { this.stopped = true; },
    };
}

test("collection drag accepts only its own active session", () => {
    const source = createCollectionDrag();
    const unrelated = createCollectionDrag();
    const start = event();
    const moved = [];
    source.start(start, "a", true);
    assert.equal(start.dataTransfer.effectAllowed, "move");
    unrelated.drop(event(), true, item => moved.push(item));
    source.drop(event(), false, item => moved.push(item));
    assert.deepEqual(moved, []);
    const target = event();
    source.over(target, true);
    assert.equal(target.dataTransfer.dropEffect, "move");
    assert.equal(target.prevented, true);
    assert.equal(target.stopped, true);
    source.drop(target, true, item => moved.push(item));
    source.drop(event(), true, item => moved.push(item));
    assert.deepEqual(moved, ["a"]);
    source.start(event(), "b", true);
    source.end();
    source.drop(event(), true, item => moved.push(item));
    assert.deepEqual(moved, ["a"]);
});

test("drop placement splits the target row at its midpoint", () => {
    assert.equal(dropPlacement(event(19)), "before");
    assert.equal(dropPlacement(event(20)), "after");
});
