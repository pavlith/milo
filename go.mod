module github.com/pavlith/milo

go 1.26.0

require github.com/wailsapp/wails/v3 v3.2.0-nightly.20261123

require (
	github.com/coder/websocket v1.8.14 // indirect
	github.com/ebitengine/purego v0.11.1 // indirect
	github.com/go-ole/go-ole v1.3.0 // indirect
	github.com/godbus/dbus/v5 v5.2.2 // indirect
	github.com/pavlith/milo/extensions/examples/hello-world v0.0.0
	github.com/pavlith/milo/sdk/go v0.0.0
	golang.org/x/sys v0.48.0
	golang.org/x/term v0.46.0 // indirect
)

replace github.com/pavlith/milo/sdk/go => ./sdk/go

replace github.com/pavlith/milo/extensions/examples/hello-world => ./extensions/examples/hello-world
