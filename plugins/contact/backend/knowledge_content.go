package backend

import (
	"context"
	"encoding/json"
	"strconv"
	"strings"

	"github.com/pavlith/milo/sdk/go/local"
	"github.com/pavlith/milo/sdk/go/protocol"
)

// Contact content is intentionally limited to job title and notes. No
// address, birthday, avatar, channels or merged-away identity resolution.
func knowledgeContent(s *Store, ctx context.Context, input json.RawMessage) (protocol.IntegrationResult, error) {
	var q protocol.ResourceContentRequest
	if protocol.Decode(input, &q) != nil || !q.Valid() || q.Ref.Owner != ID || q.Ref.Type != "contact" || !validID(q.Ref.ID) {
		return protocol.IntegrationResult{}, invalid()
	}
	var job, notes string
	var revision int
	if err := s.db.QueryRowContext(ctx, "SELECT job_title,notes,revision FROM contacts WHERE id=?", q.Ref.ID).Scan(&job, &notes, &revision); err != nil {
		return protocol.IntegrationResult{}, err
	}
	if strconv.Itoa(revision) != q.Revision { return protocol.IntegrationResult{}, local.Unavailable() }
	r, ok := protocol.BoundResourceContent(q, strings.TrimSpace(job+"\n"+notes), false)
	if !ok { return protocol.IntegrationResult{}, invalid() }
	value, err := json.Marshal(r)
	return protocol.IntegrationResult{Value: value}, err
}
