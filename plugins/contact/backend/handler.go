package backend

import (
	"context"
	"encoding/json"
	"strconv"
	"strings"
	"sync"

	milo "github.com/pavlith/milo/sdk/go"
	"github.com/pavlith/milo/sdk/go/protocol"
)

type actionHandler = func(context.Context, map[string]string) error
type queryHandler = func(context.Context, json.RawMessage) (any, error)

func payload[T any](run func(context.Context, T) error) actionHandler {
	return func(ctx context.Context, args map[string]string) error {
		if len(args) == 0 || len(args) > 16 {
			return invalid()
		}
		var raw strings.Builder
		for i := range len(args) {
			chunk, ok := args["p"+strconv.Itoa(i)]
			if !ok || len(chunk) > 512 {
				return invalid()
			}
			raw.WriteString(chunk)
		}
		var value T
		if protocol.Decode([]byte(raw.String()), &value) != nil {
			return invalid()
		}
		return run(ctx, value)
	}
}

func query[T any, R any](run func(context.Context, T) (R, error)) queryHandler {
	return func(ctx context.Context, input json.RawMessage) (any, error) {
		var value T
		if protocol.Decode(input, &value) != nil {
			return nil, invalid()
		}
		return run(ctx, value)
	}
}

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
type recipientsRequest struct {
	Search string `json:"search"`
	Exact  bool   `json:"exact,omitempty"`
}
type senderRequest struct {
	Name  string `json:"name"`
	Email string `json:"email"`
}

// Handler creates one lifecycle-scoped store for either transport.
func Handler() milo.Handler {
	var mu sync.RWMutex
	var store *Store
	stopped := false
	current := func() *Store {
		mu.RLock()
		defer mu.RUnlock()
		return store
	}
	actions := map[string]actionHandler{}
	data := map[string]queryHandler{}
	registerAction := func(name string, bind func(*Store) actionHandler) {
		actions[ID+"."+name] = func(ctx context.Context, args map[string]string) error {
			if s := current(); s != nil {
				return bind(s)(ctx, args)
			}
			return unavailable()
		}
	}
	registerQuery := func(name string, bind func(*Store) queryHandler) {
		data[ID+"."+name] = func(ctx context.Context, input json.RawMessage) (any, error) {
			if s := current(); s != nil {
				return bind(s)(ctx, input)
			}
			return nil, unavailable()
		}
	}
	registerAction("save", func(s *Store) actionHandler { return payload(s.Save) })
	registerAction("batch", func(s *Store) actionHandler { return payload(s.Batch) })
	registerAction("group-save", func(s *Store) actionHandler { return payload(s.SaveGroup) })
	registerAction("group-delete", func(s *Store) actionHandler {
		return payload(func(ctx context.Context, ref EntryRef) error { return s.DeleteGroup(ctx, ref.ID, ref.Revision) })
	})
	registerAction("merge", func(s *Store) actionHandler {
		return payload(func(ctx context.Context, req mergeRequest) error { return s.Merge(ctx, req.Keep, req.Remove) })
	})
	registerAction("avatar", func(s *Store) actionHandler {
		return payload(func(ctx context.Context, req avatarRequest) error { return s.SaveAvatar(ctx, req.EntryRef, req.Image) })
	})
	registerQuery("list", func(s *Store) queryHandler { return query(s.List) })
	registerQuery("get", func(s *Store) queryHandler {
		return query(func(ctx context.Context, input reference) (*Contact, error) { return s.Contact(ctx, input.ID) })
	})
	registerQuery("groups", func(s *Store) queryHandler {
		return query(func(ctx context.Context, _ struct{}) ([]ContactGroup, error) { return s.Groups(ctx) })
	})
	registerQuery("duplicates", func(s *Store) queryHandler {
		return query(func(ctx context.Context, input reference) ([]Summary, error) { return s.Duplicates(ctx, input.ID) })
	})
	registerQuery("mail-recipients", func(s *Store) queryHandler {
		return query(func(ctx context.Context, input recipientsRequest) ([]Recipient, error) {
			return s.Recipients(ctx, input.Search, input.Exact)
		})
	})
	// Integration mutation is an ordinary backend action. The host can invoke it
	// only through the dedicated Mail sender capability.
	registerAction("add-sender", func(s *Store) actionHandler {
		return func(ctx context.Context, args map[string]string) error {
			if len(args) != 2 {
				return invalid()
			}
			_, err := s.AddSender(ctx, args["name"], args["email"])
			return err
		}
	})
	return milo.Handler{
		Activate: func(ctx context.Context, _ *milo.Client, init protocol.Init) error {
			if init.ID != ID {
				return &protocol.Error{Code: protocol.PermissionDenied, Message: "wrong contact owner"}
			}
			mu.Lock()
			defer mu.Unlock()
			if stopped || store != nil || ctx.Err() != nil {
				return unavailable()
			}
			var err error
			store, err = Open(ctx, init.DataDir)
			return err
		},
		Deactivate: func(context.Context) error {
			mu.Lock()
			defer mu.Unlock()
			stopped = true
			if store == nil {
				return nil
			}
			err := store.Close()
			store = nil
			return err
		},
		Actions: actions,
		Data:    data,
		Search: map[string]func(context.Context, protocol.Query) ([]protocol.Result, error){
			ID + ".search": func(ctx context.Context, req protocol.Query) ([]protocol.Result, error) {
				if req.Limit < 1 {
					return nil, invalid()
				}
				s := current()
				if s == nil {
					return nil, unavailable()
				}
				page, err := s.List(ctx, ListRequest{Search: req.Query})
				if err != nil {
					return nil, err
				}
				results := []protocol.Result{}
				for _, item := range page.Items[:min(len(page.Items), req.Limit)] {
					results = append(results, protocol.Result{ID: item.ID, Title: item.Name, Description: item.Email,
						Action: &protocol.Reference{ID: ID + ".open", Args: map[string]string{"resource": item.ID}}})
				}
				return results, nil
			},
		},
	}
}
