<script lang="ts">
    import type { PluginBridge } from "@milo-platform/plugin-ui";
    import Surface from "@milo-platform/plugin-ui/ui/surface.svelte";
    import Composer from "../../shared/composer.svelte";
    import Accounts from "../../accounts.svelte";
    import { composerId, inboxId, mailClient, owner, settingsId, messageId, type Folder, type Locale, type MailClient, type Message as MailMessage } from "../../shared/client";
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
    let folder = $state.raw<Folder | null>();
    let folderFailed = $state(false);

    let folderRequest: AbortController | undefined;

    async function readFolder(bridge: PluginBridge, client: MailClient) {
        folderRequest?.abort();
        const current = new AbortController();
        folderRequest = current;
        const id = bridge.surface.resource;
        folderFailed = false;
        try {
            const loaded = id ? await client.folder(id, current.signal) : null;
            if (current.signal.aborted) return;
            folder = loaded;
            if (loaded) {
                // Keep both translations so changing the host locale also updates inactive tabs.
                const label = (language: Locale) =>
                    folderLabel(translator(language), loaded).replace(/[\u0000-\u001f\u007f]/g, " ").trim().slice(0, 160) ||
                    translator(language)("folder");
                bridge.setResourceTitle({ en: label("en"), ru: label("ru") }, folderIcon(loaded));
            }
        } catch {
            if (!current.signal.aborted) folderFailed = true;
        }
    }

    function titleMessage(bridge: PluginBridge, message: MailMessage) {
        const subject = message.Subject.replace(/[\u0000-\u001f\u007f]/g, " ").trim().slice(0, 160);
        bridge.setResourceTitle({ en: subject || translator("en")("noSubject"), ru: subject || translator("ru")("noSubject") }, "file");
    }

    function initialize(bridge: PluginBridge) {
        client = mailClient(bridge, bridge.saveFile);
        if (bridge.surface.kind === "editor" && bridge.surface.id === inboxId) {
            void readFolder(bridge, client);
            return () => folderRequest?.abort();
        }
    }
</script>

<Surface onConnected={initialize} feedback={{ loading: translator("en")("loading"), failed: translator("en")("connectFailed"), class: "mail-ui milo-form mail-chrome" }}>
    {#snippet children(bridge, locale, context)}
        {@const t = translator(locale)}
        {@const { surface } = context}
        {#if client}
            {#if surface.kind === "view" && surface.id === owner + ".inspector"}
                <Inspector {bridge} {client} {locale} active={context.resources[0]} />
            {:else if surface.kind === "view" && surface.id === owner + ".sidebar"}
                {@const selection = activeMailboxSelection(context.resources, inboxId, messageId, composerId)}
                <Sidebar {client} {locale} onRefresh={bridge.onRefresh} onDataChanged={bridge.onVisibleDataChanged} initialState={bridge.surfaceState} saveState={bridge.setSurfaceState}
                    activeFolder={selection.folder} activeDraft={selection.draft} />
            {:else if surface.kind === "settings" && surface.id === settingsId}
                <Accounts onStatus={bridge.setDialogStatus} {client} {locale} section={surface.section} />
            {:else if surface.kind === "statusItem" && surface.id === owner + ".status"}
                <StatusBar {client} {locale} {bridge} />
            {:else if surface.kind === "editor" && surface.id === composerId && surface.resource}
                <Composer {client} {locale} id={surface.resource} onDirty={bridge.setResourceDirty}
                    onDelivery={(ok, key) => {
                        bridge.dataChanged();
                        void bridge.notify({ severity: ok ? "success" : "error", title: t(key), titleMessage: { key } }).catch(() => {});
                    }} onTitle={(subject) => bridge.setResourceTitle({en:subject || translator("en")("compose"),ru:subject || translator("ru")("compose")},"mail")} />
            {:else if surface.kind === "editor" && surface.id === messageId}
                <Message {client} {locale} resource={surface.resource} onLoaded={(message) => titleMessage(bridge, message)} onDataChanged={bridge.dataChanged} />
            {:else if surface.kind === "editor" && surface.id === inboxId}
                {#if folder}
                    <Inbox {client} {locale} {folder} onDataChanged={bridge.dataChanged} selectedMessage={context.resources.find(({ id }) => id === messageId)?.resource} />
                {:else if folderFailed || folder === null}
                    <div class="mail-ui milo-form mail-chrome mail-stack">
                        <ErrorState class="mail-error" message={t(folderFailed ? "foldersFailed" : "folderMissing")}>
                            {#snippet retry()}<Button variant="outline" onclick={() => readFolder(bridge, client!)}>{t("retry")}</Button>{/snippet}
                        </ErrorState>
                    </div>
                {:else}
                    <LoadingState class="mail-ui milo-form mail-chrome mail-muted" message={t("loading")} />
                {/if}
            {/if}
        {/if}
    {/snippet}
</Surface>
