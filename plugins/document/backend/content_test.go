package backend

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestContentEnvelope(t *testing.T) {
	id := strings.Repeat("a", 32)
	valid := `{"version":1,"content":{"type":"doc","content":[{"type":"paragraph","attrs":{"blockId":"`+id+`"},"content":[{"type":"resourceReference","attrs":{"uri":"milo://example.notes/block/abc","label":"A"}},{"type":"text","text":"Hello","marks":[{"type":"bold"}]}]},{"type":"futureCollection","attrs":{"config":{"filter":[1,true,null]}}}]}}`
	for _, input := range []string{empty, valid} {
		must(t, ValidateContent(json.RawMessage(input)))
	}
	for _, input := range []string{
		`{"version":2,"content":{"type":"doc"}}`,
		`{"version":1,"version":1,"content":{"type":"doc"}}`,
		`{"version":1,"content":{"type":"doc","attrs":{"__proto__":{}}}}`,
		`{"version":1,"content":{"type":"doc","content":[{"type":"text"}]}}`,
		`{"version":1,"content":{"type":"doc","content":[{"type":"paragraph","attrs":{"blockId":"bad"}}]}}`,
		`{"version":1,"content":{"type":"doc","content":[{"type":"paragraph","attrs":{"blockId":"`+id+`"}},{"type":"heading","attrs":{"blockId":"`+id+`"}}]}}`,
		`{"version":1,"content":{"type":"doc","content":[{"type":"resourceReference","attrs":{"uri":"https://example.test","label":"A"}}]}}`,
		`{"version":1,"content":{"type":"doc","attrs":{"n":1e999}}}`,
		empty + " {}",
		strings.Repeat(" ", MaxContentBytes+1),
		`{"version":1,"content":{"type":"doc","attrs":{"nested":` + strings.Repeat("[", 70) + "0" + strings.Repeat("]", 70) + "}}}",
	} {
		if err := ValidateContent(json.RawMessage(input)); err == nil {
			t.Fatalf("invalid content accepted: %.160s", input)
		}
	}
}
