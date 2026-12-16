package backend

import (
	"context"
	"database/sql"
	"encoding/json"

	"github.com/pavlith/milo/sdk/go/local"
	"github.com/pavlith/milo/sdk/go/protocol"
)

// Only canonical outgoing domain edges are projected. Symmetric related
// edges retain the ordering chosen by task_relations, not duplicate rows.
func knowledgeRelations(s *Store, ctx context.Context, input json.RawMessage) (protocol.IntegrationResult, error) {
	var ref protocol.ResourceRef
	if protocol.Decode(input, &ref) != nil || !ref.Valid() || ref.Owner != ID || ref.Type != "task" || !local.ValidID(ref.ID) {
		return protocol.IntegrationResult{}, local.Invalid()
	}
	tx, err := s.BeginTx(ctx, &sql.TxOptions{ReadOnly: true})
	if err != nil {
		return protocol.IntegrationResult{}, err
	}
	defer tx.Rollback()
	var exists bool
	if err := tx.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM tasks WHERE id=?)", ref.ID).Scan(&exists); err != nil {
		return protocol.IntegrationResult{}, err
	}
	if !exists {
		return protocol.IntegrationResult{}, local.Unavailable()
	}
	rows, err := tx.QueryContext(ctx, `SELECT kind,target FROM task_relations WHERE source=?
 UNION ALL SELECT 'references',target_uri FROM task_links WHERE task_id=? ORDER BY 1,2 LIMIT ?`, ref.ID, ref.ID, protocol.MaxResourceEdges+1)
	if err != nil {
		return protocol.IntegrationResult{}, err
	}
	defer rows.Close()
	result := protocol.ResourceRelations{Source: ref, Edges: []protocol.ResourceEdge{}}
	for rows.Next() {
		var kind, id string
		if err := rows.Scan(&kind, &id); err != nil {
			return protocol.IntegrationResult{}, err
		}
		edge := protocol.ResourceEdge{Target: protocol.ResourceRef{Owner: ID, Type: "task", ID: id}, Kind: kind}
		switch kind {
		case "blocks", "related":
		case "references":
			target, err := protocol.ParseResourceRef(id)
			if err != nil || target == ref {
				return protocol.IntegrationResult{}, local.Invalid()
			}
			edge.Target = target
		default:
			return protocol.IntegrationResult{}, local.Invalid()
		}
		result.Edges = append(result.Edges, edge)
		if len(result.Edges) > protocol.MaxResourceEdges {
			return protocol.IntegrationResult{}, local.Invalid()
		}
	}
	if err := rows.Err(); err != nil {
		return protocol.IntegrationResult{}, err
	}
	value, err := json.Marshal(result)
	return protocol.IntegrationResult{Value: value}, err
}
