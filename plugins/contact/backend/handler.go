package backend

import (
	"context"
	"encoding/json"

	milo "github.com/pavlith/milo/sdk/go"
	"github.com/pavlith/milo/sdk/go/local"
	"github.com/pavlith/milo/sdk/go/protocol"
)

type reference struct {
	ID string `json:"id"`
}
type mergeRequest struct {
	Keep   EntryRef `json:"keep"`
	Remove EntryRef `json:"remove"`
}
type avatarRequest struct {
	EntryRef
	Image string `json:"image"`
}

// Handler creates one lifecycle-scoped store for either transport.
func Handler() milo.Handler {
	return handler(contactSearch, Open)
}

func DesktopHandler() milo.Handler {
	return handler(directorySearch, openCardDAV)
}

func handler(search func(*Store, context.Context, protocol.Query) ([]protocol.Result, error), open func(context.Context, string) (*Store, error)) milo.Handler {
	return local.Handler(ID, open, local.Operations[*Store]{
		Actions: map[string]func(*Store, context.Context, map[string]string) error{
			"save":         local.ActionJSON((*Store).saveDraft),
			"stage-avatar": local.ActionJSON((*Store).stageAvatar),
			"batch":        local.ActionJSON((*Store).Batch),
			"group-save":   local.ActionJSON((*Store).SaveGroup),
			"group-delete": local.ActionJSON(func(s *Store, ctx context.Context, ref EntryRef) error {
				return s.DeleteGroup(ctx, ref.ID, ref.Revision)
			}),
			"merge": local.ActionJSON(func(s *Store, ctx context.Context, req mergeRequest) error {
				return s.Merge(ctx, req.Keep, req.Remove)
			}),
			"avatar": local.ActionJSON(func(s *Store, ctx context.Context, req avatarRequest) error {
				return s.SaveAvatar(ctx, req.EntryRef, req.Image)
			}),
		},
		Integrations: contactIntegrations(),
		Data: map[string]func(*Store, context.Context, json.RawMessage) (any, error){
			"list": local.DataJSON((*Store).List),
			"vcard-import": local.DataJSON((*Store).ImportVCard),
			"carddav": local.DataJSON((*Store).CardDAV),
			"vcard-prepare": local.DataJSON((*Store).PrepareVCard),
			"vcard-info": local.DataJSON((*Store).VCardInfo),
			"vcard-read": local.DataJSON((*Store).VCardRead),
			"get": local.DataJSON(func(s *Store, ctx context.Context, input reference) (*Contact, error) {
				return s.Contact(ctx, input.ID)
			}),
			"groups": local.DataJSON(func(s *Store, ctx context.Context, _ struct{}) ([]ContactGroup, error) {
				return s.Groups(ctx)
			}),
			"duplicates": local.DataJSON(func(s *Store, ctx context.Context, input reference) ([]Summary, error) {
				return s.Duplicates(ctx, input.ID)
			}),
		},
		Search: map[string]func(*Store, context.Context, protocol.Query) ([]protocol.Result, error){
			"search": search,
		},
	})
}
