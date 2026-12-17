package backend

import (
	"fmt"
	"testing"
)

func TestVisibleParticipants(t *testing.T){
	h:=responseHeaders{Available:true,From:[]string{"sender@example.invalid"},ReplyTo:[]string{"reply@example.invalid"},To:[]string{"recipient@example.invalid","recipient@example.invalid"},Cc:[]string{"copy@example.invalid"}}
	page:=visibleParticipants(h,"Sender <sender@example.invalid>")
	if page.Partial||len(page.Items)!=4||page.Items[0].Name!="Sender"||page.Items[1].Role!="replyTo"||page.Items[3].Role!="cc"{t.Fatalf("participants: %+v",page)}
	page=visibleParticipants(responseHeaders{},"Sender <sender@example.invalid>")
	if !page.Partial||len(page.Items)!=1{t.Fatalf("legacy: %+v",page)}
	for i:=range 30{h.To=append(h.To,fmt.Sprintf("person%d@example.invalid",i))}
	page=visibleParticipants(h,"sender@example.invalid")
	if !page.Partial||len(page.Items)!=participantLimit{t.Fatalf("limit: %+v",page)}
}
