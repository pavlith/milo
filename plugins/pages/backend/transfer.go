package backend

import (
	"bytes"
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"strings"
	"time"

	"github.com/pavlith/milo/sdk/go/local"
"github.com/pavlith/milo/sdk/go/protocol"
)

const (
	WriteChunkBytes = 4096
	ReadChunkBytes  = 32768
	maxDrafts       = 4
	draftLifetime   = 10 * time.Minute
)

type BeginWrite struct {
 TemplateMetadata bool `json:"templateMetadata,omitempty"`
 TemplateCollection string `json:"templateCollection,omitempty"`
 CollectionRevision int `json:"collectionRevision,omitempty"`
	Transfer string `json:"transfer"`
	Ref
	Title  string `json:"title"`
	Size   int    `json:"size"`
	SHA256 string `json:"sha256"`
	Recovery bool `json:"recovery,omitempty"`
	Previous string `json:"previous,omitempty"`
}

type WriteChunk struct {
	Transfer string `json:"transfer"`
	Offset   int    `json:"offset"`
	Data     string `json:"data"`
}

type TransferID struct {
	Transfer string `json:"transfer"`
}

type draft struct {
	header BeginWrite
	body   []byte
	touch  time.Time
}

// Called with the store mutex held. No background goroutine is needed.
func (s *Store) prune(now time.Time) {
	for id, d := range s.drafts {
		if now.Sub(d.touch) >= draftLifetime {
			delete(s.drafts, id)
		}
	}
}

// Begin starts an activation-local transfer. An identical begin can be
// retried after a lost reply. Final revision validation occurs in Save.
func (s *Store) Begin(ctx context.Context, req BeginWrite) error {
	if req.TemplateCollection!="" && (req.Recovery||!validCollectionRevision(Ref{ID:req.TemplateCollection,Revision:req.CollectionRevision})||req.Revision<1) {return local.Invalid()}
 if req.TemplateMetadata&&req.TemplateCollection==""{return local.Invalid()}
 if req.TemplateCollection==""&&req.CollectionRevision!=0{return local.Invalid()}
 if !req.Recovery { req.Title = strings.TrimSpace(req.Title) }
	validHeader := validSaveHeader(req.Ref, req.Title)
	if req.Recovery { validHeader = validRecoveryHeader(req.Ref, req.Title) }
	digest, err := hex.DecodeString(req.SHA256)
	if !local.ValidID(req.Transfer) || !validHeader ||
		req.Size < 1 || req.Size > MaxContentBytes || err != nil ||
		len(digest) != sha256.Size || hex.EncodeToString(digest) != req.SHA256 {
		return local.Invalid()
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return local.Unavailable()
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	now := time.Now()
	s.prune(now)
	if d := s.drafts[req.Transfer]; d != nil {
		if d.header != req {
			return local.Invalid()
		}
		d.touch = now
		return nil
	}
	if len(s.drafts) >= maxDrafts {
		return local.Unavailable()
	}
	if req.Recovery {
		if req.Previous != "" && !local.ValidID(req.Previous) { return local.Invalid() }
	} else if req.TemplateCollection!="" {
 if req.Previous!="" {return local.Invalid()}
 t,err:=s.GetTemplate(ctx,TemplateRef{Ref:Ref{ID:req.TemplateCollection,Revision:req.CollectionRevision},TemplateID:req.ID});if err!=nil{return err};if t==nil||t.Revision!=req.Revision{return local.Unavailable()}
 } else {
		if req.Previous != "" { return local.Invalid() }
		item, err := s.Metadata(ctx, req.ID)
		if err != nil { return err }
		if (item == nil && req.Revision != 0) || (item != nil && item.Revision != req.Revision) { return local.Unavailable() }
	}
	s.drafts[req.Transfer] = &draft{header: req, body: make([]byte, 0, req.Size), touch: now}
	return nil
}

func (s *Store) Write(ctx context.Context, req WriteChunk) error {
	if !local.ValidID(req.Transfer) || req.Offset < 0 || len(req.Data) > base64.StdEncoding.EncodedLen(WriteChunkBytes) {
		return local.Invalid()
	}
	chunk, err := base64.StdEncoding.Strict().DecodeString(req.Data)
	if err != nil || len(chunk) == 0 || len(chunk) > WriteChunkBytes ||
		base64.StdEncoding.EncodeToString(chunk) != req.Data {
		return local.Invalid()
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return local.Unavailable()
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	now := time.Now()
	s.prune(now)
	d := s.drafts[req.Transfer]
	if d == nil {
		return local.Unavailable()
	}
	if req.Offset > len(d.body) || req.Offset > d.header.Size-len(chunk) {
		return local.Invalid()
	}
	if req.Offset < len(d.body) {
		// Exact retransmissions are safe; overlapping writes never replace bytes.
		if len(chunk) > len(d.body)-req.Offset || !bytes.Equal(d.body[req.Offset:req.Offset+len(chunk)], chunk) {
			return local.Invalid()
		}
	} else {
		d.body = append(d.body, chunk...)
	}
	d.touch = now
	return nil
}

// Commit checks completeness, checksum and the current database revision.
// A complete attempt consumes the draft. Reload after an ambiguous reply.
func (s *Store) Commit(ctx context.Context, req TransferID) error {
	if !local.ValidID(req.Transfer) {
		return local.Invalid()
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return local.Unavailable()
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	s.prune(time.Now())
	d := s.drafts[req.Transfer]
	if d == nil {
		return local.Unavailable()
	}
	if len(d.body) != d.header.Size {
		return local.Invalid()
	}
	delete(s.drafts, req.Transfer)
	digest := sha256.Sum256(d.body)
	if hex.EncodeToString(digest[:]) != d.header.SHA256 {
		return local.Invalid()
	}
	if d.header.TemplateMetadata {
 var settings TemplateSaveRequest
 if protocol.Decode(json.RawMessage(d.body),&settings)!=nil||settings.ID!=d.header.TemplateCollection||settings.Revision!=d.header.CollectionRevision||settings.TemplateID!=d.header.ID||settings.TemplateRevision!=d.header.Revision||strings.TrimSpace(settings.Title)!=d.header.Title{return local.Invalid()}
 return s.SaveTemplate(ctx,settings)
 }
 if d.header.TemplateCollection!="" {return s.SaveTemplateBody(ctx,d.header,json.RawMessage(d.body))}
 if d.header.Recovery { return s.saveRecovery(ctx, d.header, json.RawMessage(d.body)) }
	return s.Save(ctx, SaveRequest{Ref: d.header.Ref, Title: d.header.Title, Content: json.RawMessage(d.body)})
}

func (s *Store) Cancel(ctx context.Context, req TransferID) error {
	if !local.ValidID(req.Transfer) {
		return local.Invalid()
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.closed {
		return local.Unavailable()
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	s.prune(time.Now())
	delete(s.drafts, req.Transfer)
	return nil
}

type ReadHeader struct {
	Summary
	Size int `json:"size"`
}

func (s *Store) ReadHeader(ctx context.Context, id string) (*ReadHeader, error) {
	if !local.ValidID(id) {
		return nil, local.Invalid()
	}
	var h ReadHeader
	err := s.QueryRowContext(ctx, "SELECT "+columns+",length(CAST(content AS BLOB)) FROM documents WHERE id=? AND deleted=0", id).
		Scan(append(summaryArgs(&h.Summary), &h.Size)...)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if h.Size < 1 || h.Size > MaxContentBytes {
		return nil, local.Invalid()
	}
	return &h, nil
}

type ReadRequest struct {
	Ref
	Offset int `json:"offset"`
}

type ReadReply struct {
	Ref
	Offset int    `json:"offset"`
	Size   int    `json:"size"`
	Data   string `json:"data"`
}

// Read checks the revision for every chunk. Byte slicing and base64 keep
// UTF-8 boundaries and JSON escaping independent of the transport.
func (s *Store) Read(ctx context.Context, req ReadRequest) (ReadReply, error) {
	if !local.ValidID(req.ID) || req.Revision < 1 || req.Offset < 0 || req.Offset >= MaxContentBytes {
		return ReadReply{}, local.Invalid()
	}
	reply := ReadReply{Ref: req.Ref, Offset: req.Offset}
	var chunk []byte
	err := s.QueryRowContext(ctx, `SELECT length(CAST(content AS BLOB)),substr(CAST(content AS BLOB),?,?)
 FROM documents WHERE id=? AND revision=? AND deleted=0`, req.Offset+1, ReadChunkBytes, req.ID, req.Revision).
		Scan(&reply.Size, &chunk)
	if errors.Is(err, sql.ErrNoRows) {
		return ReadReply{}, local.Unavailable()
	}
	if err != nil {
		return ReadReply{}, err
	}
	if reply.Size > MaxContentBytes || req.Offset >= reply.Size || len(chunk) != min(ReadChunkBytes, reply.Size-req.Offset) {
		return ReadReply{}, local.Invalid()
	}
	reply.Data = base64.StdEncoding.EncodeToString(chunk)
	return reply, nil
}
