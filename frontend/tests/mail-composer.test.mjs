import assert from "node:assert/strict";
import test from "node:test";
import { blankDraft, draftArgs, mailClient } from "../../extensions/mail/shared/client.ts";

test("draft arguments preserve Unicode and obey the existing action bounds", () => {
    const draft = {...blankDraft("draft","account"), subject:"Привет", body:"я🙂".repeat(700)};
    const args = draftArgs(draft);
    assert.ok(Object.keys(args).length <= 16);
    for(const value of Object.values(args)) assert.ok(new TextEncoder().encode(value).length <= 512);
    assert.deepEqual(JSON.parse(Object.values(args).join("")),draft);
    assert.throws(()=>draftArgs({...draft,body:"я".repeat(2501)}));
    assert.throws(()=>draftArgs({...draft,subject:"я".repeat(257)}));
});

test("send references saved draft version, not arbitrary SMTP data", async () => {
    const actions=[];
    const client=mailClient({query:async()=>null,invoke:async(ref)=>{actions.push(ref);return true;},openSettings:async()=>true});
    const draft={...blankDraft("draft","account"),subject:"Subject",body:"Body"};
    await client.saveDraft(draft);
    assert.equal(actions[0].id,"pavlith.mail.draft-save");
    assert.deepEqual(JSON.parse(Object.values(actions[0].args).join("")),draft);
    const job=await client.start("send",{id:"draft",version:"1"});
    assert.deepEqual(actions[1],{id:"pavlith.mail.draft-send",args:{id:"draft",version:"1",job}});
});
