import assert from "node:assert/strict";
import test from "node:test";
import { navigationReveal } from "../src/navigation-state.ts";

test("restored active pages preserve collapsed sections and branches",()=>{
 const selection=navigationReveal("saved",true);
 assert.equal(selection("saved"),false);
 assert.equal(selection("saved"),false);
 assert.equal(selection("new"),true);
 assert.equal(selection("new"),false);
});
test("fresh sidebars reveal navigation and a different restored resource reveals its path",()=>{
 assert.equal(navigationReveal(undefined,false)("page"),true);
 assert.equal(navigationReveal("old",true)("different"),true);
});
