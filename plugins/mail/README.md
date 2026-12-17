# Mail plugin

Mail uses plugin-private storage and a shared Go backend for Linux and Android. [Migration plan](../../docs/stages/plugins/mail.md)

From the repository root:

    task mail:verify
    task mail:package

In a Milo Linux build with resource editor support, open **Plugins** in the Activity Bar, install the
absolute path to `plugins/mail/dist/package`, review the permissions
and activate Mail. Select Mail in the activity bar and open a folder from the account tree. The Primary Sidebar header refreshes local accounts and expanded folders without recreating the view. Account-level sync remains a separate action.
Use **Create demo mailbox** to insert a reserved synthetic account with two
folders and three local messages. Activation never seeds data automatically.
The demo action is idempotent and does not send anything.

The isolated UI uses portable Svelte components with Milo semantic tokens, inspired by the [shadcn-svelte Mail example](https://tw3.shadcn-svelte.com/examples/mail). It supports bounded folder and message pages, plaintext reading, refresh, search, unread filtering and empty/error states. The Comfortable density shows a short plaintext preview; Compact keeps the sender, subject and date. The filter is applied before pagination in SQLite, and previews are limited to 120 characters without fetching each message separately. The reader shows local initials and sender details when present in stored data. Desktop message tabs use the message subject. The reader can select sender or message text for normal system copying without granting clipboard permissions to the isolated iframe. Folder tabs display the loaded folder name (localized for known roles). Message selection is
available in separate Workbench tabs on Linux and full-screen resources on
Android. Use the Android App Bar Back control to return to the mailbox.

The standalone command uses stdin/stdout JSON-RPC and the same `backend.Handler()`
as the trusted Android arm64 bundle. On Android, activate Mail via **Settings →
Plugins**, select Mail and open its editor. `task mail:android-check`
cross-compiles the Go backend for Android arm64.

## Set up an IMAP account

1. Open **Settings → Mail → Accounts** and select **Add account**. Enter the email address, IMAP server, TLS port and password. The username defaults to the email address and the TLS port defaults to 993.
2. Select **Save account**. Linux uses the unlocked default collection of the desktop Secret Service. Android uses Wails encrypted storage backed by Android Keystore.
3. Select **Sync account**. Mail discovers selectable IMAP folders and initially reads the latest 50 INBOX messages over verified implicit TLS, then incrementally discovers new UIDs. Use **Cancel sync** to interrupt it or **Change password** to replace the saved password.

Mail caches bounded plaintext previews and read/starred flags locally. Sync is automatic while the credential-enabled Mail plugin is active, with manual actions taking priority. The background worker checks for due work every five seconds, refreshes INBOX roughly once per minute and other folders once per five minutes when capacity permits, and resumes unfinished checkpoints. Transient sync and IDLE failures use capped exponential backoff with jitter; folder failures do not block other folders. Authentication rejection or TLS certificate verification failure pauses automatic account connections until a successful manual sync, changed settings/password, or reactivation. The existing status response exposes per-account sync health; SMTP and other mutation commands are never retried automatically. After initial sync, up to eight configured accounts use dedicated read-only IMAP IDLE connections for INBOX changes when supported; polling remains available for other accounts and servers. Account sync discovers folders and refreshes INBOX; open another folder and select Sync folder. First sync fetches the latest 50 messages. Later syncs discover up to 250 new UIDs per run, persist the next UID checkpoint and retain previously downloaded messages; the background worker continues if more arrivals remain. Flags and remote deletions are reconciled by UID. Once forward discovery catches up, later syncs inspect up to 100 historical UIDs (skipping cached bodies) and save a reverse checkpoint; the background worker continues until history is complete. First sync remains limited to the newest 50. Opening an unread message schedules an automatic read update after any active operation. The reader and message list support marking read/unread and starring, and the list supports selecting up to 20 cached messages in one folder for a bulk read-state change. All/Unread/Starred filters run in SQLite before pagination. Folder counts are counts of **cached unread messages**, not the entire remote folder. Remote flag writes use verified implicit TLS, UIDVALIDITY and UID-scoped IMAP STORE followed by FETCH confirmation; local state changes only after confirmation. The demo works without credentials. Flag operations are activation-owned jobs, serialized with account changes and sync. Offline flag writes are not queued. If the server changes flags but confirmation fails, resynchronize to reconcile the cache. The initial public-release schema includes starred flags, partial indexes, folder metadata and a chronological message index. Pre-release databases are not migrated. SMTP, OAuth, STARTTLS and attachment handling are future work. [11.2 verification](../../docs/stages/plugins/mail.md#112-second-increment--workbench-account-setup-and-manual-sync)

The mobile composition uses the Core shadcn-svelte Button and a touch-oriented layout. It reads messages through the active owner session and Workbench call boundary.

## Localization

Mail uses `locale/en.json` and `locale/ru.json` for desktop, Android and manifest metadata. The independent package bundles those translations into its HTML and includes the JSON files for Milo. Android embeds the same dictionaries with the bundled manifest. The active application language is available immediately and live changes preserve the open mailbox, message, and account form. Standard folders show translated labels when Mail knows their roles. Message content, sender names, addresses and custom folder names remain as supplied. [Plugin localization](../../docs/PLUGINS.md#localizing-a-plugin)

## Installation diagnostics

The package task prints the absolute installation directory after verifying
the manifest, locale dictionaries, isolated HTML and executable. Select that directory, not `plugins/mail`,
`plugins/mail/dist` or the frontend build directory. If installing fails,
run `task --dir plugins/mail verify-package` to check the assembled files
without rebuilding. If the backend lacks execute permissions, rebuild on a
Linux filesystem that supports Unix modes. Reinstallation requires deactivating
and uninstalling the old package first; its private data is retained.

## Folders and unified inbox

The account catalog is obtained via IMAP LIST (up to 200 selectable folders). SPECIAL-USE attributes identify Sent, Archive, Trash, Drafts and Junk when supplied by the server; other names are displayed verbatim. Folder identities are stable and each cached mailbox has its own UIDVALIDITY. A successful account sync reconciles its complete catalog, removing cached folders no longer present. Connection identity changes invalidate previous folder caches on successful account sync. Unified Inbox merges cached INBOX rows across accounts, shows the source address and orders by receipt time, UID and row ID. Individual folders order by descending UID, independent of the local insertion order. It is not a real IMAP mailbox; single-message operations target the original folder, while cross-account bulk selection is intentionally disabled. If a cursor row was deleted or its mailbox identity reset, refresh the list to restart pagination.

The reader offers a same-account destination picker. Selecting Trash or Archive is a move, not permanent deletion. Remote moves require native UID MOVE; no COPY/STORE/EXPUNGE fallback is permitted. After confirmation the source row is removed, and the destination is loaded by explicit folder synchronization. If the result is uncertain, synchronize both folders before retrying. Local demo moves require no network. Full server history, hierarchical folder grouping, offline mutation queues, permanent deletion and cross-account moves are not implemented.


## Composer, drafts and SMTP

Open Settings → Mail → Accounts → Outgoing mail (SMTP) for a real account.
Set the SMTP host, port, username, encryption mode (implicit TLS or STARTTLS)
and password. The SMTP password is stored under a separate opaque key in the
existing platform credential store, never in SQLite. Configuration does not
test connectivity or send a message.

Use New message in Mail, or Reply / Forward from a cached message. The shared
plain-text composer supports To, Cc, Bcc, subject and body. A draft is stored
locally after edits settle (450 ms), or by Save draft. Draft versions prevent
silent overwrites from multiple editor instances. Wait for the saved indicator
before closing or moving a tab. Desktop dirty resource editors use the Workbench
close confirmation and stay mounted in their group until autosave succeeds;
the Android composer also reports dirty state. This is not a guarantee against
process termination or relocating a dirty editor between groups.

The draft list includes local sent history. Only explicit Send starts SMTP.
Submission requires verified TLS and PLAIN authentication. To/Cc/Bcc are used
for the SMTP envelope; Bcc is omitted from the MIME headers. The backend checks
the saved draft version and records sending before the network operation.
A positive final DATA acknowledgement records sent. A failure before DATA
returns to draft; loss of confirmation during/after DATA records uncertain.
A process restart turns interrupted sending records into uncertain. No
automatic retries or duplicate-send recovery is attempted. A sent message
means accepted by the submission server, not guaranteed final delivery.

The initial schema includes SMTP settings and versioned drafts. Sent history is local only:
IMAP APPEND to Sent and server-side drafts are not implemented. Reply uses
the cached From address, and Forward quotes cached plaintext; original
To/Cc, Reply-To and message threading headers are not yet stored. Reply all,
HTML, attachments, OAuth2 and other SMTP authentication methods remain future
work. The current action transport is bounded to 16 arguments of 512 UTF-8 bytes
each: drafts have at most 5,000 bytes of body and 512 bytes per header field,
with the combined serialized JSON constrained by that transport. Longer
quoted messages are rejected rather than silently truncated.

Message content and attachments can be loaded explicitly from the shared reader. Hydration reads up to 1 MiB of the raw message and retains the existing bounded text/HTML projection. Attachments are retrieved by verified UID and MIME section, not filename; limits are 12 MiB encoded and 8 MiB decoded per file. A private 64 MiB cache evicts oldest entries. Native desktop file export uses the existing FileSource contract, and Android uses document export or sharing where supported. The first 32 downloadable parts are shown. External HTML resources remain blocked.

Embedded CID images are resolved against the same message's MIME parts. The shared reader uses only explicit attachment preparation and local static PNG previews, with a maximum of four distinct images and eight placements. PNG, JPEG and GIF first-frame previews are supported; WebP/BMP remain downloadable. External images, sender-supplied data URLs and SVG remain blocked.

Conversation navigation in the shared reader uses exact MIME threading headers across cached folders of the same account. Existing MIME rows are indexed at migration; subsequent hydration and sync update the index. Missing ancestors can connect replies, and expunged messages disappear. Pages contain 20 messages; oversized connected components are explicitly marked partial. Messages without MIME metadata stay individual until hydrated. Folder lists retain existing message-based navigation.

Mail search indexes cached subject, sender, visible recipient and attachment descriptors, and plaintext body through SQLite FTS5. Search terms are literal Unicode word prefixes, not raw FTS syntax. Search results are ranked by BM25, with folder/unified inbox and existing unread/favorite filters. The Workbench Mail search provider returns canonical references and navigation actions across cached folders; the resource picker remains metadata-only. Raw HTML, attachment bytes and credentials are not indexed. HTML-only messages without a stored plaintext projection are not body-searchable until that projection is populated.

Remote folder management is available in the shared folder picker for synchronized accounts. Use the server hierarchy separator in full names. Ordinary leaf folders can be renamed, subscribed/unsubscribed or deleted when empty; INBOX, SPECIAL-USE and parent folders are protected from rename/delete. Deletion requires exact confirmation and a fresh zero-message STATUS, but IMAP cannot make that check atomic with DELETE. Confirmed renames retain the folder ID and keep cached message IDs only when UIDVALIDITY agrees. Mutations are never automatically repeated; uncertain outcomes require catalog reconciliation.

SMTP submission requires verified TLS or STARTTLS and chooses an advertised PLAIN or LOGIN mechanism. Each attempt claims the draft and stores a unique Message-ID before network work. The final SMTP DATA reply and draft state are committed together; explicit rejection permits a manual retry, while ambiguous outcomes and interrupted attempts remain locked. SMTP acceptance does not prove recipient delivery. Server-created Sent copies are discovered by ordinary IMAP sync; no automatic APPEND is performed.

Reply and Reply All use cached structured From/Reply-To/To/Cc headers; Bcc is never copied. Older cached messages require explicit content hydration before replying. Forward creates a draft without recipients or automatic attachments. Replies retain validated In-Reply-To and References, and all response drafts stay bound to the source account. Quoted text is bounded and partial quotes or omitted attachments are identified in the composer.

Outgoing attachments use owner-local staged uploads validated by the SDK ResourceFileImportRequest contract (4 KiB blocks, 1 MiB/file, 4 MiB total, 8 files). A completed attachment increments the draft version, incomplete stages block sending and can be discarded. The shared composer offers a file input and explicit copying of cached original attachments in forward drafts. SMTP generates multipart/mixed with quoted-printable text, RFC 2231 filenames and wrapped base64 attachments; advertised server SIZE limits are checked before MAIL FROM. No direct Drive picker or unlimited streaming submission yet.

OAuth foundations: the shared Go SDK provides PKCE and token exchange/refresh primitives. IMAP and SMTP support explicit XOAUTH2 transport selection without password fallback and with verified TLS. Account linking, provider client registration, browser callbacks and secret-backed refresh coordination are not yet wired to the settings UI; existing accounts continue to use passwords.

### Desktop OAuth (Google and Microsoft)

Configure a registered desktop/public OAuth client in the environment of the Milo Mail backend before launch. Google: `MILO_MAIL_GOOGLE_CLIENT_ID` and optional installed-app `MILO_MAIL_GOOGLE_CLIENT_SECRET`. Microsoft: `MILO_MAIL_MICROSOFT_CLIENT_ID`; register the public client with a loopback redirect for `http://127.0.0.1/oauth/callback` (ephemeral port). Google needs a desktop client with the Gmail full-mail scope; Microsoft needs delegated IMAP and SMTP permissions and offline_access. Provider or tenant policies may require admin consent, verification, and enabling SMTP AUTH. No registration credentials ship with Milo.

On Linux desktop, open Mail settings, add an account, enter the mailbox address and select the configured provider. The system browser opens with PKCE and a single-use loopback callback. Milo verifies the IMAP login before saving a new account. Existing OAuth accounts have a reconnect action; password accounts are not automatically converted. Android linking requires a separate native callback. A link attempt reserves the foreground mail job for up to five minutes and can be cancelled. Tokens and registration values are stored exclusively through the existing CredentialStore; SQLite holds provider and opaque credential key. Refresh is serialized within the active store and rotated tokens are persisted before use. Fixed IMAP/SMTP endpoints are enforced; OAuth account connection fields cannot be edited into arbitrary hosts. A persistence failure blocks further use of that credential until reconnect during the activation. Reconnect is local credential replacement, not provider-side revocation.

OAuth refresh recovery (SQLite v13): a non-secret refresh_pending flag is committed before the token request. The flag is cleared only after the rotated token is safely persisted or an explicit HTTP 429 is received. On process interruption, ambiguous response, token rejection or credential write failure, reconnect is required; the previous refresh token is not automatically replayed. Reconnecting replaces the credential key and clears the marker. This deliberately favors safe recovery over unattended retries after uncertain token exchanges.
An HTTP 429 sets a one-minute per-credential cooldown shared by IMAP, IDLE and SMTP within the active store. Settings exposes the persisted reconnect-required marker without returning token metadata.

Account discovery is explicitly initiated from IMAP account creation or SMTP settings. It prefers the fixed Google/Microsoft profiles, then the HTTPS Thunderbird ISPDB domain entry, then DNS SRV (_imaps, _submissions, _submission). Only the domain leaves the application during discovery. XML is bounded and matched to the requested domain; redirects, plaintext transports, unsupported authentication and IMAP STARTTLS are not accepted. The result is a suggestion, not a verified login: users must explicitly apply and review settings before saving. OAuth-only suggestions do not populate password forms. No arbitrary provider HTTP probes, Microsoft Autodiscover, MX-based guessing or automatic credential submission are performed.

M08a: shared reader participant projection from cached From, Reply-To, To and Cc (bounded to 16 role/address pairs, no Bcc). Explicit contact lookup and creation use the existing Contacts integration; ambiguous matches require an explicit contact selection revalidated against the address. Composer recipient pickers support To, Cc and Bcc. Header addresses are not proof of identity; no automatic persistent graph relations or duplicate address book.
