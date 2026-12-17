<script lang="ts">
 import {onDestroy} from "svelte";
 import { Button } from "@milo-platform/ui/button";
 import { DropdownMenu,DropdownMenuTrigger,DropdownMenuContent,DropdownMenuItem } from "@milo-platform/ui/dropdown-menu";
 import type { CollectionClient } from "./collections";
 import type { Ref } from "./client";
 import type { RecordTemplate } from "./templates";
 import { translator,type Locale } from "./i18n";
 let {client,collection,locale,disabled=false,onChoose,onManage,onChanged,onBusy}:{client:CollectionClient;collection:Ref;locale:Locale;disabled?:boolean;onChoose:(template?:Pick<RecordTemplate,"id"|"revision">)=>void;onManage:()=>void;onChanged:()=>void;onBusy:(value:boolean)=>void}=$props();
 let t=$derived(translator(locale));let items=$state.raw<RecordTemplate[]>([]),loading=$state(false),failed=$state(false);
 let creating=$state(false),createFailed=$state(false);
 let scope:AbortController|undefined;
 onDestroy(()=>scope?.abort());
 async function load(open:boolean){if(!open){scope?.abort();return;}scope?.abort();const req=new AbortController();scope=req;loading=true;failed=false;items=[];try{const values=await client.templates.list(collection,req.signal);if(!req.signal.aborted)items=values;}catch{if(!req.signal.aborted)failed=true;}finally{if(!req.signal.aborted)loading=false;}}
 async function create() {
    if (disabled || creating) return;
    const ref = collection;
    creating = true;
    createFailed = false;
    onBusy(true);
    try {
        const id = await client.templates.create(ref, t("templateNew"));
        onChanged();
        await client.templates.open(ref.id, id);
    } catch { createFailed = true; }
    finally { creating = false; onBusy(false); }
 }
</script>
<div class="flex items-center gap-1">
 <Button size="sm" {disabled} onclick={()=>onChoose()}>{t("recordNew")}</Button>
 <DropdownMenu onOpenChange={(open)=>void load(open)}>
  <DropdownMenuTrigger>{#snippet child({props})}<Button {...props} size="sm" variant="outline" {disabled} aria-label={t("templates")}>▾</Button>{/snippet}</DropdownMenuTrigger>
  <DropdownMenuContent align="start">
   <DropdownMenuItem {disabled} onSelect={()=>onChoose({id:"",revision:0})}>{t("templateEmpty")}</DropdownMenuItem>
   {#if loading}<DropdownMenuItem disabled>{t("loading")}</DropdownMenuItem>
   {:else if failed}<DropdownMenuItem disabled>{t("templateFailed")}</DropdownMenuItem>
   {:else if !items.length}<DropdownMenuItem disabled>{t("templateNone")}</DropdownMenuItem>
   {:else}{#each items as item (item.id)}<DropdownMenuItem disabled={disabled||!!item.diagnostics.length} onSelect={()=>onChoose(item)}>{item.icon} {item.title}{item.default?" · "+t("templateDefault"):""}</DropdownMenuItem>{/each}{/if}
   <DropdownMenuItem disabled={disabled || creating} onSelect={() => void create()}>{t("templateNew")}</DropdownMenuItem>
   <DropdownMenuItem {disabled} onSelect={onManage}>{t("templateManage")}</DropdownMenuItem>
  </DropdownMenuContent>
 </DropdownMenu>
</div>
{#if createFailed}<p role="alert">{t("templateFailed")}</p>{/if}
