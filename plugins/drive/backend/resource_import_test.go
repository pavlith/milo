package backend

import (
	"encoding/base64"
	"encoding/json"
	"strings"
	"testing"

	"github.com/pavlith/milo/sdk/go/protocol"
)

func TestPeerFileImportLifecycle(t *testing.T) {
	ctx := t.Context()
	s, err := Open(ctx, t.TempDir())
	must(t, err)
	defer s.Close()
	token := strings.Repeat("a", 32)
	call := func(req protocol.ResourceFileImportRequest) (protocol.IntegrationResult, error) {
		raw, err := json.Marshal(req)
		must(t, err)
		return importReferenceFile(s, ctx, raw)
	}
	data := []byte{137, 80, 78, 71, 13, 10, 26, 10}
	_, err = call(protocol.ResourceFileImportRequest{Phase: "begin", Token: token, Kind: "image", Name: "Image.png", MIME: "image/png", Size: len(data)})
	must(t, err)
	if _, err := call(protocol.ResourceFileImportRequest{Phase: "finish", Token: token}); err == nil { t.Fatal("partial upload published") }
	if _, err := call(protocol.ResourceFileImportRequest{Phase: "write", Token: token, Data: base64.StdEncoding.EncodeToString([]byte("not png!"))}); err == nil { t.Fatal("false raster signature accepted") }
	_, err = call(protocol.ResourceFileImportRequest{Phase: "write", Token: token, Data: base64.StdEncoding.EncodeToString(data)})
	must(t, err)
	reply, err := call(protocol.ResourceFileImportRequest{Phase: "finish", Token: token})
	must(t, err)
	var receipt protocol.ResourceFileImportReceipt
	must(t, protocol.Decode(reply.Value, &receipt))
	if !receipt.ValidFor(ID, "entry") || receipt.Ref.ID == token { t.Fatal("invalid receipt") }
	entry, err := s.Get(ctx, receipt.Ref.ID)
	must(t, err)
	if entry.Name != "Image.png" || entry.Size != len(data) || entry.Revision != 1 { t.Fatal(entry) }
	_, err = call(protocol.ResourceFileImportRequest{Phase: "cancel", Token: token})
	must(t, err)
	_, err = s.Get(ctx, receipt.Ref.ID)
	must(t, err)
}
