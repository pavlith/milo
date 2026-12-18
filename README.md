# Milo

Milo is a universal, extensible Linux-first desktop platform built with Go, Wails 3, Svelte 5 and shadcn-svelte. The native Workbench includes up to two editor groups and seven built-in modules. The Settings dialog manages durable preferences, Output shows structured logs, Notifications keeps an in-app inbox, and Tasks tracks cancellable Go operations. See the [documentation](./docs/README.md) and [roadmap](./docs/ROADMAP.md).

## Install the Linux amd64 release

On Debian or Ubuntu, verify the SHA-256 checksum of `milo_0.0.1_amd64.deb` and install with `sudo apt install ./milo_0.0.1_amd64.deb`. For a portable installation, unpack the Core 0.0.1 tar.gz archive and run `milo` from the extracted directory. The archive includes a per-user installation recipe and the GTK and WebKitGTK runtime requirements. [Installation instructions](build/linux/INSTALL.md)

## Prerequisites

Install the Go and Node.js versions in `.go-version` and `.node-version`, and pnpm 12.29.0 as pinned in the root `package.json`. Linux builds use a C compiler, `pkg-config`, GTK4 and WebKitGTK 6.0. On Debian and Ubuntu releases that provide this stack, install `build-essential pkg-config libgtk-4-dev libwebkitgtk-6.0-dev`.

Install [Go Task](https://taskfile.dev/docs/installation) and the matching Wails CLI. Add the Go installation directory for binaries (normally `$(go env GOPATH)/bin`) to `PATH`.

```sh
go install github.com/go-task/task/v3/cmd/task@latest
go install github.com/wailsapp/wails/v3/cmd/wails3@v3.2.0-nightly.20261216
```

## Develop and build

Run from the repository root. `task deps` installs the Workbench, shared packages, TypeScript SDK, all five first-party plugins using the root `pnpm-lock.yaml`. Shared dependency versions are in `pnpm-workspace.yaml`. `Taskfile.yml` is the development entry point. Wails uses Wake and the declarative build in `wails.yaml`. The Taskfile sets `WAILS_EXP_USE_WAKE=1` for build and development tasks. Run `task deps` after a fresh checkout or lockfile change before standalone plugin builds and checks. `task plugins:package` builds all five plugins using existing workspace dependencies; `task dev:x11` and `task linux:verify` prepare dependencies automatically.

Use `task ai:context` for a compact repository map and `task ai:check` to verify the affected subsystems. [Codex workflow](docs/DEVELOPMENT.md)

```sh
task --list
task doctor
task deps
task dev
task build
task run
```

Use `task start` to build and run in one command. Linux defaults to the system-selected graphics backend. To compare native Wayland with X11/XWayland on the same binary, close each instance before starting the next:

```sh
task run:x11
task run:wayland
```

Use `task start:x11` or `task start:wayland` to rebuild first, and `task dev:x11` or `task dev:wayland` for development with a specific backend. X11 can be useful on NVIDIA systems where WebKitGTK is less responsive under Wayland. These tasks do not change system settings or force a backend for all users.

On Linux amd64, `task dev:x11` also builds and activates all plugins under `plugins/`. Each launch uses a snapshot of the fresh builds. Milo uses the usual plugin data directories and gives the development packages precedence over installed copies with the same IDs for that session. Restart the command to pick up plugin edits.

Dev mode serves frontend updates via Vite on loopback. End a dev session with **Ctrl+C** in the terminal. The production binary embeds `frontend/dist/` and runs from any working directory. Closing the last native window stops the host and runs the Wails service shutdown hook. On Linux, `task dev` and `task run` (including backend-specific variants) register the user-local Milo icon and desktop entry automatically. Run `task icon:install` to register them independently. The development launcher points to `bin/milo` in the current checkout; it does not start Vite or HMR. An existing non-development launcher is preserved. If an older launcher has no icon, update its `Icon=io.github.pavlith.milo.platform` or reinstall the release. The archive's `install.sh` registers a launcher pointing to the installed binary using its absolute path.

Click **Search** in the Header or press **Ctrl+P** to find open tabs, editor choices, settings, commands and tasks. Press **Ctrl+Shift+P** or type **>** in Search to switch to commands. Use the arrow keys and Enter to select a result, and Escape to return focus to the Workbench.

Open Welcome from **Open tab** or Search. Installed plugins can add activities, views and editor types. Click a selected activity again to close or reopen its Primary Sidebar. The tab context menu offers pinning, reordering, moving between groups and closing. Editors that provide editable sessions participate in save, discard and dirty-close confirmation.

Use the group toolbar, **View → Split Editor Right / Down** or **Ctrl+\** for nested editor splits. Each split group has its own close button and an ellipsis menu for open tabs, merge and maximize/restore. Drag tabs between groups; double-click the divider to reset the split. Groups emptied by closing or moving their last tab collapse automatically. **Ctrl+Tab** and **Ctrl+Shift+Tab** cycle recently used tabs. **Ctrl+W** closes the active tab or an empty split group, and **Ctrl+Shift+T** reopens a closed tab. Pane visibility and tab layout are restored from the WebKit profile. Go stores the theme and other durable preferences in `${XDG_CONFIG_HOME:-$HOME/.config}/milo-platform/settings.json`.

Use the three header pane buttons to toggle panes, or **View** to toggle panes, enter Focus Mode or reset pane sizes. **Ctrl+B**, **Ctrl+J** and **Ctrl+Alt+B** toggle the Primary Sidebar, Bottom Panel and Secondary Sidebar. The sidebars are available when they have contributed content.

Open **Settings** from the Activity Bar or the command palette to search preferences, reset a category, choose a color theme or select English, Russian or System under General → Language. **View → Output** opens the Bottom Panel. Select **Tasks** in its tab strip or use the Command Palette. The panel header can maximize, restore or close the panel. Double-click its divider to reset the height. The Status Bar opens the Notification Center. Click the active task progress indicator to open the Tasks tab directly. Task notifications include a **Tasks** action in the center and on live toasts. Launch with `task run:native` to use Linux system window decorations. [Workbench behavior](./docs/WORKBENCH.md)

Open **Plugins** in the Activity Bar to choose a trusted local package folder, review its permissions and activate it explicitly. The Notification Center supports unread and severity filters and a Do Not Disturb toggle.

## Contacts companion plugin

Run `task contact:package` to build the standalone Linux plugin. Install the printed directory from **Plugins** in the Activity Bar and activate **Contacts**. The Android test APK includes Contacts as a trusted bundle. Contacts manages people, organizations, groups, avatars and duplicate merges. Activate Mail alongside Contacts for sender actions, recipient autocomplete and multiple recipient selection. Contacts 0.1.2 also provides an opt-in directory for other plugins. [Stage A and installation](docs/stages/plugins/contact.md)

## Drive and My Tasks

Run `task drive:package` and `task task:package` to build the standalone Linux plugins. The Android APK also bundles both. Drive organizes local files, folders and versions. My Tasks supports projects, priorities, deadlines, subtasks and a status board. [Build and install](docs/stages/plugins/drive-tasks.md)

## Generate and verify

```sh
task bindings
task check
task test
task build
task test:race
task sdk:check
task sdk:test
task sdk:test:race
task verify
task release
```

The generated bindings are checked in for frontend-only checks. Regenerate them when Go service methods or Wails events change. The Wails build also generates bindings before compiling the frontend.

Run `task ide:verify` for IDE type checks, unit tests, production demo build and browser interactions. Linux CI runs this alongside the host checks.

Run `task test:desktop` for isolated Linux launcher and icon registration tests, and `task test:race` for lifecycle and concurrency coverage. Focused scenarios exercise module lifecycle, editor close protection, action dispatch, shortcut conflicts, and progressive search with cancellation and isolated provider failures. [Module contract](./docs/MODULES.md#common-lifecycle)

Use `task fmt` to format sources, `task version` to inspect the toolchain and `task version:binary` to inspect the built binary. `task clean` removes generated build outputs only. `task verify` installs locked dependencies, regenerates bindings, checks the independent SDKs and Workbench, runs the Go and frontend tests, and builds the production binary.

`task release` packages the Linux amd64 production build as both `.deb` and `.tar.gz` (requires `dpkg-dev` on Debian/Ubuntu) in `dist/release/` with a user-local installer, SVG/PNG icon assets, installation instructions, license notices and a separate SHA-256 file. It checks that `milo --version` agrees with the frontend and Wails product version. [Changelog](CHANGELOG.md) · [License notices](build/linux/NOTICES.md)

## Continuous integration

[GitHub Actions](https://github.com/pavlith/milo/actions) uses independent [CI / Linux](.github/workflows/ci-linux.yml) and [CI / Android](.github/workflows/ci-android.yml) workflows with one shared toolchain action. Go is pinned in `.go-version`, Node in `.node-version`, pnpm in the root package manifest, Wails in go.mod and Task in the shared action.

Linux Desktop is the active target. Android development is frozen and Android CI runs through manual dispatch. Pushes to dev and PRs targeting dev run quick checks and generate Linux packages. Pushes to main, PRs targeting main, and manual dispatch run full checks. Documentation-only pushes (docs/ and root README) are ignored; PR checks are not path-filtered. Linux full mode adds race tests and APT installation/removal on a disposable GitHub-hosted runner. Use the root Taskfile to reproduce quick CI locally:

```sh
task ci:linux
```

Successful builds retain versioned packages, checksums and separate per-platform build reports for 14 days. `task release:package` packages an existing Linux production build without rebuilding; `task release` still builds first. [Release / Linux](.github/workflows/release-linux.yml) reuses full Linux verification. Manual dispatch (once the workflow is on the default branch) builds without publishing; a pushed matching version tag on a commit reachable from main publishes DEB and tar.gz assets. Native UI checks remain separate. [CI documentation](docs/CI.md)

## Experimental Android support

[Android CI](https://github.com/pavlith/milo/actions/workflows/ci-android.yml) builds an Android App Bundle with Wake and converts it to an experimental arm64 APK using Google Bundletool, on manual dispatch only. Successful runs retain `milo-android-arm64-debug` (APK and SHA-256) and `milo-build-report-android-arm64` (inspection reports) for 14 days. The APK uses test signing, is not a Play Store release, and was smoke-tested on a phone for M01.

The Android APK opens the Mobile Workbench with Home, Search, Settings and
full-screen resources. Runtime diagnostics is available from the Workbench.
Linux remains the supported release platform. [Mobile Foundation](docs/MOBILE.md) · [Android Core 0.0.1 test package and acceptance](docs/stages/mobile/android-core.md)

## Repository and license

Milo is hosted at `github.com/pavlith/milo`. Its Git history starts with the Stage 00 Workbench extraction from Slicer, whose earlier history remains at `github.com/pavlith/slicer`. The platform Go module is `github.com/pavlith/milo`. The separately buildable Go SDK uses `github.com/pavlith/milo/sdk/go` with checkout-local replacements in the host and example.

Milo is licensed under the [MIT License](./LICENSE). Historical Workbench credits are retained in the license notices. [Third-party notices](build/linux/NOTICES.md)

The Slicer donor credited Vineflower and Procyon under Apache License 2.0, and its retired illustrations to horeyearth, with all rights reserved to the artist. [Apache License 2.0](https://www.apache.org/licenses/LICENSE-2.0) · [Original artwork](https://www.pixiv.net/en/artworks/93602463)
