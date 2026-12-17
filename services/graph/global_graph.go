package graph

import (
	"context"
	"errors"
	"strconv"
	"strings"

	"github.com/pavlith/milo/sdk/go/protocol"
)

// Each page scans bounded independent streams of resource and relation
// candidates. Cursor positions refer to local index rows, not resource IDs.
const globalCandidatePage = 8

type globalCursor struct {
	resources int64
	relations int64
}

func parseGlobalCursor(value string) (globalCursor, error) {
	if value == "" {
		return globalCursor{}, nil
	}
	if len(value) > 41 {
		return globalCursor{}, ErrInvalid
	}
	parts := strings.Split(value, ":")
	if len(parts) != 2 {
		return globalCursor{}, ErrInvalid
	}
	a, errA := strconv.ParseInt(parts[0], 10, 64)
	b, errB := strconv.ParseInt(parts[1], 10, 64)
	if errA != nil || errB != nil || a < -1 || b < -1 || (a == -1 && b == -1) ||
		strconv.FormatInt(a, 10) != parts[0] || strconv.FormatInt(b, 10) != parts[1] {
		return globalCursor{}, ErrInvalid
	}
	return globalCursor{a, b}, nil
}

func (c globalCursor) next() string {
	if c.resources == -1 && c.relations == -1 {
		return ""
	}
	return strconv.FormatInt(c.resources, 10) + ":" + strconv.FormatInt(c.relations, 10)
}

type GlobalGraphPage struct {
	Nodes      []Resource `json:"nodes"`
	Edges      []Relation `json:"edges"`
	Next       string     `json:"next"`
	Incomplete bool       `json:"incomplete"`
}

type indexedResource struct {
	row int64
	ref protocol.ResourceRef
}

type indexedRelation struct {
	row  int64
	edge Relation
}

func (s *Service) globalCandidates(ctx context.Context, cursor globalCursor) ([]indexedResource, []indexedRelation, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if !s.running() {
		return nil, nil, ErrUnavailable
	}
	ctx, cancel := context.WithTimeout(ctx, operationTimeout)
	defer cancel()
	stop := context.AfterFunc(s.ctx, cancel)
	defer stop()
	resources, relations := []indexedResource{}, []indexedRelation{}
	if cursor.resources >= 0 {
		rows, err := s.store.db.QueryContext(ctx, `SELECT rowid,owner,type,id FROM resources WHERE rowid>? ORDER BY rowid LIMIT ?`, cursor.resources, globalCandidatePage+1)
		if err != nil {
			return nil, nil, err
		}
		for rows.Next() {
			var item indexedResource
			if err := rows.Scan(&item.row, &item.ref.Owner, &item.ref.Type, &item.ref.ID); err != nil {
				rows.Close()
				return nil, nil, err
			}
			resources = append(resources, item)
		}
		err = rows.Err()
		rows.Close()
		if err != nil {
			return nil, nil, err
		}
	}
	if cursor.relations >= 0 {
		rows, err := s.store.db.QueryContext(ctx, `SELECT seq,source_owner,source_type,source_id,target_owner,target_type,target_id,kind
FROM relations WHERE seq>? ORDER BY seq LIMIT ?`, cursor.relations, globalCandidatePage+1)
		if err != nil {
			return nil, nil, err
		}
		for rows.Next() {
			var item indexedRelation
			r := &item.edge
			if err := rows.Scan(&item.row, &r.Source.Owner, &r.Source.Type, &r.Source.ID, &r.Target.Owner, &r.Target.Type, &r.Target.ID, &r.Kind); err != nil {
				rows.Close()
				return nil, nil, err
			}
			relations = append(relations, item)
		}
		err = rows.Err()
		rows.Close()
		if err != nil {
			return nil, nil, err
		}
	}
	return resources, relations, nil
}

// GlobalGraph scans the local index, never plugin databases. Every returned
// resource is resolved live; every edge is checked against its source's live
// relation snapshot. No index mutation, cached title or unverified link.
func (s *Service) GlobalGraph(parent context.Context, after string, authorize func(protocol.ResourceRef) bool) (GlobalGraphPage, error) {
	cursor, err := parseGlobalCursor(after)
	if err != nil || authorize == nil {
		return GlobalGraphPage{}, ErrInvalid
	}
	ctx, cancel := context.WithTimeout(parent, graphTimeout)
	defer cancel()
	resources, relations, err := s.globalCandidates(ctx, cursor)
	if err != nil {
		return GlobalGraphPage{}, err
	}
	page := GlobalGraphPage{Nodes: []Resource{}, Edges: []Relation{}}
	known := make(map[protocol.ResourceRef]Resource)
	add := func(resource Resource) bool {
		if previous, ok := known[resource.Ref]; ok {
			if previous.Revision != resource.Revision {
				page.Incomplete = true
				return false
			}
			return true
		}
		known[resource.Ref] = resource
		page.Nodes = append(page.Nodes, resource)
		return true
	}
	// Process relations first so a slow set of standalone resources cannot
	// starve relation discovery. Cursor advances only past attempted rows.
	for i, item := range relations {
		if i >= globalCandidatePage || ctx.Err() != nil {
			break
		}
		cursor.relations = item.row
		edge := item.edge
		if !edge.Valid() || !authorize(edge.Source) || !authorize(edge.Target) {
			page.Incomplete = true
			continue
		}
		source, found, err := s.verifyBacklink(ctx, edge)
		if err != nil {
			if !errors.Is(err, ErrNotFound) {
				page.Incomplete = true
			}
			continue
		}
		if !found {
			continue
		}
		target, err := s.resolveIndexed(ctx, edge.Target)
		if err != nil {
			if !errors.Is(err, ErrNotFound) {
				page.Incomplete = true
			}
			continue
		}
		if previous, ok := known[source.Ref]; ok && previous.Revision != source.Revision {
			page.Incomplete = true
			continue
		}
		if previous, ok := known[target.Ref]; ok && previous.Revision != target.Revision {
			page.Incomplete = true
			continue
		}
		add(source)
		add(target)
		page.Edges = append(page.Edges, edge)
	}
	if len(relations) == 0 || (len(relations) <= globalCandidatePage && cursor.relations == relations[len(relations)-1].row) {
		cursor.relations = -1
	}
	for i, item := range resources {
		if i >= globalCandidatePage || ctx.Err() != nil {
			break
		}
		cursor.resources = item.row
		if !item.ref.Valid() || !authorize(item.ref) {
			page.Incomplete = true
			continue
		}
		if _, ok := known[item.ref]; ok {
			continue
		}
		resource, err := s.resolveIndexed(ctx, item.ref)
		if err != nil {
			if !errors.Is(err, ErrNotFound) {
				page.Incomplete = true
			}
			continue
		}
		add(resource)
	}
	if len(resources) == 0 || (len(resources) <= globalCandidatePage && cursor.resources == resources[len(resources)-1].row) {
		cursor.resources = -1
	}
	if err := parent.Err(); err != nil {
		return GlobalGraphPage{}, err
	}
	if ctx.Err() != nil {
		page.Incomplete = true
	}
	page.Next = cursor.next()
	if page.Next != "" && page.Next == after {
		return GlobalGraphPage{}, ErrUnavailable
	}
	return page, nil
}
