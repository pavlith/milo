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
	"image"
	_ "image/gif"
	_ "image/jpeg"
	"image/png"
	"net/http"
	"net/url"
	"slices"
	"strings"

	"github.com/pavlith/milo/sdk/go/protocol"
)

const (
	maxInlineImages = 4
	maxInlinePixels = 8 * 1024 * 1024
	maxInlineDimension = 4096
	maxInlinePreviewDimension = 512
)

func parseCIDURL(raw string) string {
	scheme, value, ok := strings.Cut(strings.TrimSpace(raw), ":")
	if !ok || !strings.EqualFold(scheme, "cid") {
		return ""
	}
	value, err := url.PathUnescape(value)
	if err != nil {
		return ""
	}
	return cleanMessageIdentifier(value)
}

func inlineRaster(media string) bool {
	// Use only the standard library's bounded, decoded raster formats.
	// WebP and BMP remain downloadable, but not embedded yet.
	return protocol.RasterMedia(media) && (media == "image/png" || media == "image/jpeg" || media == "image/gif")
}

// Resolve only unambiguous Content-IDs within this message's own MIME tree.
// A duplicate anywhere in the described tree invalidates that identifier.
func inlineCandidates(parts []mimePart) map[string]string {
	result := make(map[string]string)
	counts := make(map[string]int)
	for _, part := range parts {
		if part.ContentID != "" {
			counts[part.ContentID]++
		}
	}
	for _, part := range parts {
		if counts[part.ContentID] != 1 || !part.Attachment || !part.Inline ||
			!inlineRaster(part.MediaType) || !part.HasEncodedSize || part.EncodedSize == 0 ||
			part.EncodedSize > 2*protocol.MaxResourceMediaBytes {
			continue
		}
		if _, ok := parseMIMESection(part.Section); ok {
			result[part.ContentID] = part.Section
		}
	}
	return result
}

// Decode the actual raster and regenerate a static PNG. Never serve original
// attachment bytes as an HTML URL. Limit pixels before decoding, then reduce
// preview dimensions until the encoded PNG fits a single media-sized block.
func inlinePNG(data []byte, media string) ([]byte, error) {
	if len(data) == 0 || len(data) > protocol.MaxResourceMediaBytes || !inlineRaster(media) || http.DetectContentType(data) != media {
		return nil, ErrMailContent
	}
	cfg, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil || cfg.Width < 1 || cfg.Height < 1 ||
		cfg.Width > maxInlineDimension || cfg.Height > maxInlineDimension ||
		cfg.Width*cfg.Height > maxInlinePixels {
		return nil, ErrMailContentLimit
	}
	src, actual, err := image.Decode(bytes.NewReader(data))
	if err != nil || actual != format {
		return nil, ErrMailContent
	}
	bounds := src.Bounds()
	if bounds.Dx() < 1 || bounds.Dy() < 1 ||
		bounds.Dx() > cfg.Width || bounds.Dy() > cfg.Height {
		return nil, ErrMailContent
	}
	for edge := maxInlinePreviewDimension; edge >= 32; edge /= 2 {
		w, h := bounds.Dx(), bounds.Dy()
		if longest := max(w,h); longest > edge {
			w, h = max(1,w*edge/longest), max(1,h*edge/longest)
		}
		dst := image.NewNRGBA(image.Rect(0,0,w,h))
		for y:=0;y<h;y++ {
			for x:=0;x<w;x++ {
				dst.Set(x,y,src.At(bounds.Min.X+x*bounds.Dx()/w,bounds.Min.Y+y*bounds.Dy()/h))
			}
		}
		var out bytes.Buffer
		if err:=png.Encode(&out,dst);err!=nil {return nil,ErrMailContent}
		if out.Len() <= protocol.MaxResourceMediaChunk {
			return out.Bytes(),nil
		}
	}
	return nil,ErrMailContentLimit
}

type inlineImageRequest struct {
	contentRef
	Section string `json:"section"`
}

type inlineImageReply struct {
	Section string `json:"section"`
	Data string `json:"data"`
}

func inlineImageData(current func()(*Store,error))func(context.Context,json.RawMessage)(any,error){
	return func(ctx context.Context,input json.RawMessage)(any,error){
		var req inlineImageRequest
		if protocol.Decode(input,&req)!=nil || !req.valid(){return nil,invalidInput()}
		if _,ok:=parseMIMESection(req.Section);!ok{return nil,invalidInput()}
		s,err:=current()
		if err!=nil{return nil,err}
		return s.readInlineImage(ctx,req)
	}
}

// A local-only read. Cache misses do not start network work; the user may
// explicitly prepare the corresponding attachment using the existing job.
func (s *Store) readInlineImage(ctx context.Context, req inlineImageRequest)(*inlineImageReply,error){
	var raw,partsJSON,media,digest string
	var data []byte
	err:=s.db.QueryRowContext(ctx,`SELECT mm.html_preview,mm.parts_json,a.mime,a.digest,a.content
		FROM message_attachments a JOIN messages m ON m.id=a.message_id
		JOIN folders f ON f.id=m.folder_id JOIN imap_accounts i ON i.account_id=f.account_id
		JOIN message_mime mm ON mm.message_id=m.id
		WHERE m.id=? AND f.id=? AND a.section=? AND i.reset_inbox=0
		AND mm.malformed=0 AND mm.structure_truncated=0 AND length(a.content)<=?`,
		req.ID,req.FolderID,req.Section,protocol.MaxResourceMediaBytes).
		Scan(&raw,&partsJSON,&media,&digest,&data)
	if errors.Is(err,sql.ErrNoRows){return nil,nil}
	if err!=nil{return nil,err}
	var parts []mimePart
	if json.Unmarshal([]byte(partsJSON),&parts)!=nil{return nil,nil}
	safe:=sanitizeMailHTMLWithCID(raw,parts)
	if !slices.Contains(safe.InlineSections,req.Section){return nil,nil}
	matches:=false
	for _,part:=range parts{
		if part.Section==req.Section && part.MediaType==media {matches=true;break}
	}
	sum:=sha256.Sum256(data)
	if !matches || hex.EncodeToString(sum[:])!=digest{return nil,nil}
	preview,err:=inlinePNG(data,media)
	if err!=nil{return nil,nil}
	if err:=ctx.Err();err!=nil{return nil,err}
	return &inlineImageReply{Section:req.Section,Data:base64.StdEncoding.EncodeToString(preview)},nil
}
