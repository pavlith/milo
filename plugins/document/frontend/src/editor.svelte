<script lang="ts">
    import { onMount, untrack } from "svelte";
    import { Button } from "@milo-platform/ui/button";
    import { Input } from "@milo-platform/ui/input";
    import { Toolbar } from "@milo-platform/ui/toolbar";
    import { ConfirmDialog } from "@milo-platform/ui/confirm-dialog";
    import { TextEditor } from "@milo-platform/editor/rich-text";
    import { checkedContent } from "@milo-platform/editor/schema";
    import { emptyDocument, serializeDocument, type RichDocument } from "@milo-platform/editor/document";
    import { documentResource, type DocumentClient, type Ref } from "./client";
    import { assignBlockIDs, hasUnassignedBlocks, validBlockID } from "@milo-platform/editor/blocks";
    import { resourceID } from "@milo-platform/plugin-ui/workspace";
    import { translator, type Locale } from "./i18n";

    let { client, locale, resource, onDirty, onTitle, onChanged, onClose }: {
        client: DocumentClient; locale: Locale; resource: string;
        onDirty: (value: boolean) => void; onTitle: (value: {en: string; ru: string}) => void;
        onChanged: () => void; onClose: () => Promise<boolean>;
    } = $props();
    let t = $derived(translator(locale));
    let labels = $derived({
        editor: t("editor"), toolbar: t("toolbar"), bold: t("bold"), italic: t("italic"), heading: t("heading"),
        bullets: t("bullets"), ordered: t("ordered"), quote: t("quote"), code: t("code"), table: t("table"),
        addRow: t("addRow"), deleteTable: t("deleteTable"), undo: t("undo"), redo: t("redo"), invalid: t("invalid"),
        reference: t("reference"), referenceAddress: t("referenceAddress"), referenceLabel: t("referenceLabel"),
        insertReference: t("insertReference"), paragraph: t("paragraph"), heading1: t("heading1"), heading2: t("heading2"),
        heading3: t("heading3"), slashMenu: t("slashMenu"), slashEmpty: t("slashEmpty"), cancel: t("cancel"),
    });
    let ref = $state.raw<Ref>();
    let title = $state("");
    let content = $state.raw<RichDocument>(emptyDocument());
    let original = $state("");
    let loading = $state(true);
    let busy = $state(false);
    let blocked = $state(false);
    let status = $state<"missing" | "failed" | "unsupported" | "saveFailed" | "deleteFailed" | "saved">();
    let scope: AbortController | undefined;
    let alive = true;
    let persisted = false;
    let confirmDelete: ConfirmDialog;
    let confirmReload: ConfirmDialog;
    let textEditor: ReturnType<typeof TextEditor> | undefined = $state();
    let blockAddress = $state("");
    let blockMissing = $state(false);
    function jumpToBlock() {
        const id = blockAddress.trim().replace(/^milo:\/\/pavlith\.document\/block\//, "");
        blockMissing = !validBlockID(id) || !textEditor?.focusBlock(id);
    }
    let dirty = $derived(!!ref && (ref.revision === 0 || JSON.stringify([title, content]) !== original));
    let canSave = $derived(dirty || hasUnassignedBlocks(content));
    let validTitle = $derived(!!title.trim() && new TextEncoder().encode(title.trim()).length <= 220 && !/\p{Cc}/u.test(title));
    $effect(() => onDirty(dirty || busy));

    function assign(next: Ref, name: string, body: RichDocument) {
        ref = next;
        title = name;
        content = body;
        original = JSON.stringify([name, body]);
        const label = Array.from(name).slice(0, 120).join("");
        onTitle({ en: label, ru: label });
    }
    async function load() {
        scope?.abort();
        const request = new AbortController();
        scope = request;
        loading = true;
        status = undefined;
        blocked = false;
        try {
            const target = documentResource(resource);
            if (!target) { ref = undefined; status = "missing"; return; }
            const stored = await client.read(target.id, request.signal);
            if (!alive || request.signal.aborted) return;
            if (stored) {
                persisted = true;
                try {
                    const normalized = checkedContent(stored.content) as RichDocument["content"];
                    assign({ id: stored.id, revision: stored.revision }, stored.title, {version: 1, content: normalized});
                } catch { ref = undefined; status = "unsupported"; }
            } else if (target.fresh && !persisted) {
                assign({ id: target.id, revision: 0 }, t("untitled"), emptyDocument());
            } else { ref = undefined; status = "missing"; }
        } catch { if (alive && !request.signal.aborted) { ref = undefined; status = "failed"; } }
        finally { if (scope === request && alive) loading = false; }
    }

    async function save() {
        if (!ref || busy || blocked || !canSave || !validTitle) return;
        const expected = ref;
        const name = title.trim();
        let body: RichDocument;
        try {
            const identified = assignBlockIDs(content, resourceID);
            body = {version: 1, content: checkedContent(identified) as RichDocument["content"]};
            serializeDocument(body);
        }
        catch { status = "unsupported"; return; }
        busy = true;
        status = undefined;
        const request = new AbortController();
        scope = request;
        try {
            await client.save(expected, name, body, request.signal);
            if (!alive || request.signal.aborted) return;
            persisted = true;
            assign({ id: expected.id, revision: expected.revision + 1 }, name, body);
            status = "saved";
            onChanged();
        } catch {
            if (alive && !request.signal.aborted) { status = "saveFailed"; blocked = true; }
        } finally { if (alive) busy = false; }
    }
    async function remove() {
        if (!ref || ref.revision < 1 || busy || blocked) return;
        busy = true;
        try {
            await client.remove(ref);
            if (!alive) return;
            ref = undefined;
            busy = false;
            onDirty(false);
            onChanged();
            if (!await onClose()) status = "missing";
        } catch { if (alive) { status = "deleteFailed"; blocked = true; } }
        finally { if (alive) busy = false; }
    }
    onMount(() => {
        void untrack(load);
        return () => { alive = false; scope?.abort(); };
    });
</script>

<div class="document-page">
    {#if loading}<p role="status">{t("loading")}</p>
    {:else if ref}
        <Toolbar aria-label={t("title")}>
            <Button size="sm" disabled={busy || blocked || !canSave || !validTitle} onclick={save}>{t("save")}</Button>
            <Button size="sm" variant="outline" disabled={busy} onclick={(event: MouseEvent & { currentTarget: HTMLElement }) => confirmReload.show(event.currentTarget)}>{t("reload")}</Button>
            {#if ref.revision > 0}
                <Button size="sm" variant="outline" disabled={busy || blocked} onclick={(event: MouseEvent & { currentTarget: HTMLElement }) => confirmDelete.show(event.currentTarget)}>{t("remove")}</Button>
            {/if}
            <span role="status">{busy ? t("saving") : dirty ? t("unsaved") : t("saved")}</span>
        </Toolbar>
        <label>{t("documentTitle")}<Input bind:value={title} disabled={busy} maxlength={220} /></label>
        <p class="address">{t("address")}: milo://pavlith.document/document/{ref.id}</p>
        {#if ref.revision > 0}
            <label>{t("blockAddress")}<Input bind:value={blockAddress} disabled={busy} maxlength={96} /></label>
            <Button size="sm" variant="outline" disabled={busy || !blockAddress.trim()} onclick={jumpToBlock}>{t("jumpToBlock")}</Button>
            {#if blockMissing}<p role="alert">{t("blockMissing")}</p>{/if}
        {/if}
        <TextEditor bind:this={textEditor} bind:content editable={!busy} {labels} />
    {:else if status === "failed"}
        <Button size="sm" onclick={load}>{t("retry")}</Button>
    {/if}
    {#if status && status !== "saved"}<p role="alert">{t(status)}</p>{/if}
    <ConfirmDialog bind:this={confirmDelete} title={t("remove")} description={t("deleteConfirm")}
        confirmLabel={t("remove")} cancelLabel={t("cancel")} errorMessage={t("deleteFailed")} destructive confirm={remove} />
    <ConfirmDialog bind:this={confirmReload} title={t("reload")} description={t("reloadConfirm")}
        confirmLabel={t("reload")} cancelLabel={t("cancel")} errorMessage={t("failed")} confirm={load} />
</div>

<style>
    .document-page { display: grid; align-content: start; gap: var(--milo-space-3); padding: var(--milo-space-4); min-width: 0; height: 100%; overflow: auto; }
    label { display: grid; gap: var(--milo-space-1); }
    .address { overflow-wrap: anywhere; color: var(--muted-foreground); }
    [role="alert"] { color: var(--destructive); }
</style>
