module github.com/pavlith/milo

go 1.26.0

require (
	github.com/pavlith/milo/plugins/drive v0.0.0
	github.com/pavlith/milo/plugins/task v0.0.0
	github.com/wailsapp/wails/v3 v3.2.0-nightly.20261123
)

require (
	github.com/coder/websocket v1.8.14 // indirect
	github.com/ebitengine/purego v0.11.1 // indirect
	github.com/go-ole/go-ole v1.3.0 // indirect
	github.com/godbus/dbus/v5 v5.2.2 // indirect
	github.com/pavlith/milo/examples/hello-world v0.0.0
	github.com/pavlith/milo/plugins/mail v0.0.0
	github.com/pavlith/milo/sdk/go v0.0.0
	golang.org/x/sys v0.48.0
	golang.org/x/term v0.46.0 // indirect
)

replace github.com/pavlith/milo/sdk/go => ./sdk/go

replace github.com/pavlith/milo/examples/hello-world => ./examples/hello-world

replace github.com/pavlith/milo/plugins/mail => ./plugins/mail

require (
	github.com/dustin/go-humanize v1.0.1 // indirect
	github.com/emersion/go-imap/v2 v2.0.0-beta.7 // indirect
	github.com/emersion/go-message v0.18.1 // indirect
	github.com/emersion/go-sasl v0.0.0-20231106173351-e73c9f7bad43 // indirect
	github.com/google/uuid v1.6.0 // indirect
	github.com/mattn/go-isatty v0.0.20 // indirect
	github.com/ncruces/go-strftime v1.0.0 // indirect
	github.com/pavlith/milo/plugins/contact v0.0.0
	github.com/remyoudompheng/bigfft v0.0.0-20230129092748-24d4a6f8daec // indirect
	golang.org/x/exp v0.0.0-20260410095643-746e56fc9e2f // indirect
	golang.org/x/text v0.42.0 // indirect
	modernc.org/libc v1.67.6 // indirect
	modernc.org/mathutil v1.7.1 // indirect
	modernc.org/memory v1.11.0 // indirect
	modernc.org/sqlite v1.44.3 // indirect
)

replace github.com/pavlith/milo/plugins/contact => ./plugins/contact

replace github.com/pavlith/milo/plugins/drive => ./plugins/drive

replace github.com/pavlith/milo/plugins/task => ./plugins/task
