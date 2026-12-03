package bundled

import (
	"github.com/pavlith/milo/extensions/mail/backend"
	"github.com/pavlith/milo/modules/extensions"
	"github.com/pavlith/milo/sdk/go/protocol"
)

// Mail registers the shared backend for trusted APK-bundled use.
func Mail() extensions.Bundle {
	editor := protocol.Entry{ID: backend.ID + ".inbox", Title: "Mail", Icon: "file"}
	return extensions.Bundle{
		BundleInfo: extensions.BundleInfo{
			Description: "Read a local demonstration mailbox. No network account is configured.",
			Platforms:   []string{"android-arm64"},
		},
		Manifest: protocol.Manifest{
			ID: backend.ID, Name: "Mail", Version: "0.1.0", APIVersion: protocol.Version,
			Permissions: []string{"action.register", "action.invoke", "data.query"},
			Contributes: protocol.Contributions{
				Editors: []protocol.Editor{{Entry: editor}},
				Actions: []protocol.Action{
					{Entry: protocol.Entry{ID: backend.ID + ".open", Title: "Open Mail"}, Editor: editor.ID},
					{Entry: protocol.Entry{ID: backend.ID + ".demo", Title: "Create Mail demo data"}},
				},
			},
		},
		Backend: backend.Handler,
	}
}
