import assert from "node:assert/strict";
import test from "node:test";
import {pluginViewPreferences} from "../src/lib/modules/plugins/view-preferences.ts";

test("view state survives activation restart and merges independent views",()=>{
 const data=new Map();const storage={getItem:k=>data.get(k),setItem:(k,v)=>data.set(k,v),removeItem:k=>data.delete(k)};
 const first=pluginViewPreferences(storage,"pages"),second=pluginViewPreferences(storage,"pages");
 first.set("pages.sidebar",'{"expanded":["x"],"trayHeight":300}');second.set("pages.inspector","selection");
 const restarted=pluginViewPreferences(storage,"pages");
 assert.equal(restarted.get("pages.sidebar"),'{"expanded":["x"],"trayHeight":300}');assert.equal(restarted.get("pages.inspector"),"selection");
 assert.equal(pluginViewPreferences(storage,"drive").get("pages.sidebar"),undefined);
});
test("view state rejects foreign and oversized writes and tolerates unavailable profile storage",()=>{
 const data=new Map();const storage={getItem:k=>data.get(k),setItem:(k,v)=>data.set(k,v)};
 const views=pluginViewPreferences(storage,"pages");views.set("foreign.sidebar","secret");views.set("pages.sidebar","x".repeat(2049));assert.equal(data.size,0);
 const failed=pluginViewPreferences({getItem:()=>{throw Error("unavailable");},setItem:()=>assert.fail("unsafe write")},"pages");failed.set("pages.sidebar","retained");assert.equal(failed.get("pages.sidebar"),"retained");
});
