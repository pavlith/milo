# Mail extension

Stage 11.1: independent portable storage, shared SDK data handler and a
read-only Linux developer package. See the [migration plan](../../docs/stages/extensions/mail.md).

From the repository root:

    task mail:verify
    task mail:package

In a current Milo Linux build, open **Edit → Extensions**, install the
absolute path to `extensions/mail/dist/package`, review the permissions
and activate Mail. Select Mail in the activity bar and open its editor.
Use **Create demo mailbox** to insert a reserved synthetic account with two
folders and three local messages. Activation never seeds data automatically.
The demo action is idempotent and does not send anything.

The initial UI uses the existing Hello World isolated Svelte/Tailwind and
shadcn-svelte Button pattern. It supports bounded folder and message pages,
plaintext reading, refresh and empty/error states. Message selection is
within the singleton Mail editor, not a separate resource tab yet.

No donor source, real accounts, network connections or credentials have
been imported. The standalone command uses stdin/stdout JSON-RPC and the
same `backend.Handler()` intended for Android. The SQLite schema is
extension-private; the credential contract has no platform implementation yet.
`task mail:android-check` attempts to cross-compile the backend for Android
arm64. Android arm64 now has a trusted bundled Mail registration using the same
backend. Activate it via Settings → Extensions, then select Mail and open
its editor. Resource editor registration and native acceptance remain pending. Build and install verification must be recorded separately.

The mobile composition uses the Core shadcn-svelte Button and a touch-oriented layout. It uses the active owner session and existing Workbench call boundary, not a second mail service. The Android APK and Linux package need CI and device smoke verification.

## Installation diagnostics

The package task prints the absolute installation directory after verifying
its three required files. Select that directory, not `extensions/mail`,
`extensions/mail/dist` or the frontend build directory. If installing fails,
run `task --dir extensions/mail verify-package` to check the assembled files
without rebuilding. If the backend lacks execute permissions, rebuild on a
Linux filesystem that supports Unix modes. Reinstallation requires deactivating
and uninstalling the old package first; its private data is retained.
