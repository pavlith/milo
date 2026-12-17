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

// Only local message identity and subject leave Mail. No body, credentials,
// remote account access or arbitrary action invocation is exposed.
func messageReferences(current func() (*Store, error), open bool) func(context.Context, json.RawMessage) (protocol.IntegrationResult, error) {
	return func(ctx context.Context, input json.RawMessage) (protocol.IntegrationResult, error) {
		var result protocol.IntegrationResult
		s, err := current()
		if err != nil {
			return result, err
		}
		if open {
			var req struct { ID string `json:"id"` }
			if protocol.Decode(input, &req) != nil {
				return result, invalidInput()
			}
			id, err := strconv.ParseInt(req.ID, 10, 64)
			if err != nil || id < 1 || strconv.FormatInt(id, 10) != req.ID {
				return result, invalidInput()
			}
			var folder string
			if err := s.db.QueryRowContext(ctx, "SELECT folder_id FROM messages WHERE id=?", id).Scan(&folder); err != nil {
				if errors.Is(err, sql.ErrNoRows) {
					return result, &protocol.Error{Code: protocol.Unavailable, Message: "message unavailable"}
				}
				return result, err
			}
			resource, err := json.Marshal([]any{folder, id})
			if err != nil {
				return result, err
			}
			result.Action = &protocol.Reference{ID: ID + ".open-message", Args: map[string]string{"resource": string(resource)}}
			return result, nil
		}
		var req struct { Search string `json:"search"` }
		if protocol.Decode(input, &req) != nil || len(req.Search) > 192 || strings.TrimSpace(req.Search) == "" {
			return result, invalidInput()
		}
		expression := mailSearchExpression(req.Search)
		if expression == "" {
			result.Value = json.RawMessage("[]")
			return result, nil
		}
		// Resource pickers retain their metadata-only search boundary.
		rows, err := s.db.QueryContext(ctx, `SELECT m.id,substr(m.subject,1,160)
 FROM mail_fts JOIN messages m ON m.id=mail_fts.rowid
 WHERE mail_fts MATCH ? ORDER BY bm25(mail_fts,5,3,2,2,1),m.received_at DESC,m.id DESC LIMIT 24`,
			"{subject sender} : ("+expression+")")
		if err != nil {
			return result, err
		}
		defer rows.Close()
		type item struct { ID string `json:"id"`; Name string `json:"name"` }
		items := []item{}
		for rows.Next() {
			var id int64
			var name string
			if err := rows.Scan(&id, &name); err != nil {
				return result, err
			}
			items = append(items, item{strconv.FormatInt(id, 10), name})
		}
		if err := rows.Err(); err != nil {
			return result, err
		}
		result.Value, err = json.Marshal(items)
		return result, err
	}
}
