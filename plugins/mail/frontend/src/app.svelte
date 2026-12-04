<script lang="ts">
    import { colorTokens, connect, type ActiveResource, type ResourceIcon, type Surface } from "@milo-platform/extension-ui";
    import { onMount } from "svelte";
    import Composer from "../../shared/composer.svelte";
    import Accounts from "../../accounts.svelte";
    import { composerId, inboxId, mailClient, messageId, type Folder, type Locale, type MailClient, type Message as MailMessage } from "../../shared/client";
    import { folderLabel, translator } from "../../shared/i18n";
    import { folderIcon } from "../../shared/folder-icon";
    import Sidebar from "./sidebar.svelte";
    import { activeMailboxFolder } from "../../shared/sidebar-selection";
    import StatusBar from "./status-bar.svelte";
    import Button from "../../../../sdk/typescript/ui/button.svelte";
    import Inbox from "../../shared/inbox.svelte";
    import Message from "../../shared/message.svelte";

    let client = $state.raw<MailClient>();
    let surface = $state.raw<Surface>();
    let resources = $state.raw<readonly ActiveResource[]>([]);
    let subscribeRefresh = $state.raw<(listener: () => void) => () => void>();
    let setResourceDirty = $state.raw<((value: boolean) => void) | undefined>();
    let setResourceTitle: ((title: { en: string; ru?: string }, icon?: ResourceIcon) => void) | undefined;
    let locale = $state<Locale>("en");
    let failed = $state(false);
    let folder = $state.raw<Folder | null>();
    let folderFailed = $state(false);
    let t = $derived(translator(locale));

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

    onMount(() => {
        let alive = true;
        let close: (() => void) | undefined;
        void connect()
            .then((bridge) => {
                if (!alive) {
                    bridge.close();
                    return;
                }
                close = bridge.close;
                bridge.onLocale((language) => { document.documentElement.lang = locale = language; });
                bridge.onAppearance(({ theme, colors }) => {
                    const root = document.documentElement;
                    root.classList.toggle("dark", theme === "dark");
                    for (const token of colorTokens) {
                        const value = colors[token];
                        if (value) root.style.setProperty("--" + token, value);
                        else root.style.removeProperty("--" + token);
                    }
                });
                bridge.onResources((value) => (resources = value));
                subscribeRefresh = bridge.onRefresh;
                setResourceTitle = bridge.setResourceTitle;
                setResourceDirty = bridge.setResourceDirty;
                surface = bridge.surface;
                client = mailClient(bridge);
                if (surface.kind === "editor" && surface.id === inboxId) void readFolder();
            })
            .catch(() => {
                if (alive) failed = true;
            });
        return () => {
            alive = false;
            close?.();
        };
    });
</script>

{#if client && surface}
    {#if surface.kind === "view"}
        <Sidebar {client} {locale} {subscribeRefresh} activeFolder={activeMailboxFolder(resources, inboxId, messageId)} />
    {:else if surface.kind === "settings"}
        <Accounts {client} {locale} section={surface.section} />
    {:else if surface.kind === "statusItem"}
        <StatusBar {client} {locale} />
    {:else if surface.id === composerId && surface.resource}
        <Composer {client} {locale} id={surface.resource} onDirty={setResourceDirty} onTitle={(subject) => setResourceTitle?.({en:subject || translator("en")("compose"),ru:subject || translator("ru")("compose")},"mail")} />
    {:else if surface.id === messageId}
        <Message {client} {locale} resource={surface.resource} onLoaded={titleMessage} />
    {:else if folder}
        <Inbox {client} {locale} {folder} selectedMessage={resources.find(({ id }) => id === messageId)?.resource} />
    {:else if folderFailed || folder === null}
        <div class="mail-ui mail-chrome mail-stack">
            <p class="mail-error" role="alert">{t(folderFailed ? "foldersFailed" : "folderMissing")}</p>
            <div><Button onclick={readFolder}>{t("retry")}</Button></div>
        </div>
    {:else}
        <p class="mail-ui mail-chrome mail-muted" role="status">{t("loading")}</p>
    {/if}
{:else if failed}
    <p class="mail-ui mail-chrome mail-error" role="alert">{t("connectFailed")}</p>
{:else}
    <p class="mail-ui mail-chrome mail-muted" role="status">{t("loading")}</p>
{/if}
