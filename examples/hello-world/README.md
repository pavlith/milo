# Hello World for Milo

Hello World is a separately built Linux amd64 developer extension. It uses Milo's public Go SDK for actions, search, logs and notifications. Its Svelte 5 UI uses the TypeScript SDK bridge and portable Button.

## Build and install

Use Go, Node.js, pnpm and Go Task from the [Milo prerequisites](../../README.md#prerequisites). From this directory run:

```sh
task package
```

The example resolves the two SDKs from the checkout. Shared tooling builds the frontend into `frontend/dist/index.html`, the backend into `dist/backend/linux-amd64/hello-world`, and assembles the manifest, dictionaries, licenses and artifacts in `dist/package`. `task build` builds both artifacts, and `task frontend` and `task backend` build them individually. Run `task verify-package` to validate the assembled directory.

In Milo, open **Edit → Extensions**. Enter the absolute path to this example's `dist/package` directory and click **Install**. Review the displayed permissions and click **Activate**. To install a rebuilt copy, deactivate and uninstall the current copy, then install the new package directory. The extension and its dependencies can be rebuilt separately while using the existing Milo binary.

## Try it

- Click **Hello World** in the Activity Bar. Open the editor from the Primary Sidebar, the footer status item, **Help → Open Hello World**, or the command palette.
- Enter a name and click **Send greeting**. The frame invokes `example.hello.greet` through the TypeScript SDK. The Go backend writes an Output log and publishes a notification with an **Open Hello World** action. The editor reports success after the backend responds.
- Search for **hello** with **Ctrl+P** and choose **Hello World Extension** to open the editor from the backend's search result.
- Return to Extensions to deactivate, reactivate, or uninstall the package. Deactivation removes the extension's sidebar, editor tab, menu entries, commands, search provider and footer item. The example's input is transient.

## Android bundle

In **Settings → Extensions**, activate **Hello World**. Its bottom navigation
destination opens the same greeting resource as the Go search result. Send
a greeting to exercise Output and Notifications. Choose **Start demo task**
to open Tasks and cancel the run. Deactivate the extension from Settings
to remove its destination and resource. It can be activated again from the
same screen.

The Linux Go executable and Android bundle use the shared handlers in
`backend/`. On Linux, run **Start Hello World Demo Task** from the command
palette and view the run in Tasks. [Bundled registration](../../docs/stages/mobile/extension-runtime.md)

## Localization

The `locale/` directory contains English and Russian dictionaries for manifest metadata, the Svelte UI and backend messages. The isolated UI reads `bridge.surface.locale` and uses `onLocale` to update the greeting form without losing its contents. Android uses the same translator with the trusted Workbench locale store. Try sending a greeting with a name, switch languages, and open the Notifications and Tasks screens to see the translated labels. [Build a localized extension](../../docs/EXTENSIONS.md#localizing-an-extension)

[Host and SDK contract](../../docs/EXTENSIONS.md)
