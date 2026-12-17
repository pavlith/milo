package backend

import (
    "bytes"
    "context"
    "crypto/sha256"
    "database/sql"
    "encoding/hex"
    "encoding/json"
    "fmt"
    "strconv"
    "strings"

    "github.com/pavlith/milo/sdk/go/local"
)

// View specifications use stable property IDs. Title is the only synthetic field.
type ViewFilter struct {
    Field string `json:"field"`
    Operator string `json:"operator"`
    Value json.RawMessage `json:"value"`
}
type ViewSort struct {
    Field string `json:"field"`
    Direction string `json:"direction"`
}
type RecordViewSpec struct {
    Filter *ViewFilter `json:"filter,omitempty"`
    Sort []ViewSort `json:"sort"`
    Group string `json:"group"`
}
type RecordViewRequest struct {
    Ref
    View RecordViewSpec `json:"view"`
    After string `json:"after"`
}

// The bounded offset is safe only within a revision and exact query. Bind
// the cursor to both; never use offsets across independently edited views.
func viewCursor(req RecordViewRequest) (string, int, error) {
    raw, err := json.Marshal(struct {
        Ref
        View RecordViewSpec
    }{req.Ref, req.View})
    if err != nil { return "", 0, local.Invalid() }
    sum := sha256.Sum256(raw)
    prefix := hex.EncodeToString(sum[:]) + ":"
    if req.After == "" { return prefix, 0, nil }
    if !strings.HasPrefix(req.After, prefix) { return "", 0, local.Invalid() }
    offset, err := strconv.Atoi(strings.TrimPrefix(req.After, prefix))
    if err != nil || offset <= 0 || offset >= maxCollectionRecords || offset % pageSize != 0 ||
        req.After != prefix + strconv.Itoa(offset) { return "", 0, local.Invalid() }
    return prefix, offset, nil
}

func (s *Store) ListRecordView(ctx context.Context, req RecordViewRequest) (RecordPage, error) {
    if !validCollectionRevision(req.Ref) || len(req.View.Sort) > 3 { return RecordPage{}, local.Invalid() }
    tx, err := s.BeginTx(ctx, &sql.TxOptions{ReadOnly:true})
    if err != nil { return RecordPage{}, err }
    defer tx.Rollback()
    if err := checkCollectionRevision(ctx, tx, req.Ref); err != nil { return RecordPage{}, err }
    from, order, args, err := recordViewQuery(ctx, tx, req.ID, req.View)
    if err != nil { return RecordPage{}, err }
    prefix, offset, err := viewCursor(req)
    if err != nil { return RecordPage{}, err }
    args = append(args, pageSize+1, offset)
    rows, err := tx.QueryContext(ctx, "SELECT "+recordColumns+from+" ORDER BY "+order+" LIMIT ? OFFSET ?", args...)
    if err != nil { return RecordPage{}, err }
    defer rows.Close()
    page := RecordPage{Items: []Record{}}
    for rows.Next() {
        var item Record
        if err := rows.Scan(recordArgs(&item)...); err != nil { return RecordPage{}, err }
        if len(page.Items) == pageSize {
            page.Next = prefix + strconv.Itoa(offset+pageSize)
            break
        }
        page.Items = append(page.Items,item)
    }
    if err := rows.Err(); err != nil { return RecordPage{}, err }
    return page, rows.Close()
}


// recordViewQuery defines the exact membership and stable order shared by
// collection pagination and record-page navigation.
func recordViewQuery(ctx context.Context, tx *sql.Tx, collectionID string, view RecordViewSpec) (string, string, []any, error) {
    props, err := readProperties(ctx, tx, collectionID)
    if err != nil { return "", "", nil, err }
    kinds := map[string]string{"title":"text"}
    for _, prop := range props { kinds[prop.ID] = prop.Kind }
    expressions := map[string]string{"title":"r.title"}
    var joins []string
    var joinArgs []any
    field := func(id string) (string, string, error) {
        kind := kinds[id]
        if kind == "" { return "", "", local.Invalid() }
        if expr, ok := expressions[id]; ok { return expr, kind, nil }
        // Alias is generated locally. Property ID is always a bound value.
        alias := fmt.Sprintf("v%d", len(joins))
        joins = append(joins, " LEFT JOIN collection_cells "+alias+" ON "+alias+".collection_id=r.collection_id AND "+alias+".record_id=r.id AND "+alias+".property_id=?")
        joinArgs = append(joinArgs, id)
        expr := "json_extract("+alias+".value,'$')"
        expressions[id] = expr
        return expr, kind, nil
    }
    where := " WHERE r.collection_id=? AND r.deleted=0 AND c.deleted=0"
    args := []any{collectionID}
    if filter := view.Filter; filter != nil {
        expr, kind, err := field(filter.Field)
        if err != nil { return "", "", nil, err }
        switch filter.Operator {
        case "empty", "not-empty":
            if len(filter.Value) != 0 && !bytes.Equal(bytes.TrimSpace(filter.Value), []byte("null")) { return "", "", nil, local.Invalid() }
            if filter.Operator == "empty" { where += " AND "+expr+" IS NULL" } else { where += " AND "+expr+" IS NOT NULL" }
        case "eq", "neq", "lt", "gt", "contains":
            value, err := NormalizeCellValue(kind, filter.Value)
            if err != nil || string(value) == "null" { return "", "", nil, local.Invalid() }
            if filter.Operator == "contains" {
                if kind != "text" { return "", "", nil, local.Invalid() }
                where += " AND instr("+expr+",json_extract(?,'$'))>0"
            } else {
                if (filter.Operator == "lt" || filter.Operator == "gt") && kind != "number" && kind != "date" {
                    return "", "", nil, local.Invalid()
                }
                operator := map[string]string{"eq":"=", "neq":"<>", "lt":"<", "gt":">"}[filter.Operator]
                where += " AND "+expr+operator+"json_extract(?,'$')"
            }
            args = append(args, string(value))
        default: return "", "", nil, local.Invalid()
        }
    }
    var order []string
    if view.Group != "" {
        expr, _, err := field(view.Group)
        if err != nil { return "", "", nil, err }
        order = append(order, expr+" IS NULL", expr+" ASC")
    }
    seen := map[string]bool{}
    for _, sort := range view.Sort {
        if seen[sort.Field] || (sort.Direction != "ascending" && sort.Direction != "descending") {
            return "", "", nil, local.Invalid()
        }
        seen[sort.Field] = true
        expr, _, err := field(sort.Field)
        if err != nil { return "", "", nil, err }
        if sort.Field == view.Group { continue } // group order is fixed
        direction := " ASC"
        if sort.Direction == "descending" { direction = " DESC" }
        order = append(order, expr+" IS NULL", expr+direction)
    }
    order = append(order, "r.title_key ASC", "r.id ASC")
    from := " FROM collection_records r JOIN collections c ON c.id=r.collection_id"+strings.Join(joins,"")+where
    return from, strings.Join(order,","), append(joinArgs,args...), nil
}
