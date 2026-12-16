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
	var canonical string
	err := s.db.QueryRowContext(ctx, `SELECT id,name,revision FROM contacts
 WHERE id=coalesce((SELECT contact FROM contact_aliases WHERE old_id=?),?)`, ref.ID, ref.ID).Scan(&canonical, &title, &revision)
	result := protocol.ResourceLookup{Status: "missing"}
	if err == nil {
		// Alias reconciliation is deferred; do not mark a merged ID missing
		// or silently create a second canonical contact.
		if canonical != ref.ID {
			return protocol.IntegrationResult{}, unavailable()
		}
		result.Status = "found"
		result.Resource = &protocol.ResourceProjection{Ref: ref, Title: title, Revision: strconv.Itoa(revision)}
	} else if !errors.Is(err, sql.ErrNoRows) {
		return protocol.IntegrationResult{}, err
	}
	value, err := json.Marshal(result)
	return protocol.IntegrationResult{Value: value}, err
}
