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

// The display name, job title and notes belong to this exact contact. An
// organization is a separate contact, and direct channels stay private.
func knowledgeContent(s *Store, ctx context.Context, input json.RawMessage) (protocol.IntegrationResult, error) {
	var q protocol.ResourceContentRequest
	if protocol.Decode(input, &q) != nil || !q.Valid() || q.Ref.Owner != ID || q.Ref.Type != "contact" || !validID(q.Ref.ID) {
		return protocol.IntegrationResult{}, invalid()
	}
	var name, job, notes string
	var revision int
	err := s.db.QueryRowContext(ctx, "SELECT name,job_title,notes,revision FROM contacts WHERE id=?", q.Ref.ID).Scan(&name, &job, &notes, &revision)
	if errors.Is(err, sql.ErrNoRows) || (err == nil && strconv.Itoa(revision) != q.Revision) {
		return protocol.IntegrationResult{}, local.Unavailable()
	}
	if err != nil {
		return protocol.IntegrationResult{}, err
	}
	fields := []string{"name: " + name}
	if job != "" {
		fields = append(fields, "role: "+job)
	}
	if notes != "" {
		fields = append(fields, "notes:\n"+notes)
	}
	r, ok := protocol.BoundResourceFragment(q, "contact", strings.Join(fields, "\n"), false)
	if !ok {
		return protocol.IntegrationResult{}, invalid()
	}
	value, err := json.Marshal(r)
	return protocol.IntegrationResult{Value: value}, err
}
