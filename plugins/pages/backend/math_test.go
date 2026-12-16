package backend

import (
    "encoding/json"
    "fmt"
    "strings"
    "testing"
)

func TestMathValidationAndIndexedSource(t *testing.T) {
    first,second:=strings.Repeat("a",32),strings.Repeat("b",32)
    raw:=json.RawMessage(fmt.Sprintf(`{"version":1,"content":{"type":"doc","content":[{"type":"paragraph","attrs":{"blockId":%q},"content":[{"type":"text","text":"Area "},{"type":"inlineMath","attrs":{"latex":"x^2"}}]},{"type":"blockMath","attrs":{"blockId":%q,"latex":"\\frac{a}{b}"}}]}}`,first,second))
    if err:=ValidateContent(raw);err!=nil {t.Fatalf("math rejected: %v",err)}
    text,_,err:=searchDocumentText(raw)
    if err!=nil || !strings.Contains(text,"x^2") || !strings.Contains(text,"frac") {t.Fatalf("math missing in projection: %q, %v",text,err)}
    if err:=ValidateContent(json.RawMessage(`{"version":1,"content":{"type":"doc","content":[{"type":"inlineMath","attrs":{"latex":"x"}}]}}`));err==nil {t.Fatal("inline math accepted at doc root")}
    block:=func(attrs string, extra string)json.RawMessage {
        return json.RawMessage(`{"version":1,"content":{"type":"doc","content":[{"type":"blockMath","attrs":`+attrs+extra+`}]}}`)
    }
    for _, latex:=range []string{""," ","x\n2",strings.Repeat("x",513)} {
        attrs,_:=json.Marshal(map[string]string{"latex":latex})
        if ValidateContent(block(string(attrs),""))==nil {t.Fatalf("invalid latex accepted: %q",latex)}
    }
    for _, pair:=range []struct{attrs,extra string}{
        {`{"latex":"x","url":"https://example.com"}`,""},
        {`{"latex":"x"}`,`,"content":[{"type":"text","text":"untrusted"}]`},
        {`{"latex":"x"}`,`,"marks":[]`},
    } {
        if ValidateContent(block(pair.attrs,pair.extra))==nil {t.Fatalf("invalid math accepted: %s",pair.attrs)}
    }
}
