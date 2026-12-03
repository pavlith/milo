package bundled

import (
	"context"

	"github.com/pavlith/milo/extensions/mail"
	"github.com/pavlith/milo/extensions/mail/backend"
	"github.com/pavlith/milo/modules/extensions"
	milo "github.com/pavlith/milo/sdk/go"
	"github.com/wailsapp/wails/v3/pkg/application"
)

// Mail registers the shared backend for trusted APK-bundled use.
func Mail() extensions.Bundle {
	return extensions.Bundle{
		BundleInfo: extensions.BundleInfo{
			Description: "Read and manually sync an IMAP inbox, or try a local demo mailbox.",
			Platforms:   []string{"android-arm64"},
		},
		Manifest: mail.BundledManifest(),
		Backend:  func() milo.Handler { return backend.HandlerWithCredentials(androidMailCredentials{}) },
	}
}

type androidMailCredentials struct{}

func (androidMailCredentials) Available(ctx context.Context) bool {
	if ctx.Err() != nil {
		return false
	}
	_, _, err := application.Mobile.SecureGet(backend.ID + ".availability")
	return err == nil
}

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
