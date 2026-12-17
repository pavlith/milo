import { ownedClient, resourceID, type OwnedTransport } from "@milo-platform/plugin-ui/workspace";
import type { Ref,Summary } from "./client";
import { owner } from "./identity.ts";
import { sendTransfer } from "./transfer.ts";
import {parseResourceRef} from "@milo-platform/plugin-ui/resource";
import {blockIDs} from "@milo-platform/editor/blocks";
import type {RichDocument} from "@milo-platform/editor/document";
import type { CellChange } from "./cell-values";
export type TemplateLinks = { relationId: string; targetIds: string[] };
export type RecordTemplate = Summary & { collectionId: string; description: string; icon: string; cover: string; wide: boolean; small: boolean; position: number; default: boolean; cells: CellChange[]; links: TemplateLinks[]; diagnostics: string[] };
export function templateRoute(collection: string, template: string) { return `template:${collection}:${template}`; }
export function parseTemplateRoute(value: string) {
 const match=/^template:([a-f0-9]{32}):([a-f0-9]{32})$/.exec(value);
 return match ? {collectionId:match[1],templateId:match[2]} : undefined;
}
export function templateClient(transport: OwnedTransport) {
 const {query,mutate,open}=ownedClient(owner,transport);
 const ref=(collection:Ref,template:Ref)=>({...collection,templateId:template.id,templateRevision:template.revision});
 return {
  list:(collection:Ref,signal?:AbortSignal)=>query<RecordTemplate[]>("template-list",collection,signal),
  get:(collection:Ref,id:string,signal?:AbortSignal)=>query<RecordTemplate|null>("template-get",{...collection,templateId:id},signal),
  save:async(collection:Ref,template:RecordTemplate)=>{
   const settings={...ref(collection,template),title:template.title.trim(),description:template.description,icon:template.icon,cover:template.cover,wide:template.wide,small:template.small,position:template.position,cells:template.cells,links:template.links};
   await sendTransfer(mutate,{id:template.id,revision:template.revision,title:template.title.trim(),templateCollection:collection.id,collectionRevision:collection.revision,templateMetadata:true},new TextEncoder().encode(JSON.stringify(settings)));
  },
  async create(collection:Ref,title:string) { const id=resourceID();await mutate("template-save",{...collection,templateId:id,templateRevision:0,title,cells:[],links:[]});return id; },
  duplicate:async(collection:Ref,template:Ref,title:string)=>{const id=resourceID();await mutate("template-duplicate",{...ref(collection,template),newTemplateId:id,title});return id;},
  remove:(collection:Ref,template:Ref)=>mutate("template-delete",ref(collection,template)),
  setDefault:(collection:Ref,template?:Ref)=>mutate("template-default",template?ref(collection,template):{...collection,templateId:"",templateRevision:0}),
  async fromRecord(collection:Ref,record:Ref,documentRevision:number,title:string){const id=resourceID();await mutate("template-from-record",{...collection,recordId:record.id,recordRevision:record.revision,documentRevision,title,templateId:id});return id;},
  open:(collection:string,id:string)=>open("template-open",templateRoute(collection,id)),
 };
}
export type TemplateClient=ReturnType<typeof templateClient>;

// Isolated template blocks navigate in the current editor, never via Knowledge.
export function localTemplateBlock(content:RichDocument,uri:string){
 const ref=parseResourceRef(uri);
 return ref?.owner===owner&&ref.type==="block"&&blockIDs(content).has(ref.id)?ref.id:undefined;
}
