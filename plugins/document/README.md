# Documents (development)

D01a is the independent Go backend of the future Linux Documents plugin.
It owns documents.sqlite and has no dependency on the desktop host or any
other plugin. It is not installable yet; no manifest, frontend or runtime
registration is included in this stage.

Run `task document:verify` from the repository root, or
`go vet ./... && go test ./...` in this directory.

See [Documents stage](../../docs/stages/desktop/documents.md) for the store
contract and the planned bounded IPC, Huly editor surface and Knowledge
provider registration.
