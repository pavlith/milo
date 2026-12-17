<script lang="ts">
    import type { connect, ActiveResource, ResourceIcon, Surface as Pluginsurface } from "@milo-platform/plugin-ui";
    import Surface from "@milo-platform/plugin-ui/ui/surface.svelte";
    import Composer from "../../shared/composer.svelte";
    import Accounts from "../../accounts.svelte";
    import { composerId, inboxId, mailClient, messageId, type Folder, type Locale, type MailClient, type Message as MailMessage } from "../../shared/client";
    import { folderLabel, translator } from "../../shared/i18n";
    import { folderIcon } from "../../shared/folder-icon";
    import Inspector from "./inspector.svelte";
    import Sidebar from "./sidebar.svelte";
    import { activeMailboxSelection } from "../../shared/sidebar-selection";
    import StatusBar from "./status-bar.svelte";
    import { LoadingState } from "@milo-platform/ui/loading-state";
    import { ErrorState } from "@milo-platform/ui/error-state";
    import { Button } from "@milo-platform/ui/button";
    import Inbox from "../../shared/inbox.svelte";
    import Message from "../../shared/message.svelte";

    let client = $state.raw<MailClient>();
    let surface = $state.raw<Pluginsurface>();
    let resources = $state.raw<readonly ActiveResource[]>([]);
    let setResourceDirty = $state.raw<((value: boolean) => void) | undefined>();
    let setResourceTitle: ((title: { en: string; ru?: string }, icon?: ResourceIcon) => void) | undefined;
    let folder = $state.raw<Folder | null>();
    let folderFailed = $state(false);

    async function readFolder() {
        const id = surface?.resource;
        folderFailed = false;
        try {
            folder = id && client ? await client.folder(id) : null;
            if (folder) {
                // Keep both translations so changing the host locale also updates inactive tabs.
                const label = (language: Locale) =>
                    folderLabel(translator(language), folder!).replace(/[\u0000-\u001f\u007f]/g, " ").trim().slice(0, 160) ||
                    translator(language)("folder");
                setResourceTitle?.({ en: label("en"), ru: label("ru") }, folderIcon(folder));
            }
        } catch {
            folderFailed = true;
        }
    }

    function titleMessage(message: MailMessage) {
        const subject = message.Subject.replace(/[\u0000-\u001f\u007f]/g, " ").trim().slice(0, 160);
        setResourceTitle?.({ en: subject || translator("en")("noSubject"), ru: subject || translator("ru")("noSubject") }, "file");
    }

    function initialize(bridge: Awaited<ReturnType<typeof connect>>) {
        bridge.onResources((value) => { resources = value; });
        setResourceTitle = bridge.setResourceTitle;
        setResourceDirty = bridge.setResourceDirty;
        surface = bridge.surface;
        client = mailClient(bridge, (source, resource, options, signal) => bridge.saveFile(source, resource, options, signal));
        if (surface.kind === "editor" && surface.id === inboxId) void readFolder();
    }
</script>

<Surface onConnected={initialize}>
    {#snippet children(bridge, locale)}
        {@const t = translator(locale)}
        {#if client && surface}
            {#if surface.id === "pavlith.mail.inspector"}
                <Inspector {bridge} {client} {locale} active={resources[0]} />
            {:else if surface.kind === "view"}
                {@const selection = activeMailboxSelection(resources, inboxId, messageId, composerId)}
                <Sidebar {client} {locale} onRefresh={bridge.onRefresh} onDataChanged={bridge.onDataChanged} initialState={bridge.surfaceState} saveState={bridge.setSurfaceState}
                    activeFolder={selection.folder} activeDraft={selection.draft} />
            {:else if surface.kind === "settings"}
                <Accounts {client} {locale} section={surface.section} />
            {:else if surface.kind === "statusItem"}
                <StatusBar {client} {locale} {bridge} />
            {:else if surface.id === composerId && surface.resource}
                <Composer {client} {locale} id={surface.resource} onDirty={setResourceDirty}
                    onDelivery={(ok, key) => {
                        bridge.dataChanged();
                        void bridge.notify({ severity: ok ? "success" : "error", title: t(key), titleMessage: { key } }).catch(() => {});
                    }} onTitle={(subject) => setResourceTitle?.({en:subject || translator("en")("compose"),ru:subject || translator("ru")("compose")},"mail")} />
            {:else if surface.id === messageId}
                <Message {client} {locale} resource={surface.resource} onLoaded={titleMessage} onDataChanged={bridge.dataChanged} />
            {:else if folder}
                <Inbox {client} {locale} {folder} onDataChanged={bridge.dataChanged} selectedMessage={resources.find(({ id }) => id === messageId)?.resource} />
            {:else if folderFailed || folder === null}
                <div class="mail-ui milo-form mail-chrome mail-stack">
                    <ErrorState class="mail-error" message={t(folderFailed ? "foldersFailed" : "folderMissing")}>
                        {#snippet retry()}<Button variant="outline" onclick={readFolder}>{t("retry")}</Button>{/snippet}
                    </ErrorState>
                </div>
            {:else}
                <LoadingState class="mail-ui milo-form mail-chrome mail-muted" message={t("loading")} />
            {/if}
        {/if}
    {/snippet}
    {#snippet failed()}<ErrorState class="mail-ui milo-form mail-chrome mail-error" message={translator("en")("connectFailed")} />{/snippet}
    {#snippet loading()}<LoadingState class="mail-ui milo-form mail-chrome mail-muted" message={translator("en")("loading")} />{/snippet}
</Surface>
