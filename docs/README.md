# Milo platform documentation

Milo is a universal, extensible Linux-first desktop platform. The native host and Workbench ship seven built-in modules: Settings, Logger, Notify, Task, Action, Search and Plugins. The roadmap records verification and identifies the remaining Core MVP work. See the root README for prerequisites and commands. [Roadmap](ROADMAP.md) · [Root README](../README.md)

- [Desktop AI assistant](stages/desktop/agent.md) describes the optional model connection, Chat/Agent modes and tool approval contract.
- [Desktop Audio](stages/desktop/audio.md) — settings, voice conversations, local models and verification.
- [Vision](VISION.md) defines the product, terminology and MVP scope.
- [Architecture](ARCHITECTURE.md) describes the current runtime and the target boundaries between Go, Wails and Svelte.
- [Workbench](WORKBENCH.md) describes the seven regions, the editor lifecycle, groups and UI contributions. [IDE consolidation](stages/desktop/ide.md#current-handoff--ide25-consolidation-and-release-hardening) records the current desktop and standalone acceptance.
- [Modules](MODULES.md) documents the implemented APIs and the remaining Core MVP module contracts.
- [Plugins](PLUGINS.md) documents the SDK, lifecycle, trust boundary and local package format.
- [Shared packages](PACKAGES.md) describes the canonical UI, theme, view and Workbench entrypoints and the first-party plugin layout.
- [Design system](DESIGN_SYSTEM.md) records the UI inventory, shared tokens, density and plugin appearance contract.
- [CI/CD](CI.md) describes the platform workflows, toolchain, artifact names and local verification.
- [Performance](PERFORMANCE.md) describes the measurement procedure and background reconciliation policy.
- [Codex workflow](DEVELOPMENT.md) covers focused development and the token measurement baseline.
- [Pages workspace](stages/plugins/pages.md) records editor, collection and resource integration stages.
- [Contacts](stages/plugins/contact.md) shows how to build and install a standalone plugin.
- [Linux installation](../build/linux/INSTALL.md) covers the Core archive, checksum and per-user launcher.

- [Mobile Foundation](MOBILE.md) documents the experimental Android host, build tasks and verification status.
- [Platform Abstraction Layer](stages/mobile/platform-abstraction.md) documents the Desktop and Android adapters, capabilities and acceptance checks.

- [Android Core 0.0.1](stages/mobile/android-core.md) documents experimental package delivery and consolidated native acceptance.

- [Mail plugin migration](stages/plugins/mail.md) identifies the donor revision, portable packages and cross-platform delivery stages.
