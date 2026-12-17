package backend

import (
	"context"
	"database/sql"
	"fmt"
	"strconv"

	"github.com/pavlith/milo/sdk/go/local"
	"github.com/pavlith/milo/sdk/go/protocol"
)

// Append a rollup only when the whole dependency set is approved in this
// read snapshot. Never calculate against a filtered subset of linked records.
func appendApprovedRollups(ctx context.Context, tx *sql.Tx, collection string, req protocol.ResourceContentRequest, out *projectionText) ([]protocol.ResourceContentDependency, bool, error) {
	definitions, err := listRollupDefinitions(ctx, tx, collection)
	if err != nil {
		return nil, false, err
	}
	if len(definitions) == 0 || out.partial || len(req.Dependencies) == 0 {
		return nil, len(definitions) != 0, nil
	}
	approved := make(map[string]string, len(req.Dependencies))
	for _, dependency := range req.Dependencies {
		if dependency.Ref.Type == "record" {
			approved[dependency.Ref.ID] = dependency.Revision
		}
	}
	if len(approved) == 0 {
		return nil, true, nil
	}
	used := make(map[string]bool)
	incomplete := false
	for _, def := range definitions {
		targets, err := approvedRollupTargets(ctx, tx, collection, req.Ref.ID, def.RelationID, approved)
		if err != nil {
			return nil, false, err
		}
		if len(targets) == 0 {
			incomplete = true
			continue
		}
		valid, err := rollupValid(ctx, tx, collection, def.CollectionRollup)
		if err != nil {
			return nil, false, err
		}
		if !valid {
			incomplete = true
			continue
		}
		if def.Operation == "count_unique" {
			// A count of distinct references still exposes information about
			// values excluded from the authorized scalar record projection.
			var kind string
			if err := tx.QueryRowContext(ctx, `SELECT kind FROM collection_properties WHERE id=? AND deleted=0`, def.PropertyID).Scan(&kind); err != nil {
				return nil, false, err
			}
			if kind == "reference" {
				incomplete = true
				continue
			}
		}
		values, err := readRollupValues(ctx, tx, collection, []string{req.Ref.ID}, def)
		if err != nil {
			return nil, false, err
		}
		if len(values) != 1 {
			return nil, false, local.Invalid()
		}
		value := "null"
		if values[0].Value != nil {
			value = strconv.FormatFloat(*values[0].Value, 'g', -1, 64)
		}
		line := fmt.Sprintf("\n%s (rollup %s): %s", def.Name, def.Operation, value)
		// An emitted aggregate must be whole and must retain its dependencies.
		if len(line) > out.maxBytes-out.out.Len() {
			incomplete = true
			break
		}
		out.append(line)
		for _, id := range targets {
			used[id] = true
		}
	}
	var dependencies []protocol.ResourceContentDependency
	for _, dependency := range req.Dependencies {
		if dependency.Ref.Type == "record" && used[dependency.Ref.ID] {
			dependencies = append(dependencies, dependency)
		}
	}
	return dependencies, incomplete, nil
}

func approvedRollupTargets(ctx context.Context, tx *sql.Tx, collection, record, relation string, approved map[string]string) ([]string, error) {
	rows, err := tx.QueryContext(ctx, `SELECT l.target_record_id,c.revision FROM collection_record_links l
 LEFT JOIN collection_records r ON r.id=l.target_record_id AND r.collection_id=l.target_collection_id AND r.deleted=0
 LEFT JOIN collections c ON c.id=r.collection_id AND c.deleted=0
 WHERE l.collection_id=? AND l.record_id=? AND l.relation_id=?
 ORDER BY l.target_record_id LIMIT ?`, collection, record, relation, len(approved)+1)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var targets []string
	for rows.Next() {
		var id string
		var revision sql.NullInt64
		if err := rows.Scan(&id, &revision); err != nil {
			return nil, err
		}
		if !revision.Valid {
			return nil, nil
		}
		token, tokenErr := recordKnowledgeToken(ctx, tx, id)
		if tokenErr != nil {
			return nil, tokenErr
		}
		if approved[id] != token {
			return nil, nil
		}
		targets = append(targets, id)
	}
	return targets, rows.Err()
}
