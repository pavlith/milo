package backend

import (
    "context"
    "database/sql"
    "errors"
    "strings"
    "time"
    "unicode"

    "github.com/pavlith/milo/sdk/go/local"
)

// Directed, typed relations are separate from scalar reference cells.
// Composite foreign keys enforce both ends' collection ownership even
// if a caller bypasses the normal mutation path.
const collectionLinkSchema = `
CREATE TABLE collection_relations (
 id TEXT PRIMARY KEY NOT NULL,
 collection_id TEXT NOT NULL REFERENCES collections(id),
 target_collection_id TEXT NOT NULL REFERENCES collections(id),
 name TEXT NOT NULL,
 name_key TEXT NOT NULL,
 cardinality TEXT NOT NULL CHECK(cardinality IN ('one','many')),
 revision INTEGER NOT NULL CHECK(revision>0),
 deleted INTEGER NOT NULL DEFAULT 0 CHECK(deleted IN (0,1)),
 UNIQUE(collection_id,id,target_collection_id)
);
CREATE UNIQUE INDEX collection_relation_name ON collection_relations(collection_id,name_key) WHERE deleted=0;
CREATE INDEX collection_relation_target ON collection_relations(target_collection_id,deleted,collection_id);
CREATE TABLE collection_record_links (
 collection_id TEXT NOT NULL,
 relation_id TEXT NOT NULL,
 record_id TEXT NOT NULL,
 target_collection_id TEXT NOT NULL,
 target_record_id TEXT NOT NULL,
 PRIMARY KEY(relation_id,record_id,target_record_id),
 CHECK(record_id<>target_record_id),
 FOREIGN KEY(collection_id,relation_id,target_collection_id) REFERENCES collection_relations(collection_id,id,target_collection_id),
 FOREIGN KEY(collection_id,record_id) REFERENCES collection_records(collection_id,id),
 FOREIGN KEY(target_collection_id,target_record_id) REFERENCES collection_records(collection_id,id)
);
CREATE INDEX collection_link_target ON collection_record_links(target_collection_id,target_record_id,collection_id,record_id);
CREATE INDEX collection_link_source ON collection_record_links(collection_id,record_id,relation_id);
`

const maxCollectionRelations = 16
const maxRelationTargets = 32

type CollectionRelation struct {
    Ref
    Name string `json:"name"`
    TargetCollectionID string `json:"targetCollectionId"`
    Cardinality string `json:"cardinality"`
}
type RelationSaveRequest struct {
    Ref
    RelationID string `json:"relationId"`
    RelationRevision int `json:"relationRevision"`
    Name string `json:"name"`
    TargetCollectionID string `json:"targetCollectionId"`
    Cardinality string `json:"cardinality"`
}
type RelationDeleteRequest struct {
    Ref
    RelationID string `json:"relationId"`
    RelationRevision int `json:"relationRevision"`
}
type RelationLinksRequest struct {
    Ref
    RelationID string `json:"relationId"`
    RecordID string `json:"recordId"`
}
type RelationLinksWrite struct {
    RelationLinksRequest
    RecordRevision int `json:"recordRevision"`
    TargetIDs []string `json:"targetIds"`
}

func liveCollection(ctx context.Context, tx *sql.Tx, id string) error {
    var exists bool
    if err:=tx.QueryRowContext(ctx,"SELECT EXISTS(SELECT 1 FROM collections WHERE id=? AND deleted=0)",id).Scan(&exists);err!=nil { return err }
    if !exists { return local.Unavailable() }
    return nil
}
func liveRecord(ctx context.Context, tx *sql.Tx, collection, id string) error {
    var exists bool
    if err:=tx.QueryRowContext(ctx,"SELECT EXISTS(SELECT 1 FROM collection_records WHERE collection_id=? AND id=? AND deleted=0)",collection,id).Scan(&exists);err!=nil { return err }
    if !exists { return local.Unavailable() }
    return nil
}
func readRelation(ctx context.Context, tx *sql.Tx, collection,id string) (CollectionRelation,error) {
    var item CollectionRelation
    err:=tx.QueryRowContext(ctx,`SELECT id,revision,name,target_collection_id,cardinality FROM collection_relations
 WHERE collection_id=? AND id=? AND deleted=0`,collection,id).Scan(&item.ID,&item.Revision,&item.Name,&item.TargetCollectionID,&item.Cardinality)
    if errors.Is(err,sql.ErrNoRows) { return item,local.Unavailable() }
    return item,err
}

func (s *Store) SaveRelation(ctx context.Context, req RelationSaveRequest) error {
    name:=strings.TrimSpace(req.Name)
    if !validCollectionRevision(req.Ref) || !local.ValidID(req.RelationID) || req.RelationRevision<0 ||
        !local.ValidID(req.TargetCollectionID) || name=="" || !local.TextOK(name,120) || strings.ContainsFunc(name,unicode.IsControl) ||
        (req.Cardinality!="one" && req.Cardinality!="many") { return local.Invalid() }
    return local.Transaction(ctx,s.DB,func(tx *sql.Tx) error {
        if err:=bumpCollection(ctx,tx,req.Ref);err!=nil { return err }
        if err:=liveCollection(ctx,tx,req.TargetCollectionID);err!=nil { return err }
        var duplicate bool
        if err:=tx.QueryRowContext(ctx,`SELECT EXISTS(SELECT 1 FROM collection_relations
 WHERE collection_id=? AND name_key=? AND deleted=0 AND id<>?)`,req.ID,strings.ToLower(name),req.RelationID).Scan(&duplicate);err!=nil { return err }
        if duplicate { return local.Invalid() }
        if req.RelationRevision==0 {
            var count int
            if err:=tx.QueryRowContext(ctx,"SELECT count(*) FROM collection_relations WHERE collection_id=? AND deleted=0",req.ID).Scan(&count);err!=nil { return err }
            if count>=maxCollectionRelations { return local.Invalid() }
            return local.Changed(tx.ExecContext(ctx,`INSERT INTO collection_relations(id,collection_id,target_collection_id,name,name_key,cardinality,revision)
 VALUES(?,?,?,?,?,?,1) ON CONFLICT(id) DO NOTHING`,req.RelationID,req.ID,req.TargetCollectionID,name,strings.ToLower(name),req.Cardinality))
        }
        // Target and cardinality are immutable. Renaming never rewrites links.
        return local.Changed(tx.ExecContext(ctx,`UPDATE collection_relations SET name=?,name_key=?,revision=revision+1
 WHERE collection_id=? AND id=? AND revision=? AND target_collection_id=? AND cardinality=? AND deleted=0`,
            name,strings.ToLower(name),req.ID,req.RelationID,req.RelationRevision,req.TargetCollectionID,req.Cardinality))
    })
}
func (s *Store) ListRelations(ctx context.Context, ref Ref) ([]CollectionRelation,error) {
    if !validCollectionRevision(ref) { return nil,local.Invalid() }
    tx,err:=s.BeginTx(ctx,&sql.TxOptions{ReadOnly:true})
    if err!=nil { return nil,err }
    defer tx.Rollback()
    if err:=checkCollectionRevision(ctx,tx,ref);err!=nil { return nil,err }
    rows,err:=tx.QueryContext(ctx,`SELECT id,revision,name,target_collection_id,cardinality FROM collection_relations
 WHERE collection_id=? AND deleted=0 ORDER BY name_key,id LIMIT ?`,ref.ID,maxCollectionRelations+1)
    if err!=nil { return nil,err }
    defer rows.Close()
    items:=[]CollectionRelation{}
    for rows.Next() {
        var item CollectionRelation
        if err:=rows.Scan(&item.ID,&item.Revision,&item.Name,&item.TargetCollectionID,&item.Cardinality);err!=nil { return nil,err }
        items=append(items,item)
    }
    if err:=rows.Err();err!=nil { return nil,err }
    if len(items)>maxCollectionRelations { return nil,local.Invalid() }
    return items,rows.Close()
}
func (s *Store) DeleteRelation(ctx context.Context,req RelationDeleteRequest) error {
    if !validCollectionRevision(req.Ref) || !local.ValidID(req.RelationID) || req.RelationRevision<1 { return local.Invalid() }
    return local.Transaction(ctx,s.DB,func(tx *sql.Tx) error {
        if err:=bumpCollection(ctx,tx,req.Ref);err!=nil { return err }
        if err:=local.Changed(tx.ExecContext(ctx,`UPDATE collection_relations SET name='',name_key='',deleted=1,revision=revision+1
 WHERE collection_id=? AND id=? AND revision=? AND deleted=0`,req.ID,req.RelationID,req.RelationRevision));err!=nil { return err }
        _,err:=tx.ExecContext(ctx,"DELETE FROM collection_record_links WHERE collection_id=? AND relation_id=?",req.ID,req.RelationID)
        return err
    })
}
func validRelationRead(req RelationLinksRequest) bool {
    return validCollectionRevision(req.Ref) && local.ValidID(req.RelationID) && local.ValidID(req.RecordID)
}
func (s *Store) ReadRelationLinks(ctx context.Context, req RelationLinksRequest) ([]string,error) {
    if !validRelationRead(req) { return nil,local.Invalid() }
    tx,err:=s.BeginTx(ctx,&sql.TxOptions{ReadOnly:true})
    if err!=nil { return nil,err }
    defer tx.Rollback()
    if err:=checkCollectionRevision(ctx,tx,req.Ref);err!=nil { return nil,err }
    if err:=liveRecord(ctx,tx,req.ID,req.RecordID);err!=nil { return nil,err }
    relation,err:=readRelation(ctx,tx,req.ID,req.RelationID)
    if err!=nil { return nil,err }
    rows,err:=tx.QueryContext(ctx,`SELECT target_record_id FROM collection_record_links
 WHERE collection_id=? AND record_id=? AND relation_id=? ORDER BY target_record_id LIMIT ?`,req.ID,req.RecordID,req.RelationID,maxRelationTargets+1)
    if err!=nil { return nil,err }
    defer rows.Close()
    items:=[]string{}
    for rows.Next() {
        var id string
        if err:=rows.Scan(&id);err!=nil { return nil,err }
        items=append(items,id)
    }
    if err:=rows.Err();err!=nil { return nil,err }
    if len(items)>maxRelationTargets || (relation.Cardinality=="one" && len(items)>1) { return nil,local.Invalid() }
    return items,rows.Close()
}

// Replace the complete target set of exactly one relation cell. No partial
// writes, implicit coercion, duplicate targets or links to deleted rows.
func (s *Store) SaveRelationLinks(ctx context.Context, req RelationLinksWrite) error {
    if !validRelationRead(req.RelationLinksRequest) || req.RecordRevision<1 || req.TargetIDs==nil || len(req.TargetIDs)>maxRelationTargets { return local.Invalid() }
    seen:=map[string]bool{}
    for _,id:=range req.TargetIDs {
        if !local.ValidID(id) || id==req.RecordID || seen[id] { return local.Invalid() }
        seen[id]=true
    }
    return local.Transaction(ctx,s.DB,func(tx *sql.Tx) error {
        if err:=bumpCollection(ctx,tx,req.Ref);err!=nil { return err }
        relation,err:=readRelation(ctx,tx,req.ID,req.RelationID)
        if err!=nil { return err }
        if relation.Cardinality=="one" && len(req.TargetIDs)>1 { return local.Invalid() }
        if err:=liveCollection(ctx,tx,relation.TargetCollectionID);err!=nil { return err }
        for _,id:=range req.TargetIDs {
            if err:=liveRecord(ctx,tx,relation.TargetCollectionID,id);err!=nil { return err }
        }
        if err:=local.Changed(tx.ExecContext(ctx,`UPDATE collection_records SET revision=revision+1,updated=?
 WHERE collection_id=? AND id=? AND revision=? AND deleted=0`,time.Now().UnixMilli(),req.ID,req.RecordID,req.RecordRevision));err!=nil { return err }
        if _,err:=tx.ExecContext(ctx,"DELETE FROM collection_record_links WHERE collection_id=? AND record_id=? AND relation_id=?",req.ID,req.RecordID,req.RelationID);err!=nil { return err }
        for _,id:=range req.TargetIDs {
            if _,err:=tx.ExecContext(ctx,`INSERT INTO collection_record_links(collection_id,relation_id,record_id,target_collection_id,target_record_id)
 VALUES(?,?,?,?,?)`,req.ID,req.RelationID,req.RecordID,relation.TargetCollectionID,id);err!=nil { return err }
        }
        return nil
    })
}

// A deleted target must invalidate source snapshots. Advance each affected
// live source collection once, including sources in other collections;
// the caller has already advanced the collection being deleted/edited.
func removeRecordLinks(ctx context.Context,tx *sql.Tx,collection,record string) error {
    now:=time.Now().UnixMilli()
    if _,err:=tx.ExecContext(ctx,`UPDATE collections SET revision=revision+1,updated=?
 WHERE deleted=0 AND id<>? AND id IN (SELECT collection_id FROM collection_record_links WHERE target_record_id=?)`,now,collection,record);err!=nil { return err }
    if _,err:=tx.ExecContext(ctx,`UPDATE collection_records SET revision=revision+1,updated=?
 WHERE deleted=0 AND id IN (SELECT record_id FROM collection_record_links WHERE target_record_id=?)`,now,record);err!=nil { return err }
    _,err:=tx.ExecContext(ctx,"DELETE FROM collection_record_links WHERE record_id=? OR target_record_id=?",record,record)
    return err
}
func removeCollectionLinks(ctx context.Context,tx *sql.Tx,collection string) error {
    now:=time.Now().UnixMilli()
    if _,err:=tx.ExecContext(ctx,`UPDATE collections SET revision=revision+1,updated=?
 WHERE deleted=0 AND id<>? AND id IN (SELECT collection_id FROM collection_relations WHERE target_collection_id=? AND deleted=0)`,now,collection,collection);err!=nil { return err }
    if _,err:=tx.ExecContext(ctx,`UPDATE collection_records SET revision=revision+1,updated=?
 WHERE deleted=0 AND collection_id<>? AND id IN (SELECT record_id FROM collection_record_links WHERE target_collection_id=?)`,now,collection,collection);err!=nil { return err }
    if _,err:=tx.ExecContext(ctx,"DELETE FROM collection_record_links WHERE collection_id=? OR target_collection_id=?",collection,collection);err!=nil { return err }
    _,err:=tx.ExecContext(ctx,`UPDATE collection_relations SET name='',name_key='',deleted=1,revision=revision+1
 WHERE deleted=0 AND (collection_id=? OR target_collection_id=?)`,collection,collection)
    return err
}
