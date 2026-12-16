package backend

import (
	"encoding/json"
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/pavlith/milo/sdk/go/protocol"
)

func TestSearchDocumentText(t *testing.T){
	raw:=json.RawMessage(`{"version":1,"content":{"type":"doc","content":[{"type":"paragraph","attrs":{"private":"DO_NOT_INDEX"},"content":[{"type":"text","text":"Hello"},{"type":"text","text":" world"}]},{"type":"paragraph","content":[{"type":"text","text":"Привет"}]}]}}`)
	text,partial,err:=searchDocumentText(raw)
	if err!=nil||partial||text!="Hello world Привет"{t.Fatalf("%q %v %v",text,partial,err)}
	raw=json.RawMessage(`{"version":1,"content":{"type":"doc","content":[{"type":"paragraph","content":[{"type":"text","text":"`+strings.Repeat("界",12000)+`"}]}]}}`)
	text,partial,err=searchDocumentText(raw)
	if err!=nil||!partial||len(text)>protocol.MaxSearchContentBytes||!utf8.ValidString(text){t.Fatalf("bounded text: %d %v %v",len(text),partial,err)}
}
