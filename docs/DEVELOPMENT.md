# Codex development

Start a fresh session for independent tasks. Select the skills for the areas being changed and use `task ai:context` when you need orientation. Use low reasoning for simple edits, medium for routine implementation, and high for difficult architecture or debugging. Prefer a single focused review, carry earlier findings forward, and reserve subagents for work that benefits from independent delegation.

## Verification

- `task ai:legacy` reports possible unreferenced frontend sources, test-only sources, package entrypoints and runtime dependencies using static quoted references. It also flags line-leading Svelte reactive statements and legacy prop declarations for review. It includes tracked and non-ignored untracked sources, protects declared entrypoints (including wildcard exports), and never deletes files. This is an advisory inventory, not proof of dead code: check dynamic registrations, generated inputs, CSS/build usage, external SDK consumers and actual builds before removing a candidate. Go analysis and full module reachability are outside its scope. The frontend architecture tests enforce shared manifest versions and native dependency alignment. Go tests check resource and context limits against the TypeScript validators and read the shared wire fixtures.

- `task ai:status` shows Git state and active stages. `task ai:changed BASE=origin/dev` adds committed changes since the specified ref to staged, unstaged, and untracked files. Leave `BASE` unset for working tree changes alone.
- `task ai:check [BASE=<ref>]` defaults to quick, which selects checks for the detected changes. `MODE=full` also runs the shared host, Workbench, and SDK checks and tests. Both modes use existing dependencies. Check failures retain a bounded excerpt and a private log under `logs/ai/`. Use `task --exit-code ai:check` to receive the failing command's exit code.
- Shared binding changes include a Wails dry run and desktop consumer checks. Use `task linux:verify` in a disposable checkout for byte-level binding drift and a production build. See platform commands for APKs and artifacts. [Taskfile](../Taskfile.yml) · [CI/CD](CI.md)

Run `task i18n:check` after changing Core or first-party plugin translations. It checks dictionary keys, placeholders and references. The task is included in `task check` and localization-related `task ai:check` runs. [Plugin localization](PLUGINS.md#localizing-a-plugin)

Changes to shared plugin UI or build tooling select checks for all first-party plugins. Shared Go SDK changes also select desktop plugin checks. Use `task linux:verify` to build the host and all five plugins and check binding drift. For plugin-only packaging, run `task deps` once after checkout or dependency changes, then `task plugins:package` or an individual plugin package task.

To run the current workspace plugins on X11 with a separate data profile, use an alternate `XDG_DATA_HOME` and keep pnpm on its regular store:

```bash
milo_data_home=${XDG_DATA_HOME:-"$HOME/.local/share"}
PNPM_HOME=${PNPM_HOME:-"$milo_data_home/pnpm"} \
  XDG_DATA_HOME="$milo_data_home/milo-dev-release" task dev:x11
```

Milo creates its data under `milo-dev-release/milo-platform`. Use a profile that has the [current SQLite baselines](stages/desktop/lc13.md#sqlite-baselines).

## Token baseline

For a future comparison, choose one concrete task each for a small Workbench edit, a Go module change, an Android UI adaptation, and a CI failure diagnosis. Use equivalent clean worktrees, identical prompts and acceptance checks, and the same CLI version, model, reasoning level and toolchain. Start each run independently.

```bash
mkdir -p logs/ai
(
  umask 077
  time codex exec --sandbox workspace-write --json "$(cat /path/to/task-prompt.md)" >logs/ai/baseline.jsonl
) 2>logs/ai/baseline.stderr
```

Record CLI exit status and elapsed wall time. Sum available `input_tokens`, `cached_input_tokens`, and `output_tokens` from `turn.completed.usage`. Count unique completed tool item IDs by type, including command executions and other tool item types emitted by the installed CLI. For verification, record the commands and exit codes from completed command items and any explicitly reported pending checks. Report missing usage, tool or verification fields as unavailable. Keep transcripts local and share only aggregate results. Measure token differences only after comparable runs finish. [Codex JSONL reference](https://developers.openai.com/codex/noninteractive)
