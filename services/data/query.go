package data

import (
	"context"
	"database/sql"
	"strings"

	dataapi "github.com/pavlith/milo/sdk/go/data"
	"github.com/pavlith/milo/sdk/go/local"
)

const MaxSortFields = 4

type SortField = dataapi.SortField

type RecordQuery = dataapi.RecordQuery

type QueryResult = dataapi.QueryResult

type querySort struct {
	column string
	desc   bool
}

func compileQueryFields(schema CollectionSchema, q RecordQuery) ([]Field, []querySort, map[string]Field, error) {
	all := make(map[string]Field, len(schema.Fields))
	for _, f := range schema.Fields {
		all[f.ID] = f
	}
	fields := schema.Fields
	if q.Fields != nil {
		fields = make([]Field, 0, len(q.Fields))
		seen := map[string]bool{}
		for _, id := range q.Fields {
			f, ok := all[id]
			if !ok || seen[id] {
				return nil, nil, nil, ErrInvalid
			}
			seen[id] = true
			fields = append(fields, f)
		}
	}
	sorts := make([]querySort, 0, len(q.Sort)+1)
	seen := map[string]bool{}
	for _, s := range q.Sort {
		f, ok := all[s.FieldID]
		if !ok || seen[s.FieldID] || !scalarFilter(f.Kind) {
			return nil, nil, nil, ErrInvalid
		}
		seen[s.FieldID] = true
		col, err := columnName(f.ID)
		if err != nil {
			return nil, nil, nil, err
		}
		sorts = append(sorts, querySort{col, s.Descending})
	}
	sorts = append(sorts, querySort{"__id", false})
	return fields, sorts, all, nil
}

// seekPredicate implements SQLite's native NULL-first ASC/NULL-last DESC
// ordering and uses the record identity as a deterministic tie breaker.
func seekPredicate(sorts []querySort, values []any) (string, []any) {
	var terms []string
	var args []any
	for i, s := range sorts {
		var cmp string
		var cmpArgs []any
		v := values[i]
		if s.desc {
			if v == nil {
				continue
			}
			cmp = "(" + s.column + "<? OR " + s.column + " IS NULL)"
			cmpArgs = []any{v}
		} else if v == nil {
			cmp = s.column + " IS NOT NULL"
		} else {
			cmp = s.column + ">?"
			cmpArgs = []any{v}
		}
		parts := make([]string, 0, i+1)
		for j := 0; j < i; j++ {
			parts = append(parts, sorts[j].column+" IS ?")
			args = append(args, values[j])
		}
		parts = append(parts, cmp)
		args = append(args, cmpArgs...)
		terms = append(terms, "("+strings.Join(parts, " AND ")+")")
	}
	return "(" + strings.Join(terms, " OR ") + ")", args
}

func (s *Service) QueryRecords(ctx context.Context, owner, collectionID string, q RecordQuery) (QueryResult, error) {
	if q.SchemaRevision < 1 || q.Limit < 1 || q.Limit > MaxPageSize || len(q.Sort) > MaxSortFields || len(q.Fields) > MaxFields || (q.After != "" && !local.ValidID(q.After)) {
		return QueryResult{}, ErrInvalid
	}
	var out QueryResult
	err := s.recordTransaction(ctx, owner, collectionID, func(tx *sql.Tx, schema CollectionSchema, table string) error {
		if schema.Collection.Revision != q.SchemaRevision {
			return ErrRevision
		}
		fields, sorts, all, err := compileQueryFields(schema, q)
		if err != nil {
			return err
		}
		where := "1"
		var args []any
		if q.Filter != nil {
			c := filterCompiler{fields: all}
			where, err = c.compile(*q.Filter, 1)
			if err != nil {
				return err
			}
			args = c.args
		}
		if q.Text != "" {
			term := strings.TrimSpace(q.Text)
			if term == "" || !local.TextOK(term, 256) || strings.ContainsRune(term, 0) {
				return ErrInvalid
			}
			specs, err := indexesInTx(ctx, tx, collectionID)
			if err != nil {
				return err
			}
			found := false
			for _, spec := range specs {
				if spec.Kind == "fts" {
					found = true
					break
				}
			}
			if !found {
				return ErrInvalid
			}
			fts, err := ftsName(collectionID)
			if err != nil {
				return err
			}
			where = "(" + where + ") AND rowid IN (SELECT rowid FROM " + fts + " WHERE " + fts + " MATCH ?)"
			args = append(args, "\""+strings.ReplaceAll(term, "\"", "\"\"")+"\"")
		}
		if q.Count {
			var total int64
			if err := tx.QueryRowContext(ctx, "SELECT count(*) FROM "+table+" WHERE "+where, args...).Scan(&total); err != nil {
				return err
			}
			out.Total = &total
		}
		order := make([]string, len(sorts))
		anchorCols := make([]string, len(sorts))
		for i, s := range sorts {
			anchorCols[i] = s.column
			order[i] = s.column + " ASC"
			if s.desc {
				order[i] = s.column + " DESC"
			}
		}
		if q.After != "" {
			values := make([]any, len(sorts))
			dest := make([]any, len(sorts))
			for i := range values {
				dest[i] = &values[i]
			}
			err := tx.QueryRowContext(ctx, "SELECT "+strings.Join(anchorCols, ",")+" FROM "+table+" WHERE __id=?", q.After).Scan(dest...)
			if err == sql.ErrNoRows {
				return ErrInvalid
			}
			if err != nil {
				return err
			}
			seek, seekArgs := seekPredicate(sorts, values)
			where = "(" + where + ") AND " + seek
			args = append(args, seekArgs...)
		}
		cols, err := recordSelect(fields)
		if err != nil {
			return err
		}
		args = append(args, q.Limit+1)
		rows, err := tx.QueryContext(ctx, "SELECT "+cols+" FROM "+table+" WHERE "+where+" ORDER BY "+strings.Join(order, ",")+" LIMIT ?", args...)
		if err != nil {
			return err
		}
		defer rows.Close()
		out.RecordPage = RecordPage{SchemaRevision: schema.Collection.Revision, Items: make([]Record, 0, q.Limit)}
		size := 0
		for rows.Next() {
			if len(out.Items) == q.Limit {
				out.Next = out.Items[len(out.Items)-1].ID
				break
			}
			r, err := scanRecord(rows, fields)
			if err != nil {
				return err
			}
			for id, v := range r.Values {
				size += len(id) + len(v)
			}
			if len(out.Items) > 0 && size > MaxBatchBytes {
				out.Next = out.Items[len(out.Items)-1].ID
				break
			}
			out.Items = append(out.Items, r)
		}
		return rows.Err()
	})
	if err != nil {
		return QueryResult{}, err
	}
	return out, nil
}
