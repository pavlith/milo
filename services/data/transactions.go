package data

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/pavlith/milo/sdk/go/local"
)

const MaxTransactionCollections=16

type CollectionMutation struct {
	CollectionID string `json:"collectionId"`
	SchemaRevision int64 `json:"schemaRevision"`
	Operations []RecordMutation `json:"operations"`
}

type CollectionMutationResult struct {
	CollectionID string `json:"collectionId"`
	Results []RecordMutationResult `json:"results"`
}

// MutateCollections commits an owner-scoped, bounded transaction across
// multiple collections. Authorization and schema revisions are checked
// inside the transaction before executing any mutations.
func(s *Service) MutateCollections(ctx context.Context,owner string,batch []CollectionMutation)([]CollectionMutationResult,error){
	if !validOwner(owner)||len(batch)==0||len(batch)>MaxTransactionCollections{return nil,ErrInvalid}
	seen:=map[string]bool{}
	totalOps,totalBytes:=0,0
	for _,group:=range batch{
		if !local.ValidID(group.CollectionID)||seen[group.CollectionID]||group.SchemaRevision<1{return nil,ErrInvalid}
		seen[group.CollectionID]=true
		if err:=validateBatch(group.Operations);err!=nil{return nil,err}
		totalOps+=len(group.Operations)
		if totalOps>MaxBatchSize{return nil,ErrInvalid}
		for _,op:=range group.Operations{
			for id,value:=range op.Values{totalBytes+=len(id)+len(value)}
		}
		if totalBytes>MaxBatchBytes{return nil,ErrRecordSize}
	}
	s.mu.RLock()
	defer s.mu.RUnlock()
	if !s.running(){return nil,ErrUnavailable}
	out:=make([]CollectionMutationResult,0,len(batch))
	err:=local.Transaction(ctx,s.db,func(tx *sql.Tx)error{
		schemas:=make([]CollectionSchema,len(batch))
		for i,group:=range batch{
			schema,err:=schemaInTx(ctx,tx,owner,group.CollectionID)
			if err!=nil{return err}
			if schema.Collection.Revision!=group.SchemaRevision{return ErrRevision}
			schemas[i]=schema
		}
		size:=0
		for i,group:=range batch{
			table,err:=tableName(group.CollectionID)
			if err!=nil{return err}
			results:=make([]RecordMutationResult,0,len(group.Operations))
			for j,op:=range group.Operations{
				result,err:=applyRecordMutation(ctx,tx,table,schemas[i].Fields,op)
				if err!=nil{return fmt.Errorf("collection %d mutation %d: %w",i,j,err)}
				if result.Record!=nil{
					for id,value:=range result.Record.Values{size+=len(id)+len(value)}
					if size>MaxBatchBytes{return ErrRecordSize}
				}
				results=append(results,result)
			}
			out=append(out,CollectionMutationResult{CollectionID:group.CollectionID,Results:results})
		}
		return nil
	})
	if err!=nil{return nil,err}
	return out,nil
}
