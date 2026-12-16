package backend

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strconv"

	"github.com/pavlith/milo/sdk/go/protocol"
)

func resolveKnowledge(s *Store, ctx context.Context, input json.RawMessage) (protocol.IntegrationResult, error) {
	var ref protocol.ResourceRef
	if protocol.Decode(input, &ref) != nil || !ref.Valid() || ref.Owner != ID || ref.Type != "contact" || !validID(ref.ID) {
		return protocol.IntegrationResult{}, invalid()
	}
	var title string
	var revision int
	// Knowledge identities are exact. A merged-away ID is retired, while
	// the ordinary contact opener can still follow its domain alias.
	err := s.db.QueryRowContext(ctx, "SELECT name,revision FROM contacts WHERE id=?", ref.ID).Scan(&title, &revision)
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
