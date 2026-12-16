package backend

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strconv"
	"strings"

	"github.com/pavlith/milo/sdk/go/protocol"
)

// Export a bounded subject and the live content revision; no body.
func resolveKnowledge(current func() (*Store, error)) func(context.Context, json.RawMessage) (protocol.IntegrationResult, error) {
	return func(ctx context.Context, input json.RawMessage) (protocol.IntegrationResult, error) {
		var ref protocol.ResourceRef
		if protocol.Decode(input, &ref) != nil || !ref.Valid() || ref.Owner != ID || ref.Type != "message" {
			return protocol.IntegrationResult{}, invalidInput()
		}
		id, err := strconv.ParseInt(ref.ID, 10, 64)
		if err != nil || id < 1 || strconv.FormatInt(id, 10) != ref.ID {
			return protocol.IntegrationResult{}, invalidInput()
		}
		s, err := current()
		if err != nil {
			return protocol.IntegrationResult{}, err
		}
		var title string
		var revision int64
		err = s.db.QueryRowContext(ctx, "SELECT substr(subject,1,128),knowledge_revision FROM messages WHERE id=?", id).Scan(&title, &revision)
		result := protocol.ResourceLookup{Status: "missing"}
		if err == nil {
			title = strings.Join(strings.Fields(strings.Map(func(r rune) rune {
				if r < 32 || (r >= 127 && r <= 159) {
					return ' '
				}
				return r
			}, title)), " ")
			if title == "" {
				title = "—"
			}
			result.Status = "found"
			result.Resource = &protocol.ResourceProjection{Ref: ref, Title: title, Revision: strconv.FormatInt(revision,10)}
		} else if !errors.Is(err, sql.ErrNoRows) {
			return protocol.IntegrationResult{}, err
		}
		value, err := json.Marshal(result)
		return protocol.IntegrationResult{Value: value}, err
	}
}
