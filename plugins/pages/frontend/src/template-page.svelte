<script lang="ts">
 import { onMount,untrack } from "svelte";
 import Editor from "./editor.svelte";
 import TemplateSettings from "./template-settings.svelte";
 import { Button } from "@milo-platform/ui/button";
 import { Toolbar } from "@milo-platform/ui/toolbar";
 import { LoadingState } from "@milo-platform/ui/loading-state";
 import { ErrorState } from "@milo-platform/ui/error-state";
 import type { connect } from "@milo-platform/plugin-ui";
 import { documentClient,owner } from "./client";
 import { collectionClient,type Collection,type CollectionRelation } from "./collections";
 import { templateClient,parseTemplateRoute,type RecordTemplate } from "./templates";
 import { translator,type Locale } from "./i18n";
 let { bridge,locale,resource }:{bridge:Awaited<ReturnType<typeof connect>>;locale:Locale;resource:string}=$props();
 const route=untrack(()=>parseTemplateRoute(resource));
 const collections=untrack(()=>collectionClient(bridge)),templates=untrack(()=>templateClient(bridge));
 const documents=untrack(()=>documentClient(bridge,false,route));
 let t=$derived(translator(locale));
 let collection=$state.raw<Collection>();let template=$state.raw<RecordTemplate>();let relations=$state.raw<CollectionRelation[]>([]);
 let loading=$state(true),failed=$state(false),busy=$state(false),settings=$state(false),dirty=$state(false),saving=$state(false),version=$state(0);
 const request=new AbortController();let alive=true;
 async function load(){
  loading=true;failed=false;
  try {
   if (!route) throw Error("Invalid template route");
   const c=await collections.get(route.collectionId,request.signal);if(!c)throw Error("Missing collection");
   const value=await templates.get(c,route.templateId,request.signal);if(!value&&!await documents.recoverDraft(route.templateId,request.signal))throw Error("Missing template");
   const links=await collections.relations(c,request.signal);
   if(alive){collection=c;template=value??undefined;relations=links;}
  }catch{if(alive)failed=true;}finally{if(alive)loading=false;}
 }
 async function edit(){if(dirty||saving||busy||loading)return;await load();if(!failed&&template){settings=true;bridge.setResourceDirty(true);}}
 async function save(value:RecordTemplate){
  if(!collection||busy)return;busy=true;failed=false;
  try{await templates.save(collection,value);settings=false;bridge.setResourceDirty(false);version++;bridge.dataChanged();await load();}
  catch{failed=true;}finally{busy=false;}
 }
 onMount(()=>{void load();return()=>{alive=false;request.abort();};});
</script>
<Toolbar aria-label={t("templates")}>
 <strong>{t("templateEditing")}</strong>
 <Button size="sm" variant="outline" disabled={!route||loading||dirty||saving||busy||settings} onclick={()=>{if(route)void collections.open(route.collectionId).catch(()=>{failed=true;});}}>{collection?.title??t("collectionOpen")}</Button>
 <Button size="sm" variant="outline" disabled={loading||!template||dirty||saving||busy||settings} onclick={edit}>{t("templateDefaults")}</Button>
</Toolbar>
{#if template?.diagnostics.length}<p role="alert">{t("templateStale")}</p>{/if}
{#if loading}<LoadingState message={t("loading")}/>{/if}
{#if failed}<ErrorState message={t("templateFailed")}/>{#if !settings}<Button disabled={busy||loading} onclick={()=>void load()}>{t("reload")}</Button>{/if}{/if}
{#if settings&&template&&collection}
 <TemplateSettings value={template} {collection} {relations} client={collections} {documents} {locale} {busy} onSave={(value)=>void save(value)} onCancel={()=>{settings=false;bridge.setResourceDirty(false);if(failed)void load();}}/>
{:else if !loading&&!failed&&route}
 {#key version}<Editor client={documents} {collections} {locale} resource={route.templateId} templateMode
 onResourceAnchor={bridge.onResourceAnchor} onDirty={(value,active=false)=>{dirty=value;saving=active;bridge.setResourceDirty(value||active);}}
 onTitle={bridge.setResourceTitle} onChanged={bridge.dataChanged} onDataChanged={bridge.onDataChanged} onCanonicalize={async()=>true}
 onClose={()=>bridge.closeResource(owner+".template-editor",resource)}/>{/key}
{/if}
