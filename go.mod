module github.com/pavlith/milo

go 1.26.0

require (
	github.com/pavlith/milo/plugins/drive v0.0.0
	github.com/pavlith/milo/plugins/project v0.0.0
	github.com/wailsapp/wails/v3 v3.2.0-nightly.20261216
	github.com/zalando/go-keyring v0.2.9
)

require github.com/danieljoos/wincred v1.2.3 // indirect

require (
	github.com/coder/websocket v1.8.14
	github.com/ebitengine/purego v0.11.1 // indirect
	github.com/go-ole/go-ole v1.3.0 // indirect
	github.com/godbus/dbus/v5 v5.2.2 // indirect
	github.com/pavlith/milo/plugins/mail v0.0.0
	github.com/pavlith/milo/sdk/go v0.0.0
	golang.org/x/sys v0.51.0
	golang.org/x/term v0.46.0 // indirect
)

replace github.com/pavlith/milo/sdk/go => ./sdk/go

replace github.com/pavlith/milo/plugins/mail => ./plugins/mail

require (
	github.com/dustin/go-humanize v1.1.0 // indirect
	github.com/emersion/go-imap/v2 v2.0.0-beta.10 // indirect
	github.com/emersion/go-message v0.18.2 // indirect
	github.com/emersion/go-sasl v0.0.0-20241020182733-b788ff22d5a6 // indirect
	github.com/google/uuid v1.6.0
	github.com/mattn/go-isatty v0.0.24 // indirect
	github.com/ncruces/go-strftime v1.1.0 // indirect
	github.com/pavlith/milo/plugins/calendar v0.0.0
	github.com/pavlith/milo/plugins/contact v0.0.0
	github.com/pavlith/milo/plugins/pages v0.0.0
	github.com/remyoudompheng/bigfft v0.0.0-20230129092748-24d4a6f8daec // indirect
	golang.org/x/net v0.60.0 // indirect
	golang.org/x/text v0.42.0 // indirect
	modernc.org/libc v1.80.1 // indirect
	modernc.org/mathutil v1.7.1 // indirect
	modernc.org/memory v1.12.1 // indirect
	modernc.org/sqlite v1.64.0
)

replace github.com/pavlith/milo/plugins/contact => ./plugins/contact

replace github.com/pavlith/milo/plugins/drive => ./plugins/drive

replace github.com/pavlith/milo/plugins/project => ./plugins/project

replace github.com/pavlith/milo/plugins/calendar => ./plugins/calendar

replace github.com/pavlith/milo/plugins/pages => ./plugins/pages
