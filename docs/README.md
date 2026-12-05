# Milo platform documentation

Milo is a universal, extensible Linux-first desktop platform. The native host and Workbench ship seven built-in modules: Settings, Logger, Notify, Task, Action, Search and Extensions. The roadmap records verification and identifies the remaining Core MVP work. See the root README for prerequisites and commands. [Roadmap](ROADMAP.md) · [Root README](../README.md)

- [Vision](VISION.md) defines the product, terminology and MVP scope.
- [Architecture](ARCHITECTURE.md) describes the current runtime and the target boundaries between Go, Wails and Svelte.
- [Workbench](WORKBENCH.md) describes the seven regions, the editor lifecycle, groups and UI contributions.
- [Modules](MODULES.md) documents the implemented APIs and the remaining Core MVP module contracts.
- [Extensions](EXTENSIONS.md) documents the SDK, lifecycle, trust boundary and local package format.
- [Shared packages](PACKAGES.md) describes the canonical UI, theme, view and Workbench entrypoints and the first-party plugin layout.
- [Design system](DESIGN_SYSTEM.md) records the UI inventory, shared tokens, density and extension appearance contract.
- [CI/CD](CI.md) describes the platform workflows, toolchain, artifact names and local verification.
- [Performance](PERFORMANCE.md) describes the measurement procedure and background reconciliation policy.
- [Codex workflow](DEVELOPMENT.md) covers focused development and the token measurement baseline.
- [Hello World example](../examples/hello-world/README.md) shows how to build, install and exercise an independent extension.
- [Linux installation](../build/linux/INSTALL.md) covers the Core archive, checksum and per-user launcher.

- [Mobile Foundation](MOBILE.md) documents the experimental Android host, build tasks and verification status.
- [Platform Abstraction Layer](stages/mobile/platform-abstraction.md) documents the Desktop and Android adapters, capabilities and acceptance checks.

- [Android Core 0.0.1](stages/mobile/android-core.md) documents experimental package delivery and consolidated native acceptance.

- [Mail extension migration](stages/extensions/mail.md) identifies the donor revision, portable packages and cross-platform delivery stages.
