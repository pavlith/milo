package backend

import (
    "context"
    "database/sql"
    "strings"

    "github.com/pavlith/milo/sdk/go/local"
)

type RelationCountRequest struct {
    Ref
    RecordIDs []string `json:"recordIds"`
}
type RelationCount struct {
    RecordID string `json:"recordId"`
    RelationID string `json:"relationId"`
    Count int `json:"count"`
}

// Only nonempty cells are returned; bounded by one record page times
// the number of definitions. Titles and link sets are fetched on demand.
func (s *Store) RelationCounts(ctx context.Context, req RelationCountRequest) ([]RelationCount,error) {
    if !validCollectionRevision(req.Ref) || len(req.RecordIDs)>pageSize { return nil,local.Invalid() }
    tx,err:=s.BeginTx(ctx,&sql.TxOptions{ReadOnly:true})
    if err!=nil { return nil,err }
    defer tx.Rollback()
    if err:=checkCollectionRevision(ctx,tx,req.Ref);err!=nil { return nil,err }
    items:=[]RelationCount{}
    seen:=map[string]bool{}
    for _,id:=range req.RecordIDs {
        if !local.ValidID(id) || seen[id] { return nil,local.Invalid() }
        seen[id]=true
        if err:=liveRecord(ctx,tx,req.ID,id);err!=nil { return nil,err }
    }
    if len(req.RecordIDs)==0 { return items,nil }
    args:=[]any{req.ID}
    for _,id:=range req.RecordIDs { args=append(args,id) }
    marks:=strings.TrimSuffix(strings.Repeat("?,",len(req.RecordIDs)),",")
    rows,err:=tx.QueryContext(ctx,`SELECT l.record_id,l.relation_id,count(*) FROM collection_record_links l
 JOIN collection_relations r ON r.id=l.relation_id AND r.deleted=0
 WHERE l.collection_id=? AND l.record_id IN (`+marks+`) GROUP BY l.record_id,l.relation_id ORDER BY l.record_id,l.relation_id`,args...)
    if err!=nil { return nil,err }
    defer rows.Close()
    for rows.Next() {
        var item RelationCount
        if err:=rows.Scan(&item.RecordID,&item.RelationID,&item.Count);err!=nil { return nil,err }
        if item.Count<1 || item.Count>maxRelationTargets || len(items)>=pageSize*maxCollectionRelations { return nil,local.Invalid() }
        items=append(items,item)
    }
    if err:=rows.Err();err!=nil { return nil,err }
    return items,rows.Close()
}

type BacklinkRequest struct {
    RecordID string `json:"recordId"`
    After string `json:"after"`
}
type RecordBacklink struct {
    RelationID string `json:"relationId"`
    RelationName string `json:"relationName"`
    RecordID string `json:"recordId"`
    RecordTitle string `json:"recordTitle"`
    CollectionID string `json:"collectionId"`
    CollectionTitle string `json:"collectionTitle"`
}
type BacklinkPage struct {
    Items []RecordBacklink `json:"items"`
    Next string `json:"next"`
}

// Live reverse lookup from authoritative links, not a second edge store.
// Pages are keyset-ordered; concurrent changes can appear between pages.
func (s *Store) RecordBacklinks(ctx context.Context,req BacklinkRequest) (BacklinkPage,error) {
    if !local.ValidID(req.RecordID) { return BacklinkPage{},local.Invalid() }
    afterRelation,afterRecord:="",""
    if req.After!="" {
        parts:=strings.Split(req.After,":")
        if len(parts)!=2 || !local.ValidID(parts[0]) || !local.ValidID(parts[1]) { return BacklinkPage{},local.Invalid() }
        afterRelation,afterRecord=parts[0],parts[1]
    }
    tx,err:=s.BeginTx(ctx,&sql.TxOptions{ReadOnly:true})
    if err!=nil { return BacklinkPage{},err }
    defer tx.Rollback()
    var exists bool
    if err:=tx.QueryRowContext(ctx,`SELECT EXISTS(SELECT 1 FROM collection_records r JOIN collections c ON c.id=r.collection_id
 WHERE r.id=? AND r.deleted=0 AND c.deleted=0)`,req.RecordID).Scan(&exists);err!=nil { return BacklinkPage{},err }
    if !exists { return BacklinkPage{},local.Unavailable() }
    rows,err:=tx.QueryContext(ctx,`SELECT l.relation_id,d.name,l.record_id,r.title,l.collection_id,c.title
 FROM collection_record_links l JOIN collection_relations d ON d.id=l.relation_id AND d.deleted=0
 JOIN collection_records r ON r.id=l.record_id AND r.deleted=0
 JOIN collections c ON c.id=l.collection_id AND c.deleted=0
 WHERE l.target_record_id=? AND (l.relation_id>? OR (l.relation_id=? AND l.record_id>?))
 ORDER BY l.relation_id,l.record_id LIMIT ?`,req.RecordID,afterRelation,afterRelation,afterRecord,pageSize+1)
    if err!=nil { return BacklinkPage{},err }
    defer rows.Close()
    page:=BacklinkPage{Items:[]RecordBacklink{}}
    for rows.Next() {
        var item RecordBacklink
        if err:=rows.Scan(&item.RelationID,&item.RelationName,&item.RecordID,&item.RecordTitle,&item.CollectionID,&item.CollectionTitle);err!=nil { return BacklinkPage{},err }
        if len(page.Items)==pageSize {
            last:=page.Items[len(page.Items)-1]
            page.Next=last.RelationID+":"+last.RecordID
            break
        }
        page.Items=append(page.Items,item)
    }
    if err:=rows.Err();err!=nil { return BacklinkPage{},err }
    return page,rows.Close()
}
