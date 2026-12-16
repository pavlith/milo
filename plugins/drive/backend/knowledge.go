package backend

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strconv"

	"github.com/pavlith/milo/sdk/go/local"
	"github.com/pavlith/milo/sdk/go/protocol"
)

func resolveKnowledge(s *Store, ctx context.Context, input json.RawMessage) (protocol.IntegrationResult, error) {
	var ref protocol.ResourceRef
	if protocol.Decode(input, &ref) != nil || !ref.Valid() || ref.Owner != ID || ref.Type != "entry" || !local.ValidID(ref.ID) {
		return protocol.IntegrationResult{}, local.Invalid()
	}
	var title string
	var revision int
	err := s.QueryRowContext(ctx, ancestry+" SELECT e.name,e.revision FROM entries e WHERE e.id=? AND "+visibleEntry, ref.ID, ref.ID).Scan(&title, &revision)
	result := protocol.ResourceLookup{Status: "missing"}
	if err == nil {
		result.Status = "found"
		result.Resource = &protocol.ResourceProjection{Ref: ref, Title: title, Revision: strconv.Itoa(revision)}
	} else if !errors.Is(err, sql.ErrNoRows) {
		return protocol.IntegrationResult{}, err
	}
	value, err := json.Marshal(result)
	return protocol.IntegrationResult{Value: value}, err
}
