---
name: milo-ci
description: Use for Linux and Android GitHub Actions, toolchain setup, packaging or artifacts, binding drift, and local CI diagnosis.
---

# Milo CI

Start with the failing job, its Taskfile entry point and the relevant platform scripts. [CI policy and artifacts](../../../docs/CI.md)

- The [Linux workflow](../../../.github/workflows/ci-linux.yml) and [Android workflow](../../../.github/workflows/ci-android.yml) share [setup-toolchain](../../../.github/actions/setup-toolchain/action.yml). Keep platform policy in the workflow, reusable commands in [Taskfile.yml](../../../Taskfile.yml), and packaging/report logic in [build](../../../build/).
- Use `task ai:check` for workflow and script validation with bounded failure excerpts. Read the failed step's local log or the matching CI job excerpt. Inspect version, ABI, signature or checksum reports as relevant to the failed artifact.
- Reproduce the failing platform with `task ci:linux` or `task ci:android ARCH=arm64` when the scope needs a full platform build. `task linux:verify` detects generated binding drift after explicit regeneration in a disposable checkout. `task linux:package` and `task android:verify ARCH=arm64` can verify delivery from existing build outputs. Follow the CI guide for quick/full and hosted-only package smoke rules.
- For workflow or script edits, verify syntax and the changed stage first. Expand to Linux package, Android plan/APK, or artifact checks when the change affects that delivery path. Record which platform checks ran and retain CI run links as evidence.
- Verify localization with `task i18n:check`. When dictionary paths change, also assemble the affected extension package and verify bundled Android registration locally.
