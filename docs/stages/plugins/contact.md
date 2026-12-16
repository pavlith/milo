# Stage A · Huly architecture and Contacts

The Huly reference was reviewed at [a1dd19d](https://github.com/hcengineering/platform/tree/a1dd19d4f7699e8b8d9e0dbeb610c7884b6255bc). The audit covered [UI, theme, panel and presentation](https://github.com/hcengineering/platform/tree/a1dd19d4f7699e8b8d9e0dbeb610c7884b6255bc/packages), [view and Workbench plugins](https://github.com/hcengineering/platform/tree/a1dd19d4f7699e8b8d9e0dbeb610c7884b6255bc/plugins) and the [contact model](https://github.com/hcengineering/platform/tree/a1dd19d4f7699e8b8d9e0dbeb610c7884b6255bc/models/contact). Milo implements these patterns with its own MIT code and retains the Go/Wails runtime and Svelte 5 Workbench.

| Area | Stage A outcome |
| --- | --- |
| Theme and UI | Existing semantic tokens, shadcn groups and portable Button, Avatar and SearchInput cover the base. Mail uses the existing Button directly. |
| Workbench and navigation | Existing owner-scoped activity, action, search and editor registries handle Contacts on both platforms. Desktop opens restorable resource tabs, including named group tabs. Android uses a primary destination and full-screen detail/editor routes. |
| Views and options | ViewSelector, ViewOptions, FilterBar, FilterButton and ValueSelector compose list/table choice, filters and order. Go applies contact filters ahead of cursor pagination. |
| Presentation | GroupedList, ObjectSearchBox, MasterDetail and attribute presenters/editors accept caller-provided data or snippets. Contacts reuses ObjectPresenter, bounded selection, keyed lists, DataTable and page state. |
| Contacts resources | The directory, typed person and organization fields, cards, avatar, channels and duplicate comparison live in Contacts. The local picker and bounded multi-selection cover the contact selection patterns. Other plugins can use the directory capability to build their own pickers. Mail uses the separate recipient capability. |
| Deferred concepts | Live collaborative documents, arbitrary model-defined attributes and user-directory synchronization are outside this local address book. Upcoming domains can add packages when they have real consumers. |

## Storage and behavior

Each activation opens a private SQLite database with versioned migrations. Person and organization records share stable IDs. Channels and group memberships live in separate tables. Editors and mutations use revisions to detect concurrent changes. Duplicate candidates match a normalized name, email or phone. Merging keeps the selected record, combines channels and group memberships, fills empty fields and redirects saved references to the survivor. Avatars are compact JPEG thumbnails stored with the contact.

## Install and use

Build with `task contact:package`. In Linux Milo, install `plugins/contact/dist/package` in **Plugins** in the Activity Bar, review the permissions and activate **Contacts**. In the Android APK, activate the bundled **Contacts** from **Settings → Plugins**. The plugin supports English and Russian and follows the selected Workbench theme.

On Linux, open Contacts from the Activity Bar. The Primary Sidebar lists All contacts, People, Organizations and Favorites, followed by collapsible Groups. Hover over the header or focus its controls to reveal Refresh. The **+** menu opens New contact, New organization and New group. Hover or move keyboard focus to a group row to edit or delete it. Deletion removes the group and its memberships while keeping the contacts. If the deleted group's tab was focused, Contacts returns to All contacts.

Search people, organizations and groups from the Workbench Header. Choose Contacts in the source selector to search just the address book. Person and organization results open cards. A group result reveals the Contacts sidebar, expands Groups and opens the group's collection. The desktop table keeps filters and view options in the sticky column header, including during loading and empty results. Click the name column to switch ascending/descending order, or choose recently updated in view options. The filter popover includes local contact search and scoped filters; active filters can be removed individually or reset together. Contact names and communication values truncate with their full value available on hover. At narrow editor widths, email and phone move under the name instead of disappearing. The alternative list view keeps its toolbar and optional grouping. Organization selection uses the same searchable object picker as the form. Groups in the Primary Sidebar use the shared animated disclosure caret.

Contact and organization cards stay in the Editor Area. Edit opens the same modal form from a card, table, list or context menu. Create and Edit dialogs save explicitly and keep failed submissions open. Cancel, Escape and the close button ask before discarding a changed draft. A desktop save applies contact fields and avatar in one revision-checked transaction. Open views refresh after successful changes, preserving current page depth and reconciling selection. Renaming a group updates its open tab title.

Android keeps its section picker, filter, touch list and full-screen editor workflow. The duplicate comparison shows the values that will remain and identifies fields filled from the duplicate.

Mail 0.1.2 and Contacts 0.1.2 use the versioned recipient and draft contracts when both activations are ready. Open or add a sender from the message toolbar. The composer searches Contacts as you type and can add several recipients together. **Write email** in Contacts creates an unsent draft in the first configured Mail account. You can change the account in the composer. Contacts 0.1.2 adds name search and editor routing through the directory capability. [Plugin contracts](../../PLUGINS.md#contacts-capabilities)

## Verification

Contacts 0.1.2 passed Go tests and vet, the isolated Svelte check and build, Linux package validation, and Android arm64 backend cross-compilation. Workbench check, build and 202 tests passed alongside Mail verification and localization. Host tests cover directory grants, both directions of the Mail integration, and unavailable providers. A Linux package smoke test exercised sender add and find through the standalone Go process. Chromium exercised group titles and filtering, table selection and refresh on return in the packaged Contacts iframe with a fixture bridge. Native Wails and Android device acceptance remain pending.

The interface update passed the packaged Chromium checks for filtering, switching layouts, selection, creation, row menus and the editor. The built Mobile Workbench passed browser checks for the Contacts list and touch action sheet at 320px and 412px with a fixture bridge.

The search update passed Chromium checks for the Workbench search button, Ctrl+P and focus return, and for scoped filter reset in standalone Contacts at 850px in English and 320px in Russian. At 320px and 412px the Mobile Workbench fixture confirmed full-width filtering, the Favorites filter and focus after reset.

The Primary Sidebar update passed Contacts Go tests and vet, Contacts packaging, SDK and Workbench type checks, 203 Workbench tests, and localization validation. Chromium with a fixture Wails bridge exercised the packaged Contacts iframe in the desktop Workbench at 720px, 960px and 1080px, including Russian Dark and English Light. It covered a sidebar remount, group creation and rename, canceled group deletion, return to a filtered and paginated list, duplicate comparison and Mail feedback. Mobile Workbench Back restored the filter and scroll position at 320px and 412px. Native Linux and physical Android acceptance remain pending.

The desktop collection-header and disclosure update passed 202 Workbench tests, Workbench and Contacts type checks/builds, Mail and Drive isolated builds, the TypeScript SDK check, and localization validation. Chromium exercised the actual Contacts components with a fixture data client: the header remained visible on scroll and with zero results, sorting and scoped filters worked, row actions opened contacts, layout switching and bounded selection worked, and values remained accessible at 300, 380 and 540 px as well as a wider editor. The Groups caret changed direction by click and keyboard and respected reduced motion. Native Wails acceptance was not run.
