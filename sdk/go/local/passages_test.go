package local

import (
 "strings"
 "testing"
)

func TestFTSExpressionTreatsInputAsTerms(t *testing.T) {
	if got := FTSExpression("title:foo OR \"бар\"* (x)",false); got != `"title" OR "foo" OR "OR" OR "бар" OR "x"` {
		t.Fatal(got)
	}
	if got := FTSExpression("a b",true); got != `"a" AND "b"` { t.Fatal(got) }
}

func TestRelevantTextWindow(t *testing.T) {
	text := "xxxxxxxxxxxxxxxxxxxxxxxxxxxxxx Итог готов"
	got,partial := RelevantTextWindow(text,"итог",20)
	if !partial || len(got)>20 || !TextOK(got,20) || !strings.Contains(got,"Итог") { t.Fatalf("%q %t",got,partial) }
}

