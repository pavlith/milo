package bundled

import (
	"context"

	"github.com/pavlith/milo/extensions/mail/backend"
	"github.com/pavlith/milo/modules/extensions"
	milo "github.com/pavlith/milo/sdk/go"
	"github.com/pavlith/milo/sdk/go/protocol"
	"github.com/wailsapp/wails/v3/pkg/application"
)

// Mail registers the shared backend for trusted APK-bundled use.
func Mail() extensions.Bundle {
	editor := protocol.Entry{ID: backend.ID + ".inbox", Title: "Mail", Icon: "file"}
	message := protocol.Entry{ID: backend.ID + ".message-editor", Title: "Message", Icon: "file"}
	return extensions.Bundle{
		BundleInfo: extensions.BundleInfo{
			Description: "Read and manually sync an IMAP inbox, or try a local demo mailbox.",
			Platforms:   []string{"android-arm64"},
		},
		Manifest: protocol.Manifest{
			ID: backend.ID, Name: "Mail", Version: "0.1.0", APIVersion: protocol.Version,
			Permissions: []string{"action.register", "action.invoke", "data.query"},
			Contributes: protocol.Contributions{
				Editors: []protocol.Editor{{Entry: editor}, {Entry: message, Resource: true}},
				Actions: []protocol.Action{
					{Entry: protocol.Entry{ID: backend.ID + ".open", Title: "Open Mail"}, Editor: editor.ID},
					{Entry: protocol.Entry{ID: backend.ID + ".open-message", Title: "Open message"}, Editor: message.ID, AcceptsArguments: true},
					{Entry: protocol.Entry{ID: backend.ID + ".demo", Title: "Create Mail demo data"}},
					{Entry: protocol.Entry{ID: backend.ID + ".imap-add", Title: "Add IMAP account"}, AcceptsArguments: true},
					{Entry: protocol.Entry{ID: backend.ID + ".imap-password", Title: "Update IMAP password"}, AcceptsArguments: true},
					{Entry: protocol.Entry{ID: backend.ID + ".imap-sync", Title: "Sync IMAP inbox"}, AcceptsArguments: true},
					{Entry: protocol.Entry{ID: backend.ID + ".imap-cancel", Title: "Cancel IMAP sync"}, AcceptsArguments: true},
				},
			},
		},
		Backend: func() milo.Handler { return backend.HandlerWithCredentials(androidMailCredentials{}) },
	}
}

type androidMailCredentials struct{}

func (androidMailCredentials) Get(ctx context.Context, id string) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	value, found, err := application.Mobile.SecureGet(backend.ID + ".imap." + id)
	if err != nil || !found {
		return nil, backend.ErrCredentialUnavailable
	}
	return []byte(value), nil
}

func (androidMailCredentials) Set(ctx context.Context, id string, value []byte) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	return application.Mobile.SecureSet(backend.ID+".imap."+id, string(value))
}

func (androidMailCredentials) Delete(ctx context.Context, id string) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	return application.Mobile.SecureDelete(backend.ID + ".imap." + id)
}
