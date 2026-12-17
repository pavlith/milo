package plugins

import (
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"regexp"
	"slices"
	"strings"
	"time"
	"unicode"

	dataapi "github.com/pavlith/milo/sdk/go/data"
	"github.com/pavlith/milo/sdk/go/protocol"
	"github.com/pavlith/milo/services/action"
	"github.com/pavlith/milo/services/notify"
	"github.com/pavlith/milo/services/search"
	"github.com/pavlith/milo/services/settings"
	"github.com/pavlith/milo/services/task"
)

var settingsSection = regexp.MustCompile(`^[a-z][a-z0-9-]{0,31}$`)

func (a *session) grant(permission string) bool {
	return slices.Contains(a.Manifest.Permissions, permission)
}

func (a *session) reference(ref protocol.Reference) bool {
	return action.ValidArguments(ref.Args) && slices.ContainsFunc(a.Manifest.Contributes.Actions, func(item protocol.Action) bool {
		if item.ID != ref.ID {
			return false
		}
		if item.Editor != "" || item.Dialog != "" {
			if validEditorArguments(item.AcceptsArguments, ref.Args) {
				return true
			}
			// The Workbench consumes anchors for owned resource surfaces before
			// sending the canonical identity to surface.open.
			anchor := ref.Args["anchor"]
			if !item.AcceptsArguments || len(ref.Args) != 2 || ref.Args["resource"] == "" ||
				len(anchor) == 0 || len(anchor) > 256 || strings.ContainsFunc(anchor, unicode.IsControl) {
				return false
			}
			if item.Editor != "" {
				return slices.ContainsFunc(a.Manifest.Contributes.Editors, func(editor protocol.Editor) bool {
					return editor.ID == item.Editor && editor.Resource
				})
			}
			return slices.ContainsFunc(a.Manifest.Contributes.Dialogs, func(dialog protocol.Dialog) bool {
				return dialog.ID == item.Dialog && dialog.Resource
			})
		}
		return item.AcceptsArguments || len(ref.Args) == 0
	})
}

func validEditorArguments(resource bool, args map[string]string) bool {
	if resource {
		return len(args) == 1 && args["resource"] != ""
	}
	return len(args) == 0
}

func (h *Host) register(a *session) error {
	owner := a.Manifest.ID
	for _, item := range a.Manifest.Contributes.Actions {
		if item.Editor != "" || item.Dialog != "" {
			continue
		}
		title, titleRU := metadataText(a.Manifest, item.TitleKey, item.Title)
		def := action.Definition{
			Metadata: action.Metadata{ID: item.ID, Owner: owner, Title: title, TitleRU: titleRU, Icon: item.Icon, Order: item.Order,
				AcceptsArguments: item.AcceptsArguments},
			Available: func(context.Context) bool { return a.ready.Load() && a.backend.available() },
			Run: func(parent context.Context, args map[string]string) error {
				ctx, cancel := context.WithTimeout(parent, 3*time.Second)
				defer cancel()
				return a.backend.invoke(ctx, protocol.Reference{ID: item.ID, Args: args})
			},
		}
		if item.AgentTool != "" {
			def.Delegates = []string{"milo.agent"}
			def.Description = item.AgentTool
		}
		if item.AcceptsArguments {
			def.Validate = action.ValidArguments
		}
		if err := h.services.Actions.Register(&a.scope, def); err != nil {
			return err
		}
	}
	for _, item := range a.Manifest.Contributes.SearchProviders {
		label, labelRU := metadataText(a.Manifest, item.TitleKey, item.Title)
		err := h.services.Search.Register(&a.scope, search.Provider{
			Metadata: search.Metadata{ID: item.ID, Owner: owner, Label: label, LabelRU: labelRU, Scope: item.Scope, Order: item.Order, Limit: 16, TimeoutMS: 1000},
			Query: func(ctx context.Context, text string, limit int) ([]search.Result, error) {
				if !a.ready.Load() {
					return nil, search.ErrUnavailable
				}
				results, err := a.backend.query(ctx, protocol.Query{ID: item.ID, Query: text, Limit: limit})
				if err != nil {
					return nil, err
				}
				if len(results) > limit {
					results = results[:limit]
				}
				items := make([]search.Result, 0, len(results))
				for _, result := range results {
					title, titleRU, titleOK := messageText(a.Manifest, result.TitleMessage, result.Title, 512)
					description, descriptionRU, descriptionOK := messageText(a.Manifest, result.DescriptionMessage, result.Description, 1024)
					if !titleOK || !descriptionOK {
						continue
					}
					item := search.Result{ID: result.ID, Title: title, TitleRU: titleRU, Description: description,
						DescriptionRU: descriptionRU, Resource: result.Resource}
					if validContributionIcon(result.Icon) {
						item.Icon = result.Icon
					}
					if result.Action != nil && a.reference(*result.Action) {
						item.Action = &action.Reference{ID: result.Action.ID, Args: result.Action.Args}
					}
					items = append(items, item)
				}
				return items, nil
			},
		})
		if err != nil {
			return err
		}
	}
	if a.grant("task.run") && a.backend != nil {
		var err error
		a.tasks, err = h.services.Tasks.AttachOwner(&a.scope, owner)
		if err != nil {
			return err
		}
	}
	if err := h.registerDataProviders(a); err != nil {
		return err
	}
	return h.registerKnowledge(a)
}

func denied() *protocol.Error {
	return &protocol.Error{Code: protocol.PermissionDenied, Message: "permission denied"}
}
func invalid() *protocol.Error {
	return &protocol.Error{Code: protocol.InvalidArguments, Message: "invalid arguments"}
}
func unavailable() *protocol.Error {
	return &protocol.Error{Code: protocol.Unavailable, Message: "plugin service unavailable"}
}

func (h *Host) handler(a *session) protocol.Handler {
	return func(ctx context.Context, method string, params json.RawMessage) (any, *protocol.Error) {
		return h.call(ctx, a, false, method, params)
	}
}

func (h *Host) call(ctx context.Context, a *session, ui bool, method string, params json.RawMessage) (any, *protocol.Error) {
	if a == nil || !a.active.Load() || a.ctx.Err() != nil || (ui && !a.ready.Load()) {
		return nil, unavailable()
	}
	if ctx.Err() != nil {
		return nil, &protocol.Error{Code: protocol.Cancelled, Message: "request cancelled"}
	}
	owner := a.Manifest.ID
	switch method {
	case dataapi.ReadMethod, dataapi.WriteMethod:
		return h.storeCall(ctx, a, method, params)
	case integrationDiscover:
		return h.discoverReferences(a, ui, params)
	case integrationResolve:
		return h.resolveResources(ctx, a, ui, params)
	case integrationCall, integrationAvailable:
		return h.integrate(ctx, a, ui, method == integrationAvailable, params)
	case linkMetadataGrant, linkMetadataFetch:
		if !ui || !a.grant(linkMetadataGrant) {
			return nil, denied()
		}
		var req struct {
			URL string `json:"url"`
		}
		if protocol.Decode(params, &req) != nil || !validMetadataURL(req.URL) {
			return nil, invalid()
		}
		if method == linkMetadataGrant {
			return req.URL, nil
		}
		ctx, cancel := context.WithCancel(ctx)
		defer cancel()
		stop := context.AfterFunc(a.ctx, cancel)
		defer stop()
		metadata, err := cachedLinkMetadata(ctx, a.Session, req.URL)
		if ctx.Err() != nil {
			return nil, &protocol.Error{Code: protocol.Cancelled, Message: "request cancelled"}
		}
		if err != nil {
			return nil, unavailable()
		}
		return metadata, nil
	case browserOpenGrant:
		if !ui || !a.grant(browserOpenGrant) {
			return nil, denied()
		}
		var req struct {
			URL string `json:"url"`
		}
		if protocol.Decode(params, &req) != nil || !validExternalURL(req.URL) {
			return nil, invalid()
		}
		// Authorization only. The trusted Workbench owns confirmation and launch.
		return req.URL, nil
	case "logger.write":
		if !a.grant(method) {
			return nil, denied()
		}
		var req protocol.Log
		if protocol.Decode(params, &req) != nil || strings.TrimSpace(req.Message) == "" || len(req.Message) > 2000 {
			return nil, invalid()
		}
		level := slog.LevelInfo
		if req.Level != "" && req.Level != "info" {
			if err := level.UnmarshalText([]byte(req.Level)); err != nil ||
				(level != slog.LevelDebug && level != slog.LevelWarn && level != slog.LevelError) {
				return nil, invalid()
			}
		}
		h.services.Logger.For(owner).Log(ctx, level, req.Message)
		return nil, nil
	case "notify.publish":
		if !a.grant(method) {
			return nil, denied()
		}
		var req protocol.Notification
		if protocol.Decode(params, &req) != nil || len(req.Actions) > 5 {
			return nil, invalid()
		}
		refs := make([]notify.ActionRef, 0, len(req.Actions))
		for _, ref := range req.Actions {
			if !a.reference(ref) {
				return nil, denied()
			}
			refs = append(refs, notify.ActionRef{ID: ref.ID, Args: ref.Args})
		}
		if req.Severity == "" {
			req.Severity = "info"
		}
		title, titleRU, titleOK := messageText(a.Manifest, req.TitleMessage, req.Title, 200)
		description, descriptionRU, descriptionOK := messageText(a.Manifest, req.DescriptionMessage, req.Description, 2000)
		if !titleOK || !descriptionOK {
			return nil, invalid()
		}
		id, err := h.services.Notify.Publish(owner, notify.Message{
			Title: title, TitleRU: titleRU, Description: description, DescriptionRU: descriptionRU, Severity: notify.Severity(req.Severity), Actions: refs,
		})
		if err != nil {
			return nil, invalid()
		}
		return id, nil
	case "settings.theme":
		if !a.grant(method) {
			return nil, denied()
		}
		if string(params) != "null" {
			return nil, invalid()
		}
		entry, err := h.services.Settings.Get(settings.Theme)
		if err != nil {
			return nil, unavailable()
		}
		return entry.Value.Text, nil
	case "action.invoke":
		if !a.grant(method) {
			return nil, denied()
		}
		var ref protocol.Reference
		if protocol.Decode(params, &ref) != nil {
			return nil, invalid()
		}
		if !a.reference(ref) {
			return nil, denied()
		}
		if ui {
			// The Workbench dispatches the authorized reference through its
			// own registry, including declarative editor-opening actions.
			return true, nil
		}
		err := h.services.Actions.Invoke(ctx, action.Reference{ID: ref.ID, Args: ref.Args}, owner, nil)
		switch {
		case err == nil:
			return nil, nil
		case errors.Is(err, action.ErrArguments):
			return nil, invalid()
		case errors.Is(err, context.Canceled):
			return nil, &protocol.Error{Code: protocol.Cancelled, Message: "request cancelled"}
		default:
			return nil, unavailable()
		}
	case "settings.open":
		if !ui {
			return nil, denied()
		}
		var req protocol.Reference
		if protocol.Decode(params, &req) != nil || !owns(owner, req.ID) ||
			(len(req.Args) != 0 && (len(req.Args) != 1 || !settingsSection.MatchString(req.Args["section"]))) {
			return nil, invalid()
		}
		if !slices.ContainsFunc(a.Manifest.Contributes.SettingsPages, func(page protocol.Entry) bool { return page.ID == req.ID }) {
			return nil, denied()
		}
		return true, nil
	case "surface.open":
		if !ui {
			return nil, denied()
		}
		var req protocol.Reference
		if protocol.Decode(params, &req) != nil || !action.ValidArguments(req.Args) ||
			!slices.ContainsFunc(a.Manifest.Contributes.Editors, func(item protocol.Editor) bool {
				return item.ID == req.ID && validEditorArguments(item.Resource, req.Args)
			}) && !slices.ContainsFunc(a.Manifest.Contributes.Dialogs, func(item protocol.Dialog) bool {
				return item.ID == req.ID && validEditorArguments(item.Resource, req.Args)
			}) {
			return nil, invalid()
		}
		return true, nil
	case "data.query":
		if !ui || !a.grant(method) {
			return nil, denied()
		}
		var req protocol.DataRequest
		if len(params) > protocol.MaxDataRequest || protocol.Decode(params, &req) != nil || !req.Valid() {
			return nil, invalid()
		}
		if !owns(owner, req.ID) {
			return nil, denied()
		}
		if a.backend == nil || !a.backend.available() {
			return nil, unavailable()
		}
		ctx, cancel := context.WithCancel(ctx)
		defer cancel()
		stop := context.AfterFunc(a.ctx, cancel)
		defer stop()
		value, err := a.backend.queryData(ctx, req)
		if ctx.Err() != nil || a.ctx.Err() != nil || errors.Is(err, context.Canceled) || errors.Is(err, context.DeadlineExceeded) {
			return nil, &protocol.Error{Code: protocol.Cancelled, Message: "request cancelled"}
		}
		if err != nil {
			var failure *protocol.Error
			if errors.As(err, &failure) {
				switch failure.Code {
				case protocol.InvalidArguments:
					return nil, invalid()
				case protocol.PermissionDenied:
					return nil, denied()
				case protocol.Unavailable:
					return nil, unavailable()
				case protocol.Cancelled:
					return nil, &protocol.Error{Code: protocol.Cancelled, Message: "request cancelled"}
				}
			}
			return nil, &protocol.Error{Code: protocol.Internal, Message: "plugin data query failed"}
		}
		if len(value) > protocol.MaxDataReply || !json.Valid(value) {
			return nil, &protocol.Error{Code: protocol.Internal, Message: "invalid or oversized data result"}
		}
		return value, nil
	case "task.run":
		if ui || !a.grant(method) {
			return nil, denied()
		}
		var req protocol.Task
		if protocol.Decode(params, &req) != nil || !owns(owner, req.ID) {
			return nil, invalid()
		}
		title, titleRU, ok := messageText(a.Manifest, req.TitleMessage, req.Title, 160)
		if !ok || strings.TrimSpace(title) == "" {
			return nil, invalid()
		}
		if a.tasks == nil {
			return nil, unavailable()
		}
		run, err := a.tasks.Start(task.Options{ID: strings.TrimPrefix(req.ID, owner+"."), Title: title, TitleRU: titleRU, Cancellable: true},
			func(ctx context.Context, _ task.Report) error {
				call, cancel := context.WithTimeout(ctx, 5*time.Second)
				defer cancel()
				return a.backend.runTask(call, req)
			})
		if err != nil {
			return nil, unavailable()
		}
		return run.Run, nil
	default:
		return nil, &protocol.Error{Code: -32601, Message: "method not found"}
	}
}
