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

// Select only task-owned fields. Projects, labels and children require their
// own resource access.
func knowledgeContent(s *Store, ctx context.Context, input json.RawMessage) (protocol.IntegrationResult, error) {
	var q protocol.ResourceContentRequest
	if protocol.Decode(input, &q) != nil || !q.Valid() || q.Ref.Owner != ID || q.Ref.Type != "task" || !local.ValidID(q.Ref.ID) {
		return protocol.IntegrationResult{}, local.Invalid()
	}
	var title, notes, status, priority, due string
	var revision int
	err := s.QueryRowContext(ctx, "SELECT title,notes,status,priority,due,revision FROM tasks WHERE id=?", q.Ref.ID).
		Scan(&title, &notes, &status, &priority, &due, &revision)
	if errors.Is(err, sql.ErrNoRows) || (err == nil && strconv.Itoa(revision) != q.Revision) {
		return protocol.IntegrationResult{}, local.Unavailable()
	}
	if err != nil {
		return protocol.IntegrationResult{}, err
	}
	fields := []string{"title: " + title, "status: " + status, "priority: " + priority}
	if due != "" {
		fields = append(fields, "due: "+due)
	}
	if notes != "" {
		fields = append(fields, "description:\n"+notes)
	}
	r, ok := protocol.BoundResourceFragment(q, "task", strings.Join(fields, "\n"), false)
	if !ok {
		return protocol.IntegrationResult{}, local.Invalid()
	}
	value, err := json.Marshal(r)
	return protocol.IntegrationResult{Value: value}, err
}
