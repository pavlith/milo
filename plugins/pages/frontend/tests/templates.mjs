import assert from "node:assert/strict";
import test from "node:test";
import { templateRoute,parseTemplateRoute,templateClient,localTemplateBlock } from "../src/templates.ts";
import { sendTransfer } from "../src/transfer.ts";
const collection={id:"a".repeat(32),revision:4},template={id:"b".repeat(32),revision:2};
function payload(action){return JSON.parse(Object.keys(action.args).sort((a,b)=>Number(a.slice(1))-Number(b.slice(1))).map(k=>action.args[k]).join(""));}
test("template routes separate collection and template identities",()=>{
 assert.deepEqual(parseTemplateRoute(templateRoute(collection.id,template.id)),{collectionId:collection.id,templateId:template.id});
 for(const value of [template.id,`record:${template.id}`,`template:${template.id}`,`template:${collection.id}:${template.id}:extra`])assert.equal(parseTemplateRoute(value),undefined);
});
test("template settings use chunked, revision-pinned transport beyond the action budget",async()=>{
 const actions=[];const transport={invoke:async action=>{actions.push(action);return true;},query:async()=>null};
 const value={...template,title:" Template ",description:"",icon:"",cover:"",wide:false,small:false,position:0,cells:Array.from({length:12},(_,i)=>({propertyId:String(i),value:"Я".repeat(2048)})),links:[]};
 await templateClient(transport).save(collection,value);
 const begin=payload(actions[0]);assert.equal(begin.title,"Template");assert.equal(begin.templateMetadata,true);assert.equal(begin.templateCollection,collection.id);assert.equal(begin.collectionRevision,4);assert.equal(begin.id,template.id);assert.equal(begin.revision,2);
 const chunks=actions.filter(a=>a.id.endsWith("write-chunk")).map(payload);assert.ok(chunks.length>2);
 const bytes=Buffer.concat(chunks.map(part=>Buffer.from(part.data,"base64")));assert.equal(bytes.length,begin.size);assert.deepEqual(JSON.parse(bytes).cells,value.cells);assert.equal(actions.at(-1).id,"pavlith.document.write-commit");
});
test("failed or aborted transfers cancel staging without committing",async()=>{
 const calls=[];
 await assert.rejects(sendTransfer(async(name)=>{calls.push(name);if(name==="write-chunk")throw Error("failure");},{id:template.id},new TextEncoder().encode("body")));
 assert.deepEqual(calls,["write-begin","write-chunk","write-cancel"]);
 const controller=new AbortController();controller.abort();calls.length=0;
 await assert.rejects(sendTransfer(async(name)=>{calls.push(name);},{},new Uint8Array([1]),controller.signal));assert.deepEqual(calls,[]);
});
test("template creation and default selection preserve collection and template CAS",async()=>{
 const actions=[];const client=templateClient({invoke:async action=>{actions.push(action);return true;},query:async()=>[]});
 await client.setDefault(collection,template);assert.deepEqual(payload(actions.at(-1)),{...collection,templateId:template.id,templateRevision:2});
 await client.setDefault(collection);assert.deepEqual(payload(actions.at(-1)),{...collection,templateId:"",templateRevision:0});
 await client.fromRecord(collection,{id:"c".repeat(32),revision:3},5,"Snapshot");const request=payload(actions.at(-1));assert.equal(request.recordRevision,3);assert.equal(request.documentRevision,5);assert.notEqual(request.templateId,request.recordId);
 await client.open(collection.id,template.id);assert.equal(actions.at(-1).id,"pavlith.document.template-open");assert.equal(actions.at(-1).args.resource,templateRoute(collection.id,template.id));
});

import {documentClient} from "../src/client.ts";
import { defaultRecordViewAnchor, recordViewAnchor, recordViewID } from "../src/record-page-navigation.ts";

test("saved view travels as an anchor in each record placement and dialog handoff", async () => {
    const record = "c".repeat(32), view = "d".repeat(32);
    const actions = [], integrations = [];
    const transport = {
        invoke: async action => { actions.push(action); return true; },
        query: async (id, args) => ({ id, args }),
        integrations: { available: async () => true, open: async (...args) => { integrations.push(args); return true; } },
    };
    const client = documentClient(transport);
    const anchor = recordViewAnchor(view);
    for (const [placement, operation] of [["full", "open"], ["beside", "record-page-beside"], ["center", "record-page-center"]]) {
        await client.openRecordPage(record, placement, view);
        assert.deepEqual(actions.at(-1), {
            id: "pavlith.document." + operation, args: { resource: "record:" + record, anchor },
        });
    }
    await client.openRecordPage(record);
    assert.equal(actions.at(-1).args.anchor, defaultRecordViewAnchor);
    assert.equal(recordViewID(anchor), view);
    assert.equal(recordViewID(defaultRecordViewAnchor), undefined);
    assert.equal(recordViewID(anchor + ":extra"), undefined);
    await assert.rejects(client.openRecordPage(record, "full", "invalid"));
    await documentClient(transport, true).openRecordPage(record, "full", view);
    assert.deepEqual(integrations[0][2], { id: record, context: { owner: "pavlith.document", type: "view", id: view } });
    assert.deepEqual((await client.pageContext("e".repeat(32), undefined, view)).args, { id: "e".repeat(32), viewId: view });
});
test("template editor scopes body writes and recovery without ordinary page actions",async()=>{
 const queries=[],actions=[];
 const content={version:1,content:{type:"doc",content:[{type:"paragraph"}]}};
 const bytes=Buffer.from(JSON.stringify(content));
 const transport={
  query:async(id,input)=>{
   queries.push({id,input});
   if(id.endsWith("collection-get"))return collection;
   if(id.endsWith("template-read-header"))return {...template,title:"Template",created:1,updated:1,size:bytes.length};
   if(id.endsWith("template-read-chunk"))return {...template,offset:input.offset,size:bytes.length,data:bytes.toString("base64")};
   if(id.endsWith("draft-header"))return null;
   throw Error("Unexpected query "+id);
  },
  invoke:async action=>{actions.push(action);return true;},
 };
 const client=documentClient(transport,false,{collectionId:collection.id,templateId:template.id});
 const read=await client.read(template.id);assert.deepEqual(read.content,content);
 assert.equal(await client.recoverDraft(template.id),null);assert.equal(queries.at(-1).input.id,"template:"+template.id);
 await client.checkpoint(template,"",content,"");let begin=payload(actions.find(a=>a.id.endsWith("write-begin")));assert.equal(begin.id,"template:"+template.id);assert.equal(begin.recovery,true);
 actions.length=0;await client.save(template,"Template",content);begin=payload(actions[0]);assert.equal(begin.id,template.id);assert.equal(begin.templateCollection,collection.id);assert.equal(begin.collectionRevision,4);
 actions.length=0;await assert.rejects(client.save({id:"c".repeat(32),revision:0},"Page",content));assert.ok(actions.every(a=>a.id.endsWith("write-cancel")));
 await assert.rejects(client.remove(template));await assert.rejects(client.duplicatePage(template,"Copy"));assert.ok(actions.every(a=>a.id.endsWith("write-cancel")));
 await client.open(template.id);assert.equal(actions.at(-1).id,"pavlith.document.template-open");
});

test("isolated template block references resolve locally without claiming public resources",()=>{
 const id="d".repeat(32),content={version:1,content:{type:"doc",content:[{type:"paragraph",attrs:{blockId:id}}]}};
 assert.equal(localTemplateBlock(content,`milo://pavlith.document/block/${id}`),id);
 for(const uri of [`milo://pavlith.document/record/${id}`,`milo://pavlith.other/block/${id}`,`milo://pavlith.document/block/${"e".repeat(32)}`,"invalid"])
  assert.equal(localTemplateBlock(content,uri),undefined);
});
