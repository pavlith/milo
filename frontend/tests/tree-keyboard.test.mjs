import assert from "node:assert/strict";
import test from "node:test";
import {treeKeyboard} from "../../pkgs/view/src/collections/tree/keyboard.ts";

test("tree arrows disclose branches, return to parents and consume collapse keys",()=>{
 let focused="",handler;
 const branch={id:"branch",hidden:true,contains:row=>row.id==="child"};
 class Button{
  constructor(id,controls,parent){this.id=id;this.dataset={treeNode:controls};this.parentBranch=parent;this.disabled=false;}
  matches(){return true;}getClientRects(){return this.id==="child"&&branch.hidden?[]:[{}];}
  getAttribute(){return this.dataset.treeNode;}closest(){return this.parentBranch;}
  focus(){focused=this.id;}
 }
 const parent=new Button("parent","branch"),child=new Button("child","leaf",branch),other=new Button("other","other");
 parent.parentElement={querySelector:()=>({click:()=>{branch.hidden=!branch.hidden;}})};
 child.parentElement={querySelector:()=>null};other.parentElement={querySelector:()=>null};
 const oldButton=globalThis.HTMLButtonElement,oldDocument=globalThis.document;
 globalThis.HTMLButtonElement=Button;globalThis.document={getElementById:id=>id==="branch"?branch:null};
 const root={addEventListener:(_name,fn)=>handler=fn,removeEventListener:()=>handler=undefined,querySelector:()=>branch,querySelectorAll:selector=>selector === "[data-tree-branch]" ? [branch] : [parent,child,other]};
 const action=treeKeyboard(root);
 const key=(target,key)=>{const event={target,key,defaultPrevented:false,preventDefault(){this.defaultPrevented=true;}};handler(event);return event;};
 try{
  assert.ok(key(parent,"ArrowRight").defaultPrevented);assert.equal(branch.hidden,false);
  key(parent,"ArrowRight");assert.equal(focused,"child");
  key(child,"ArrowLeft");assert.equal(focused,"parent");
  assert.ok(key(parent,"ArrowLeft").defaultPrevented);assert.equal(branch.hidden,true);
  key(parent,"ArrowDown");assert.equal(focused,"other");
  key(other,"Home");assert.equal(focused,"parent");
  key(parent,"End");assert.equal(focused,"other");
 }finally{action.destroy();globalThis.HTMLButtonElement=oldButton;globalThis.document=oldDocument;}
});
