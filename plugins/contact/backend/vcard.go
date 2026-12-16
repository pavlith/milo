package backend

import (
	"context"
	"database/sql"
	"encoding/base64"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/pavlith/milo/sdk/go/local"
	"github.com/pavlith/milo/sdk/go/protocol"
)

// vCard is an interchange format, not a complete database backup.
const maxVCardBytes = 4 << 20
const maxVCards = 1000
const vcardLifetime = 5 * time.Minute

type vcardBuffer struct {
	token string
	data []byte
	expires time.Time
}
type vcardRequest struct {
	Command string
	Token string
	Offset int
	Data string
}
type vcardResult struct {
	Count int `json:"count"`
	Next int `json:"next"`
}
type vcardPrepared struct {
	Token string `json:"token"`
	Count int `json:"count"`
}

func (s *Store) ImportVCard(ctx context.Context, req vcardRequest) (vcardResult, error) {
	var out vcardResult
	if !validID(req.Token) { return out, invalid() }
	s.vcardMu.Lock()
	defer s.vcardMu.Unlock()
	stage := &s.vcardImport
	if req.Command == "begin" {
		if stage.token != "" && time.Now().Before(stage.expires) && stage.token != req.Token {
			return out, unavailable()
		}
		*stage = vcardBuffer{token:req.Token, expires:time.Now().Add(vcardLifetime)}
		return out, nil
	}
	if stage.token != req.Token || !time.Now().Before(stage.expires) { return out, unavailable() }
	switch req.Command {
	case "cancel":
		*stage = vcardBuffer{}
	case "write":
		if len(req.Data) > 5500 || req.Offset != len(stage.data) { return out, invalid() }
		block, err := base64.StdEncoding.DecodeString(req.Data)
		if err != nil || len(block) == 0 || len(block) > 4096 || len(stage.data)+len(block) > maxVCardBytes { return out, invalid() }
		stage.data = append(stage.data, block...)
		stage.expires = time.Now().Add(vcardLifetime)
		out.Next = len(stage.data)
	case "preview", "commit":
		cards, err := parseVCards(string(stage.data))
		if err != nil { return out, err }
		out.Count = len(cards)
		if req.Command == "commit" {
			err = local.Transaction(ctx, s.db, func(tx *sql.Tx) error {
				for _, card := range cards {
					if err := ctx.Err(); err != nil { return err }
					// Imported UID never authorizes an update of an existing record.
					card.ID = newID()
					if err := saveContact(ctx, tx, card); err != nil { return err }
				}
				return nil
			})
			if err != nil { return vcardResult{}, err }
			*stage = vcardBuffer{}
		}
	default: return out, invalid()
	}
	return out, nil
}

func unescapeVCard(value string) string {
	var out strings.Builder
	for i:=0; i<len(value); i++ {
		if value[i]=='\\' && i+1<len(value) {
			i++
			switch value[i] {
			case 'n','N': out.WriteByte('\n')
			default: out.WriteByte(value[i])
			}
		} else { out.WriteByte(value[i]) }
	}
	return out.String()
}

func vcardComponents(value string) []string {
	var parts []string
	start := 0
	for i:=0; i<len(value); i++ {
		if value[i]=='\\' && i+1<len(value) { i++; continue }
		if value[i]==';' {
			parts=append(parts,unescapeVCard(value[start:i]))
			start=i+1
		}
	}
	return append(parts, unescapeVCard(value[start:]))
}

func parseVCards(raw string) ([]Contact,error) {
	if len(raw)==0 || len(raw)>maxVCardBytes || !utf8.ValidString(raw) || strings.ContainsRune(raw,0) { return nil,invalid() }
	raw = strings.TrimPrefix(raw,"\uFEFF")
	raw = strings.ReplaceAll(raw,"\r\n","\n")
	raw = strings.ReplaceAll(raw,"\r","\n")
	// RFC line folding removes exactly one leading whitespace byte.
	raw = strings.ReplaceAll(strings.ReplaceAll(raw,"\n ",""),"\n\t","")
	var cards []Contact
	var card *Contact
	var version, fallback string
	for _, line := range strings.Split(raw,"\n") {
		if strings.TrimSpace(line)=="" { continue }
		switch strings.ToUpper(line) {
		case "BEGIN:VCARD":
			if card!=nil || len(cards)>=maxVCards { return nil,invalid() }
			card=&Contact{ID:newID(),Kind:Person}
			version,fallback="",""
			continue
		case "END:VCARD":
			if card==nil || (version!="3.0" && version!="4.0") { return nil,invalid() }
			if card.Name=="" { card.Name=fallback }
			if err:=cleanContact(card);err!=nil { return nil,err }
			cards=append(cards,*card)
			card=nil
			continue
		}
		if card==nil { return nil,invalid() }
		key,value,ok:=strings.Cut(line,":")
		if !ok { return nil,invalid() }
		name,_,_:=strings.Cut(key,";")
		if i:=strings.LastIndexByte(name,'.');i>=0 { name=name[i+1:] }
		name=strings.ToUpper(name)
		// Do not silently misread encoded legacy text.
		if strings.Contains(strings.ToUpper(key),"ENCODING=QUOTED-PRINTABLE") ||
			strings.Contains(strings.ToUpper(key),"CHARSET=") && !strings.Contains(strings.ToUpper(key),"CHARSET=UTF-8") { return nil,invalid() }
		text:=unescapeVCard(value)
		switch name {
		case "VERSION": version=text
		case "FN": card.Name=text
		case "N":
			p:=vcardComponents(value)
			if len(p)>=2 { fallback=strings.TrimSpace(p[1]+" "+p[0]) }
		case "KIND": if strings.EqualFold(text,"org") { card.Kind=Organization }
		case "TITLE": card.JobTitle=text
		case "NOTE": card.Notes=text
		case "BDAY":
			if len(text)==8 && !strings.Contains(text,"-") { text=text[:4]+"-"+text[4:6]+"-"+text[6:] }
			card.Birthday=text
		case "ADR":
			p:=vcardComponents(value)
			var parts []string
			for _, part:=range p { if strings.TrimSpace(part)!="" { parts=append(parts,part) } }
			card.Address=strings.Join(parts,", ")
		case "EMAIL","TEL","URL":
			kind:=map[string]string{"EMAIL":"email","TEL":"phone","URL":"website"}[name]
			if kind=="phone" && strings.HasPrefix(strings.ToLower(text),"tel:") { text=text[4:] }
			channel:=ContactChannel{Kind:kind,Value:strings.TrimSpace(text)}
			if normalizedChannel(channel)=="" { continue }
			duplicate:=false
			for _, old:=range card.Channels { if old.Kind==kind && normalizedChannel(old)==normalizedChannel(channel) { duplicate=true;break } }
			if !duplicate { card.Channels=append(card.Channels,channel) }
		}
	}
	if card!=nil || len(cards)==0 { return nil,invalid() }
	return cards,nil
}

func escapeVCard(value string) string {
	return strings.NewReplacer("\\","\\\\","\r\n","\\n","\r","\\n","\n","\\n",";","\\;",",","\\,").Replace(value)
}
func writeVCardLine(out *strings.Builder,line string) {
	// Fold at 75 octets without splitting a UTF-8 code point.
	width:=0
	for _, r:=range line {
		n:=utf8.RuneLen(r)
		if width+n>75 { out.WriteString("\r\n ");width=1 }
		out.WriteRune(r);width+=n
	}
	out.WriteString("\r\n")
}
func writeVCard(out *strings.Builder,c Contact,organization string) {
	write:=func(key,value string){ if value!="" { writeVCardLine(out,key+":"+escapeVCard(value)) } }
	out.WriteString("BEGIN:VCARD\r\nVERSION:4.0\r\n")
	write("FN",c.Name)
	write("UID",c.ID)
	if c.Kind==Organization { write("KIND","org");write("ORG",c.Name) } else { write("ORG",organization) }
	write("TITLE",c.JobTitle)
	write("BDAY",c.Birthday)
	write("NOTE",c.Notes)
	if c.Address!="" { writeVCardLine(out,"ADR:;;"+escapeVCard(c.Address)+";;;;") }
	for _, channel:=range c.Channels {
		switch channel.Kind {
		case "email":write("EMAIL",channel.Value)
		case "phone":write("TEL;VALUE=text",channel.Value)
		case "website":write("URL",channel.Value)
		}
	}
	out.WriteString("END:VCARD\r\n")
}
func (s *Store) PrepareVCard(ctx context.Context,_ struct{}) (vcardPrepared,error) {
	s.vcardMu.Lock()
	defer s.vcardMu.Unlock()
	var out vcardPrepared
	tx,err:=s.db.BeginTx(ctx,&sql.TxOptions{ReadOnly:true})
	if err!=nil { return out,err }
	defer tx.Rollback()
	rows,err:=tx.QueryContext(ctx,"SELECT id FROM contacts ORDER BY name_key,id LIMIT ?",maxVCards+1)
	if err!=nil { return out,err }
	var ids []string
	for rows.Next(){var id string;if err:=rows.Scan(&id);err!=nil { rows.Close();return out,err };ids=append(ids,id)}
	if err:=rows.Err();err!=nil { rows.Close();return out,err }
	if err:=rows.Close();err!=nil { return out,err }
	if len(ids)>maxVCards { return out,invalid() }
	var data strings.Builder
	for _,id:=range ids {
		c,err:=readContact(ctx,tx,id)
		if err!=nil { return out,err }
		if c==nil { return out,unavailable() }
		var organization string
		if c.Organization!="" {
			if err:=tx.QueryRowContext(ctx,"SELECT name FROM contacts WHERE id=?",c.Organization).Scan(&organization);err!=nil { return out,err }
		}
		writeVCard(&data,*c,organization)
		if data.Len()>maxVCardBytes { return out,invalid() }
	}
	if err:=tx.Commit();err!=nil { return out,err }
	out=vcardPrepared{Token:newID(),Count:len(ids)}
	s.vcardExport=vcardBuffer{token:out.Token,data:[]byte(data.String()),expires:time.Now().Add(vcardLifetime)}
	return out,nil
}
func (s *Store) exportBytes(req protocol.FileRequest) ([]byte,error) {
	var opts struct{Token string `json:"token"`}
	if req.Resource!=ID+".settings" || protocol.Decode(req.Options,&opts)!=nil ||
		opts.Token=="" || opts.Token!=s.vcardExport.token || !time.Now().Before(s.vcardExport.expires) { return nil,unavailable() }
	return s.vcardExport.data,nil
}
func (s *Store) VCardInfo(_ context.Context,req protocol.FileRequest)(protocol.FileInfo,error) {
	s.vcardMu.Lock();defer s.vcardMu.Unlock()
	data,err:=s.exportBytes(req)
	if err!=nil { return protocol.FileInfo{},err }
	return protocol.FileInfo{Name:"contacts.vcf",Size:len(data),MIME:"text/vcard"},nil
}
func (s *Store) VCardRead(_ context.Context,req protocol.FileRequest)(protocol.FileBlock,error) {
	s.vcardMu.Lock();defer s.vcardMu.Unlock()
	data,err:=s.exportBytes(req)
	if err!=nil { return protocol.FileBlock{},err }
	if req.Offset<0 || req.Offset>=len(data) { return protocol.FileBlock{},invalid() }
	next:=min(req.Offset+4096,len(data))
	return protocol.FileBlock{Data:base64.StdEncoding.EncodeToString(data[req.Offset:next]),Next:next},nil
}
