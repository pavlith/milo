# Drive and My Tasks

Drive adapts the folder, file and version model from [Huly Drive](https://github.com/hcengineering/platform/tree/a1dd19d4f7699e8b8d9e0dbeb610c7884b6255bc/models/drive). My Tasks adapts status, priority, due date and project views from [Huly Task](https://github.com/hcengineering/platform/tree/a1dd19d4f7699e8b8d9e0dbeb610c7884b6255bc/models/task) and [Tracker](https://github.com/hcengineering/platform/tree/a1dd19d4f7699e8b8d9e0dbeb610c7884b6255bc/plugins/tracker). Both plugins use Milo's Workbench and portable UI, with English and Russian dictionaries and their own versioned SQLite stores.

## Drive

Create nested folders, import files, rename, move and search. Trash preserves folder contents. A file can retain multiple versions and restore a previous version. Small images and plain-text files have an inline preview. Import is limited to 16 MiB per file. A file is committed only when the import completes. Draft uploads can be cancelled and stale draft uploads are cleared before new imports.

On Linux, **Save a copy** opens a Wails destination chooser. Only the Drive resource editor can request this operation, and the isolated frame receives no local path. Android can save or share a prepared copy when the WebView exposes the corresponding capability.

## My Tasks

Create tasks and subtasks, edit notes, project labels, status, priority and due dates, and filter by project, status or priority. The board groups tasks by status and moves them through its status controls. Workbench search opens active tasks and Drive resources through their plugin actions. Milo's system Tasks panel continues to show native operations.

## Build and install

Run `task drive:package` and `task project:package`. On Linux, install the printed package directories and activate **Drive** and **My Tasks** from **Plugins** in the Activity Bar. Android includes both as bundles and activates them from **Settings → Plugins**.

Cloud synchronization, sharing permissions, assignment to other users and drag-and-drop ordering are outside these local plugins.

## Verification

Go tests cover upload completeness, idempotent chunks, version restoration, trash visibility, revision conflicts, task pagination, and Drive export authorization. The Linux Workbench and standalone plugin packages were built. Both backends cross-compiled for Android arm64. Chromium smoke tests connected each packaged interface to its Go subprocess and exercised Drive import and preview, and task creation and movement between board columns. The native save dialog and the Android device UI still need acceptance testing.

The Linux benchmark `BenchmarkReadKnownFile` reads a 4 KiB file from a store with 10,000 folders. Checking the file's ancestry reduced the local result from 46–48 ms to 0.43–0.46 ms per read while preserving trash visibility. The directory uses the current response for its title and breadcrumb path.

## Projects plugin naming

The task domain plugin is presented as Projects (Проекты), with source under `plugins/project`, a `project` executable and `project:verify` / `project:package` tasks. Its canonical owner `pavlith.task`, task resource type and existing local storage remain unchanged.
