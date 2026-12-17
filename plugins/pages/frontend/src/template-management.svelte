<script lang="ts">
 import { onMount,onDestroy } from "svelte";
 import { Button } from "@milo-platform/ui/button";
 import { ConfirmDialog } from "@milo-platform/ui/confirm-dialog";
 import { LoadingState } from "@milo-platform/ui/loading-state";
 import { ErrorState } from "@milo-platform/ui/error-state";
 import type { CollectionClient,Collection } from "./collections";
 import type { RecordTemplate } from "./templates";
 import { translator,type Locale } from "./i18n";
 import { duplicateRecordTitle } from "./record-page-navigation";
 let {client,collectionId,locale,onChanged,onClose,onBusy}:{client:CollectionClient;collectionId:string;locale:Locale;onChanged:()=>void;onClose:()=>void;onBusy?:(value:boolean)=>void}=$props();
 let t=$derived(translator(locale));let collection=$state.raw<Collection>(),items=$state.raw<RecordTemplate[]>([]),loading=$state(true),busy=$state(false),failed=$state(false),target=$state.raw<RecordTemplate>();let confirm:ConfirmDialog;
 const request=new AbortController();let alive=true;
 $effect(()=>onBusy?.(busy));onDestroy(()=>onBusy?.(false));
 async function load(){loading=true;failed=false;try{const c=await client.get(collectionId,request.signal);if(!c)throw Error("Missing collection");const list=await client.templates.list(c,request.signal);if(alive){collection=c;items=list;}}catch{if(alive)failed=true;}finally{if(alive)loading=false;}}
 async function act(run:(collection:Collection)=>Promise<unknown>){if(!collection||busy)return false;busy=true;failed=false;try{await run(collection);onChanged();await load();return true;}catch{failed=true;return false;}finally{busy=false;}}
 async function create(){await act(async c=>{const id=await client.templates.create(c,t("templateNew"));await client.templates.open(c.id,id);});}
 onMount(()=>{void load();return()=>{alive=false;request.abort();};});
</script>
<section aria-label={t("templates")} aria-busy={loading||busy}>
 <h3>{t("templates")}</h3>
 <div class="flex flex-wrap gap-2"><Button size="sm" disabled={busy||loading||!collection} onclick={create}>{t("templateNew")}</Button><Button size="sm" variant="outline" disabled={busy} onclick={load}>{t("reload")}</Button><Button size="sm" variant="outline" disabled={busy} onclick={onClose}>{t("cancel")}</Button></div>
 {#if loading}<LoadingState message={t("loading")}/>{/if}
 {#if failed}<ErrorState message={t("templateFailed")}/>{/if}
 {#if !loading&&!items.length}<p>{t("templateNone")}</p>{/if}
 {#each items as item (item.id)}
  <div class="flex flex-wrap items-center gap-2 py-2">
   <Button size="sm" variant="ghost" disabled={busy} onclick={()=>act(()=>client.templates.open(collectionId,item.id))}>{item.icon} {item.title}</Button>
   {#if item.default}<span>{t("templateDefault")}</span>{/if}
   <Button size="xs" variant="outline" disabled={busy||loading} onclick={()=>act(c=>client.templates.duplicate(c,item,duplicateRecordTitle(item.title,t("recordDuplicateSuffix"))))}>{t("recordDuplicate")}</Button>
   <Button size="xs" variant="outline" disabled={busy||loading} onclick={()=>act(c=>client.templates.setDefault(c,item.default?undefined:item))}>{t(item.default?"templateClearDefault":"templateSetDefault")}</Button>
   <Button size="xs" variant="outline" disabled={busy||loading} onclick={(e:MouseEvent & {currentTarget:HTMLElement})=>{target=item;confirm.show(e.currentTarget);}}>{t("remove")}</Button>
   {#if item.diagnostics.length}<p role="alert">{t("templateStale")}</p>{/if}
  </div>
 {/each}
</section>
<ConfirmDialog bind:this={confirm} title={t("remove")} description={t("confirmRemove")} confirmLabel={t("remove")} cancelLabel={t("cancel")} errorMessage={t("templateFailed")} destructive confirm={async()=>{if(target&&!await act(c=>client.templates.remove(c,target!)))throw Error("Template deletion failed");}}/>
