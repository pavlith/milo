<script lang="ts">
    import { onMount } from "svelte";
    import { NavigationItem,PrimarySidebar,SidebarMenu,SidebarFeedback } from "@milo-platform/ui/sidebar/navigation";
    import { translator,type Locale } from "../../shared/i18n";
    import type {Calendar,CalendarClient} from "../../shared/client";
    let {client,locale,onDataChanged,onRefresh}:{client:CalendarClient;locale:Locale;onDataChanged:(fn:()=>void)=>()=>void;onRefresh:(fn:()=>void)=>()=>void}=$props();
    let t=$derived(translator(locale));
    let calendars=$state.raw<Calendar[]>([]);
    let loading=$state(true),failed=$state(false),selected=$state("all");
    let controller:AbortController|undefined;
    async function load(){
        controller?.abort();const req=new AbortController();controller=req;
        loading=true;failed=false;
        try{const values=await client.calendars(req.signal);if(!req.signal.aborted)calendars=values;}
        catch{if(!req.signal.aborted)failed=true;}
        finally{if(!req.signal.aborted)loading=false;}
    }
    async function browse(id:string){try{await client.open(id);selected=id;}catch{failed=true;}}
    onMount(()=>{void load();const a=onDataChanged(load),b=onRefresh(load);return()=>{controller?.abort();a();b();};});
</script>
<PrimarySidebar standalone aria-label={t("calendar")}>
    <SidebarMenu>
        <li><NavigationItem label={t("all")} selected={selected==="all"} onclick={()=>browse("all")}/></li>
        {#each calendars as c (c.id)}
            <li><NavigationItem label={c.name} selected={selected===c.id} onclick={()=>browse(c.id)}>
                {#snippet icon()}<span class="calendar-dot" style:background={c.color}></span>{/snippet}
            </NavigationItem></li>
        {/each}
    </SidebarMenu>
    {#if loading}<SidebarFeedback state="loading" message={t("loading")}/>
    {:else if failed}<SidebarFeedback state="error" message={t("failed")} retry={load} retryLabel={t("retry")}/>
    {:else if !calendars.length}<SidebarFeedback state="empty" message={t("emptyCalendars")}/>{/if}
</PrimarySidebar>
