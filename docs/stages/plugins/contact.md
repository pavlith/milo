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

Build with `task contact:package`. In Linux Milo, install `plugins/contact/dist/package` in **Edit → Plugins**, review the permissions and activate **Contacts**. In the Android APK, activate the bundled **Contacts** from **Settings → Plugins**. The plugin supports English and Russian and follows the selected Workbench theme.

Mail 0.1.2 and Contacts 0.1.2 use the versioned recipient and draft contracts when both activations are ready. Open or add a sender from the message toolbar. The composer searches Contacts as you type and can add several recipients together. **Write email** in Contacts creates an unsent draft in the first configured Mail account. You can change the account in the composer. Contacts 0.1.2 adds name search and editor routing through the directory capability. [Plugin contracts](../../PLUGINS.md#contacts-capabilities)

## Verification

Contacts 0.1.2 passed Go tests and vet, the isolated Svelte check and build, Linux package validation, and Android arm64 backend cross-compilation. Workbench check, build and 202 tests passed alongside Mail verification and localization. Host tests cover directory grants, both directions of the Mail integration, and unavailable providers. A Linux package smoke test exercised sender add and find through the standalone Go process. Chromium exercised group titles and filtering, table selection and refresh on return in the packaged Contacts iframe with a fixture bridge. Native Wails and Android device acceptance remain pending.
