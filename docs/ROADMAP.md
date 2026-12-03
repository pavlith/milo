# Implementation roadmap

[Documentation index](README.md) · [Stage details](stages/)

## Active work

- Desktop 10.3.6 covers final cleanup, measurements and native X11/Wayland regression. Implemented increments with pending checks are listed below.
- Mobile M09–M10 stabilize Android Core 0.0.1. See the [performance record](stages/mobile/performance-verification.md) and [package/device acceptance](stages/mobile/android-core.md).
- Stage 11 starts with the [Mail donor inventory and migration boundaries](stages/extensions/mail.md). Implementation begins from the verified Core build and addresses only concrete SDK gaps.

## Desktop

Stages 00–10.1, including 01.1, make up Core MVP. Its mandatory modules are `settings`, `notify`, `logger`, `task`, `search`, `action` and `extensions`. Mail, Contacts and Calendar are independent follow-up extensions. Public third-party distribution depends on the isolation and trust requirements in Stage 12.

| Stage | Scope | Status | Depends on |
| --- | --- | --- | --- |
| 00 | [Slicer workbench extraction](stages/desktop/core.md#stage-00-verification) | Completed | — |
| 01 | [Go + Wails 3 host](stages/desktop/core.md#stage-01-detail--native-linux-host) | Completed | 00 |
| 01.1 | [Milo rebrand and architecture consolidation](stages/desktop/core.md#stage-011-verification) | Completed | 01 |
| 02 | [Seven-region Workbench and unified Header](stages/desktop/core.md#stage-02-verification) | Completed | 00, 01.1 |
| 03 | [Tabs/editor groups](stages/desktop/core.md#stage-03-verification) | Completed | 02 |
| 04 | [Module lifecycle and registry](stages/desktop/core.md#stage-04-verification) | Completed | 01.1 |
| 05 | [Settings, Notify, Logger & Task](stages/desktop/core.md#stage-05-verification) | Completed | 04 |
| 06 | [Action, Search and Command Palette](stages/desktop/core.md#stage-06-verification) | Completed | 05 |
| 07 | [Contribution registry](stages/desktop/core.md#stage-07-verification) | Completed | 03, 06 |
| 08 | [SDK and extension host](stages/desktop/core.md#stage-08-verification) | Completed | 07 |
| 09 | [Independent Hello World extension](stages/desktop/core.md#stage-09-verification) | Completed | 08 |
| 10 | [Core 0.0.1](stages/desktop/core.md#stage-10-verification) | Completed | 00–09 |
| 10.1 | [Legacy cleanup and optimization](stages/desktop/core.md#stage-101-verification) | Completed | 10 |
| 10.2 | [Workbench UX and editor optimization](stages/desktop/workbench.md#stage-102-implementation--verification-pending) | Implemented; verification pending | 10.1 |
| 10.3.1 | [Design system and UI responsiveness](stages/desktop/workbench.md#stage-1031-verification) | Completed | 10.1 |
| 10.3.2 | [Header, Activity Bar and layout management](stages/desktop/workbench.md#stage-1032-verification) | Completed | 10.3.1 |
| 10.3.3 | [Bottom Panel, Output, Tasks and Status Bar](stages/desktop/workbench.md#stage-1033-verification) | Completed | 05, 10.3.2 |
| 10.3.4 | [Settings, Extensions and Notification Center](stages/desktop/workbench.md#stage-1034-verification) | Completed | 08, 10.3.1 |
| 10.3.5 | [Command Center and keyboard navigation](stages/desktop/workbench.md#stage-1035-implementation--verification-pending) | Implemented; verification pending | 06, 10.3.2 |
| 10.3.6 | [Performance, final cleanup and verification](stages/desktop/delivery.md#acceptance-criteria) | In progress | 10.2, 10.3.1–10.3.5 |
| 10.3.6.1 | [Baseline and background performance](stages/desktop/delivery.md#stage-10361-implementation--native-verification-pending) | Implemented; native verification pending | 10.1 |
| 10.3.6.2 | [Frontend and rendering optimization](stages/desktop/delivery.md#stage-10362-implementation--native-verification-pending) | Implemented; native verification pending | 10.3.6.1 |
| 10.3.6.3 | [Legacy and dependency cleanup](stages/desktop/delivery.md#stage-10363-implementation--verification-pending) | Implemented; verification pending | 10.1 |
| 10.3.6.4 | [Linux desktop integration](stages/desktop/delivery.md#stage-10364-implementation--native-verification-pending) | Implemented; native verification pending | 10 |
| 10.3.6.5 | [GitHub Actions & CI/CD](stages/desktop/delivery.md#stage-10365-implementation--first-ci-run-pending) | Implemented; Linux CI passed | 10, 10.3.6.4 |
| 10.3.6.5.1 | [CI/CD consolidation and artifact standardization](stages/desktop/delivery.md#stage-103651-implementation--refactored-ci-verification-pending) | Implemented; refactored CI verification pending | 10.3.6.5 |
| 10.3.6.6 | [Final verification and Mail readiness](stages/desktop/delivery.md#acceptance-criteria) | Planned | 10.3.6.1–10.3.6.5.1 |
| 11 | [Cross-platform Mail extension](stages/extensions/mail.md) | 11.0 prepared; 11.1 storage, SDK queries and Linux developer package implemented; verification, resource editors and Android bundle pending | 10.3.6.6, M07–M10, 08 |
| 12 | [Marketplace and public distribution](stages/desktop/delivery.md#acceptance-criteria) | Planned | 08 |

## Mobile Foundation (parallel roadmap)

| Stage | Scope | Status | Depends on |
| --- | --- | --- | --- |
| M01 | [Android Bootstrap & APK Proof of Concept](stages/mobile/bootstrap.md) | Completed (ARM64 CI and owner-reported phone smoke) | 01 |
| M02 | [Shared Workbench Runtime](stages/mobile/shared-workbench.md) | Implemented; Linux/Android CI passed, native regression pending | M01 |
| M02.1 | [Shared registry graph and shell-owned initialization](stages/mobile/shared-workbench.md) | Implemented; Linux/Android CI passed, phone regression pending | M01 |
| M02.2 | [Shared contribution and runtime lifecycle](stages/mobile/shared-workbench.md#m022--contribution-and-runtime-lifecycle) | Implemented; Linux/Android CI passed, native regression pending | M02.1 |
| M02.3 | [Shared search and navigation contracts](stages/mobile/shared-workbench.md#m023--shared-search-and-navigation) | Implemented; Linux/Android CI passed, native regression pending | M02.2 |
| M02.4 | [Runtime parity and verification](stages/mobile/shared-workbench.md#m024--runtime-parity-and-verification) | Implemented; Linux/Android CI passed, native regression pending | M02.3 |
| M03 | [Platform Abstraction Layer](stages/mobile/platform-abstraction.md) | Implemented; Linux/Android CI passed, native regression pending | M02 |
| M04 | [Mobile Design System](stages/mobile/design-system.md) | Implemented; Linux/Android CI and browser smoke passed, native regression pending | M03 |
| M05 | [Mobile Workbench & Navigation](stages/mobile/mobile-workbench.md) | Implemented; Linux/Android CI and browser smoke passed, native regression pending | M03, M04 |
| M06 | [System Module Mobile UI](stages/mobile/system-modules.md) | Implemented; Linux/Android CI and browser smoke passed, native Android verification pending | M03–M05 |
| M07 | [Mobile Extension Runtime](stages/mobile/extension-runtime.md) | Implemented; Linux/Android regression CI passed, device acceptance pending | M06 |
| M08 | [Android Native Integration](stages/mobile/native-integration.md) | Implemented for supported capabilities; lifecycle regression CI passed, device acceptance pending | M03, M07 |
| M09 | [Performance & Verification](stages/mobile/performance-verification.md) | Implemented; Linux CI and Android tests passed; device metrics pending | M05–M08 |
| M10 | [Android Core 0.0.1](stages/mobile/android-core.md) | Implemented; Android label correction, package CI and device acceptance pending | M09 |

## Developer experience

| Stage | Scope | Status | Depends on |
| --- | --- | --- | --- |
| DX01 | [Codex & Developer Experience Optimization](stages/desktop/dx01.md) | Completed | — |
