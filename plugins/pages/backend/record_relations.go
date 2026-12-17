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

// Collection revision pins both collection membership and record relations.
// A schema edit can delete reference cells without changing record revision.
func (s *Store) collectionRelations(ctx context.Context, ref protocol.ResourceRef, limit int) (protocol.ResourceRelations, string, error) {
	tx, err := s.BeginTx(ctx, &sql.TxOptions{ReadOnly:true})
	if err != nil { return protocol.ResourceRelations{}, "", err }
	defer tx.Rollback()
	result := protocol.ResourceRelations{Source:ref, Edges:[]protocol.ResourceEdge{}}
	var revision int
	seen := map[protocol.ResourceEdge]bool{}
	add := func(target protocol.ResourceRef, kind string) error {
		if target == ref { return nil }
		edge := protocol.ResourceEdge{Target:target, Kind:kind}
		if seen[edge] { return nil }
		if !target.Valid() || len(result.Edges) >= limit { return local.Invalid() }
		seen[edge] = true
		result.Edges = append(result.Edges, edge)
		return nil
	}
	if ref.Type == "collection" {
		err = tx.QueryRowContext(ctx, "SELECT revision FROM collections WHERE id=? AND deleted=0", ref.ID).Scan(&revision)
		if errors.Is(err, sql.ErrNoRows) { return protocol.ResourceRelations{}, "", local.Unavailable() }
		if err != nil { return protocol.ResourceRelations{}, "", err }
		rows, err := tx.QueryContext(ctx, "SELECT id FROM collection_records WHERE collection_id=? AND deleted=0 ORDER BY id LIMIT ?", ref.ID, limit+1)
		if err != nil { return protocol.ResourceRelations{}, "", err }
		defer rows.Close()
		for rows.Next() {
			var id string
			if err := rows.Scan(&id); err != nil { return protocol.ResourceRelations{}, "", err }
			if err := add(protocol.ResourceRef{Owner:ID,Type:"record",ID:id}, "contains"); err != nil { return protocol.ResourceRelations{}, "", err }
		}
		if err := rows.Err(); err != nil { return protocol.ResourceRelations{}, "", err }
		if err := rows.Close(); err != nil { return protocol.ResourceRelations{}, "", err }
		views, err := tx.QueryContext(ctx, "SELECT id FROM collection_views WHERE collection_id=? AND deleted=0 ORDER BY id LIMIT ?", ref.ID, limit+1)
		if err != nil { return protocol.ResourceRelations{}, "", err }
		defer views.Close()
		for views.Next() {
			var id string
			if err := views.Scan(&id); err != nil { return protocol.ResourceRelations{}, "", err }
			if err := add(protocol.ResourceRef{Owner:ID,Type:"view",ID:id}, "has-view"); err != nil { return protocol.ResourceRelations{}, "", err }
		}
		if err := views.Err(); err != nil { return protocol.ResourceRelations{}, "", err }
	} else {
		var collection, block, page string
		err = tx.QueryRowContext(ctx, `SELECT r.collection_id,c.revision,coalesce(r.block_id,''),coalesce(p.document_id,'') FROM collection_records r
 JOIN collections c ON c.id=r.collection_id LEFT JOIN record_pages p ON p.record_id=r.id
 WHERE r.id=? AND r.deleted=0 AND c.deleted=0`, ref.ID).Scan(&collection, &revision, &block, &page)
		if errors.Is(err, sql.ErrNoRows) { return protocol.ResourceRelations{}, "", local.Unavailable() }
		if err != nil { return protocol.ResourceRelations{}, "", err }
		// Retain the identity edge even if the block is temporarily absent.
		// Host live resolution filters missing targets; restore can revive it.
		if block != "" {
			if err := add(protocol.ResourceRef{Owner:ID,Type:"block",ID:block}, "bound-to"); err != nil { return protocol.ResourceRelations{}, "", err }
		}
		if page != "" {
			var raw []byte
            if err:=tx.QueryRowContext(ctx,"SELECT content FROM documents WHERE id=? AND deleted=0",page).Scan(&raw);err!=nil{return protocol.ResourceRelations{},"",err}
            edges,err:=documentRelationsLimit(ref,page,raw,limit);if err!=nil{return protocol.ResourceRelations{},"",err}
            for _,edge:=range edges.Edges{if err:=add(edge.Target,edge.Kind);err!=nil{return protocol.ResourceRelations{},"",err}}
		}
		rows, err := tx.QueryContext(ctx, `SELECT v.value FROM collection_cells v JOIN collection_properties p
 ON p.id=v.property_id AND p.collection_id=v.collection_id
 WHERE v.collection_id=? AND v.record_id=? AND p.deleted=0 AND p.kind='reference' ORDER BY v.property_id LIMIT ?`, collection, ref.ID, maxCollectionProperties+1)
		if err != nil { return protocol.ResourceRelations{}, "", err }
		defer rows.Close()
		count := 0
		for rows.Next() {
			count++
			if count > maxCollectionProperties { return protocol.ResourceRelations{}, "", local.Invalid() }
			var raw, uri string
			if err := rows.Scan(&raw); err != nil { return protocol.ResourceRelations{}, "", err }
			if json.Unmarshal([]byte(raw), &uri) != nil { return protocol.ResourceRelations{}, "", local.Invalid() }
			target, err := protocol.ParseResourceRef(uri)
			if err != nil { return protocol.ResourceRelations{}, "", local.Invalid() }
			if err := add(target, "references"); err != nil { return protocol.ResourceRelations{}, "", err }
		}
		if err := rows.Err(); err != nil { return protocol.ResourceRelations{}, "", err }
        if err := rows.Close(); err != nil { return protocol.ResourceRelations{}, "", err }
        links, err := tx.QueryContext(ctx, `SELECT l.relation_id,l.target_record_id FROM collection_record_links l
 JOIN collection_relations d ON d.id=l.relation_id AND d.deleted=0
 WHERE l.collection_id=? AND l.record_id=? ORDER BY l.relation_id,l.target_record_id LIMIT ?`,collection,ref.ID,maxCollectionRelations*maxRelationTargets+1)
        if err != nil { return protocol.ResourceRelations{}, "", err }
        defer links.Close()
        for links.Next() {
            var relation,target string
            if err:=links.Scan(&relation,&target);err!=nil { return protocol.ResourceRelations{}, "", err }
            if !local.ValidID(relation) || !local.ValidID(target) { return protocol.ResourceRelations{}, "", local.Invalid() }
            // Stable predicate per definition, independent of display name.
            if err:=add(protocol.ResourceRef{Owner:ID,Type:"record",ID:target},"relation-"+relation);err!=nil { return protocol.ResourceRelations{}, "", err }
        }
        if err:=links.Err();err!=nil { return protocol.ResourceRelations{}, "", err }
	}
	if err := ctx.Err(); err != nil { return protocol.ResourceRelations{}, "", err }
	token:=strconv.Itoa(revision)
 if ref.Type=="record" { token,err=recordKnowledgeToken(ctx,tx,ref.ID); if err!=nil { return protocol.ResourceRelations{},"",err } }
 return result, token, nil
}
