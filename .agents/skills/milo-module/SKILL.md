---
name: milo-module
description: Use for Go Core lifecycle, built-in module registration, service APIs, events, or Wails bindings and their Workbench consumers.
---

# Milo Core and modules

Start with the affected package and its neighboring tests. Read the lifecycle and data contracts for the affected service. [Modules](../../../docs/MODULES.md) · [Architecture](../../../docs/ARCHITECTURE.md)

- Follow the explicit dependency and startup/shutdown pattern in [the manager](../../../core/lifecycle/manager.go) and [production registrations](../../../desktop/modules.go). Reuse owner-scoped cleanup and honor rollback and cancellation. Keep service logic in [modules](../../../modules/) or [services](../../../services/) during A01 migration, with host composition in [app](../../../desktop/).
- Use the existing service for each responsibility. Settings owns durable preferences, Logger owns structured records, Notify owns the inbox, Task owns cancellable runs, Action owns dispatch, Search owns provider queries, and Extensions owns package and activation lifecycle. Follow the service's snapshot, event and owner conventions before adding a method or payload.
- Follow the adjacent `workbench.go` adapter and its consumer in [frontend services](../../../frontend/src/lib/modules/). Keep domain logic in Go and handle presentation in Svelte. Read [generated bindings](../../../frontend/bindings/) when tracing a bridge or event. Run `task bindings` explicitly when changing bound signatures or event types and review the generated changes with the consumers.
- Use `task ai:check` for changed package tests and vet, or pass exact packages to `go test` and `go vet` for a narrow iteration. Include [composition tests](../../../desktop/modules_test.go) for registration or lifecycle changes. Bridge changes also need `task frontend:check` and `task frontend:test`. Use the Android skill for shared host behavior.
- Keep Settings as the owner of the persisted application language. Send stable message keys and parameters for translated UI when the service supports them. Keep logs and machine-readable errors intact.
