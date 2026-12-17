package backend

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"net/mail"

	"github.com/pavlith/milo/sdk/go/protocol"
)

type messageParticipant struct {
	Role string `json:"role"`
	Email string `json:"email"`
	Name string `json:"name,omitempty"`
}

type participantPage struct {
	Items []messageParticipant `json:"items"`
	Partial bool `json:"partial"`
}

const participantLimit=16

// Header assertions are not verified identities. Only visible roles are
// projected; never derive recipients from message text or expose Bcc.
func visibleParticipants(h responseHeaders,sender string) participantPage {
	page:=participantPage{Items:[]messageParticipant{},Partial:!h.Available}
	seen:=map[string]bool{}
	add:=func(role,email,name string){
		parsed,err:=mail.ParseAddress(email)
		if err!=nil||parsed.Address!=email||!validEnvelopeAddress(email){page.Partial=true;return}
		key:=role+"\x00"+recipientKey(email)
		if seen[key]{return}
		seen[key]=true
		if len(page.Items)>=participantLimit{page.Partial=true;return}
		page.Items=append(page.Items,messageParticipant{Role:role,Email:email,Name:boundedUTF8(mailHeader(name),120)})
	}
	var fromName,fromEmail string
	if parsed,err:=mail.ParseAddress(sender);err==nil{fromName,fromEmail=parsed.Name,parsed.Address}
	if len(h.From)==0&&fromEmail!=""{add("from",fromEmail,fromName)}
	for _,group:=range []struct{role string;addresses []string}{{"from",h.From},{"replyTo",h.ReplyTo},{"to",h.To},{"cc",h.Cc}}{
		for _,email:=range group.addresses{
			name:=""
			if group.role=="from"&&email==fromEmail{name=fromName}
			add(group.role,email,name)
		}
	}
	return page
}

func messageParticipants(current func()(*Store,error))func(context.Context,json.RawMessage)(any,error){
	return func(ctx context.Context,raw json.RawMessage)(any,error){
		var req contentRef
		if protocol.Decode(raw,&req)!=nil||!req.valid(){return nil,invalidInput()}
		s,err:=current();if err!=nil{return nil,err}
		var sender,headers string
		err=s.db.QueryRowContext(ctx,`SELECT m.sender,COALESCE(mm.response_headers,'') FROM messages m
			JOIN folders f ON f.id=m.folder_id LEFT JOIN imap_accounts a ON a.account_id=f.account_id
			LEFT JOIN message_mime mm ON mm.message_id=m.id
			WHERE m.id=? AND m.folder_id=? AND COALESCE(a.reset_inbox,0)=0`,req.ID,req.FolderID).Scan(&sender,&headers)
		if errors.Is(err,sql.ErrNoRows){return nil,ErrMessageStale}
		if err!=nil{return nil,err}
		var h responseHeaders
		if json.Unmarshal([]byte(headers),&h)!=nil{h=responseHeaders{}}
		return visibleParticipants(h,sender),nil
	}
}
