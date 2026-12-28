<script lang="ts">
 import { untrack } from "svelte";
 import { FormFields, formErrors } from "@milo-platform/ui/form-field";
 import { Input } from "@milo-platform/ui/input";
 import { Button } from "@milo-platform/ui/button";
 import RelationPicker from "./relation-picker.svelte";
 import { recordCellValue } from "./collection-mutations";
 import type { Collection, CollectionClient, CollectionRelation } from "./collections";
 import { ResourcePicker } from "@milo-platform/view/resources";
 import {referenceProviderKey,parseReferenceProvider,type ReferenceProviderKey} from "@milo-platform/plugin-ui/integrations";
 import {validTreeTitle,type DocumentClient} from "./client";
 import type { RecordTemplate } from "./templates";
 import { translator, type Locale } from "./i18n";
 let { value, collection, relations, client, documents, locale, busy, onSave, onCancel }:{value:RecordTemplate;collection:Collection;relations:CollectionRelation[];client:CollectionClient;documents:DocumentClient;locale:Locale;busy:boolean;onSave:(value:RecordTemplate)=>void;onCancel:()=>void}=$props();
 let t=$derived(translator(locale));
 let draft=$state(untrack(()=>$state.snapshot(value)));
 let inputs=$state<Record<string,string>>(untrack(()=>Object.fromEntries(value.cells.map(c=>[c.propertyId,c.value==null?"":String(c.value)]))));
 let selected=$state<Record<string,boolean>>(untrack(()=>Object.fromEntries(value.cells.map(c=>[c.propertyId,!value.diagnostics.includes("property:"+c.propertyId)]))));
 let fields=$derived([
  {id:"title", name:t("title"), defaultValue:"", required:true, max:220, validate:(v:string)=>validTreeTitle(v)?undefined:t("invalid")},
  {id:"description", name:t("templateDescription"), defaultValue:"", max:2048},
  {id:"icon", name:t("pageIcon"), defaultValue:"", max:32},
 ] as const);
 let values=$derived({title:draft.title,description:draft.description,icon:draft.icon});
 let errors=$derived(formErrors<string>(fields,values,locale));
 let invalid=$state(false);
 function save(){
  invalid=false;
  if(Object.values(errors).some(Boolean)||!Number.isSafeInteger(draft.position)||draft.position<0||draft.position>1000000){invalid=true;return;}
  try { const cells=collection.properties.filter(p=>selected[p.id]).map(p=>({propertyId:p.id,value:recordCellValue(p,inputs[p.id]??"")}));onSave({...draft,cells}); }
  catch {invalid=true;}
 }
 function links(relationId:string,ids:string[]){draft.links=[...draft.links.filter(l=>l.relationId!==relationId),{relationId,targetIds:ids}];}

 async function discover(signal:AbortSignal){return (await documents.referenceProviders(signal)).map(provider=>({value:referenceProviderKey(provider),...provider.presentation}));}
 async function find(provider:ReferenceProviderKey,search:string,_cursor:string,signal:AbortSignal){const value=parseReferenceProvider(provider);if(!value)throw Error("Invalid provider");return {items:(await documents.findReferences(value,search,signal)).map(item=>({id:item.uri,label:item.label})),next:""};}
</script>
<form onsubmit={(e)=>{e.preventDefault();save();}}>
 <FormFields {fields} {values} errors={invalid?errors:undefined} disabled={busy}>
  {#snippet children(field,control)}
   <Input {...control} bind:value={draft[field.id]} maxlength={field.max}/>
  {/snippet}
 </FormFields>
 <label>{t("templateOrder")}<Input type="number" min="0" max="1000000" bind:value={draft.position} disabled={busy}/></label>
 <fieldset disabled={busy}>
  <legend>{t("templateDefaults")}</legend>
  {#each collection.properties as property (property.id)}
   <label><input type="checkbox" bind:checked={selected[property.id]}/>{property.name}</label>
   {#if selected[property.id]}
    {#if property.kind==="checkbox"}<select aria-label={property.name} bind:value={inputs[property.id]}><option value="true">{t("yes")}</option><option value="false">{t("no")}</option></select>
    {:else if property.kind==="text"}<textarea aria-label={property.name} bind:value={inputs[property.id]} maxlength={2048}></textarea>
    {:else if property.kind==="reference"}<Input aria-label={property.name} bind:value={inputs[property.id]}/>
     <ResourcePicker discover={discover} load={find} {locale} labels={{type:t("pickType"),search:t("resourceSearch"),find:t("find"),loading:t("resourceLoading"),failed:t("referenceFailed"),empty:t("noReferences"),noProviders:t("noResourceProviders"),retry:t("retry"),cancel:t("cancel")}} disabled={busy} onPick={({item})=>{inputs[property.id]=item.id;}} onCancel={()=>{selected[property.id]=false;}}/>
    {:else}<Input aria-label={property.name} type={property.kind==="date"?"date":"text"} bind:value={inputs[property.id]}/>{/if}
   {/if}
  {/each}
  {#each draft.links.filter(link=>!relations.some(r=>r.id===link.relationId)) as link (link.relationId)}
   <p role="alert">{t("templateStale")}: {link.relationId}</p><Button type="button" variant="outline" onclick={()=>{draft.links=draft.links.filter(value=>value.relationId!==link.relationId);}}>{t("clear")}</Button>
  {/each}
  {#each relations as relation (relation.id)}
   <p>{relation.name}</p>
   <RelationPicker {client} {locale} target={relation.targetCollectionId} single={relation.cardinality==="one"} selected={draft.links.find(l=>l.relationId===relation.id)?.targetIds??[]} disabled={busy} onChange={(ids)=>links(relation.id,ids)}/>
  {/each}
 </fieldset>
 {#if value.diagnostics.length}<p role="alert">{t("templateStale")}: {value.diagnostics.join(", ")}</p>{/if}
 {#if invalid}<p role="alert">{t("invalid")}</p>{/if}
 <Button type="submit" disabled={busy}>{t("save")}</Button>
 <Button type="button" variant="outline" disabled={busy} onclick={onCancel}>{t("cancel")}</Button>
</form>
