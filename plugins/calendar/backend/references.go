package backend

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strconv"
	"strings"

	"github.com/pavlith/milo/sdk/go/local"
	"github.com/pavlith/milo/sdk/go/protocol"
)

// Only events explicitly marked public are discoverable outside Calendar.
// Never load attendees, descriptions or organizer details for a reference.
const publicEvents = " FROM events WHERE visibility='public' "

func eventIntegrations() map[string]func(*Store, context.Context, json.RawMessage) (protocol.IntegrationResult, error) {
	return map[string]func(*Store, context.Context, json.RawMessage) (protocol.IntegrationResult, error){
		"reference-search": searchEvents, "reference-open": openEvent, "knowledge-resolve": resolveEvent,
	}
}

func searchEvents(s *Store, ctx context.Context, raw json.RawMessage) (protocol.IntegrationResult, error) {
	var q struct {
		Search string `json:"search"`
	}
	if protocol.Decode(raw, &q) != nil || !local.TextOK(q.Search, 192) || strings.TrimSpace(q.Search) == "" {
		return protocol.IntegrationResult{}, local.Invalid()
	}
	term := strings.ToLower(strings.TrimSpace(q.Search))
	rows, err := s.db.QueryContext(ctx, "SELECT id,title"+publicEvents+"ORDER BY start_at DESC,id")
	if err != nil {
		return protocol.IntegrationResult{}, err
	}
	defer rows.Close()
	type match struct {
		ID   string `json:"id"`
		Name string `json:"name"`
	}
	out := []match{}
	for len(out) < 24 && rows.Next() {
		var item match
		if err := rows.Scan(&item.ID, &item.Name); err != nil {
			return protocol.IntegrationResult{}, err
		}
		ref := protocol.ResourceRef{Owner: ID, Type: "event", ID: item.ID}
		if !ref.Valid() {
			continue
		}
		if item.ID == q.Search || ref.URI() == q.Search || strings.Contains(strings.ToLower(item.Name), term) {
			out = append(out, item)
		}
	}
	if err := rows.Err(); err != nil {
		return protocol.IntegrationResult{}, err
	}
	data, err := json.Marshal(out)
	return protocol.IntegrationResult{Value: data}, err
}

func eventLookup(s *Store, ctx context.Context, ref protocol.ResourceRef) (protocol.ResourceLookup, error) {
	if !ref.Valid() || ref.Owner != ID || ref.Type != "event" || !idPattern.MatchString(ref.ID) {
		return protocol.ResourceLookup{}, local.Invalid()
	}
	var title string
	var revision int64
	err := s.db.QueryRowContext(ctx, "SELECT title,revision"+publicEvents+"AND id=?", ref.ID).Scan(&title, &revision)
	if errors.Is(err, sql.ErrNoRows) {
		return protocol.ResourceLookup{Status: "missing"}, nil
	}
	if err != nil {
		return protocol.ResourceLookup{}, err
	}
	return protocol.ResourceLookup{Status: "found", Resource: &protocol.ResourceProjection{Ref: ref, Title: title, Revision: strconv.FormatInt(revision, 10)}}, nil
}

func resolveEvent(s *Store, ctx context.Context, raw json.RawMessage) (protocol.IntegrationResult, error) {
	var ref protocol.ResourceRef
	if protocol.Decode(raw, &ref) != nil {
		return protocol.IntegrationResult{}, local.Invalid()
	}
	lookup, err := eventLookup(s, ctx, ref)
	if err != nil {
		return protocol.IntegrationResult{}, err
	}
	data, err := json.Marshal(lookup)
	return protocol.IntegrationResult{Value: data}, err
}

func openEvent(s *Store, ctx context.Context, raw json.RawMessage) (protocol.IntegrationResult, error) {
	var req protocol.ResourceOpenRequest
	if protocol.Decode(raw, &req) != nil || !req.ValidFor(ID, "event") {
		return protocol.IntegrationResult{}, local.Invalid()
	}
	lookup, err := eventLookup(s, ctx, protocol.ResourceRef{Owner: ID, Type: "event", ID: req.ID})
	if err != nil {
		return protocol.IntegrationResult{}, err
	}
	if lookup.Resource == nil {
		return protocol.IntegrationResult{}, local.Unavailable()
	}
	return protocol.IntegrationResult{Action: &protocol.Reference{ID: ID + ".open", Args: map[string]string{"resource": "event:" + req.ID}}}, nil
}
