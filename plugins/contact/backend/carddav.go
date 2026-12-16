package backend

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/xml"
	"errors"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
	"unicode"

	"github.com/pavlith/milo/sdk/go/local"
)

const cardDAVSchema = `
CREATE TABLE carddav_account (
 id INTEGER PRIMARY KEY CHECK(id=1), endpoint TEXT NOT NULL, username TEXT NOT NULL, secret TEXT NOT NULL
);
CREATE TABLE carddav_links (
 account TEXT NOT NULL, uid TEXT NOT NULL, href TEXT NOT NULL, etag TEXT NOT NULL,
 contact TEXT NOT NULL, revision INTEGER NOT NULL,
 PRIMARY KEY(account,uid)
);
`

var errCardDAVKeyring = errors.New("CardDAV credential storage unavailable")
var errCardDAVRemote = errors.New("CardDAV address book unavailable")

type cardDAVCredentialStore interface {
	Get(context.Context, string) ([]byte, error)
	Set(context.Context, string, []byte) error
	Delete(context.Context, string) error
}

type cardDAVAccount struct {
	Endpoint string `json:"endpoint"`
	Username string `json:"username"`
	Secret string `json:"-"`
}

type cardDAVRequest struct {
	Command string `json:"command"`
	Endpoint string `json:"endpoint"`
	Username string `json:"username"`
	Password string `json:"password"`
}

type cardDAVStatus struct {
	Account *cardDAVAccount `json:"account,omitempty"`
	Job string `json:"job,omitempty"`
	Operation string `json:"operation,omitempty"`
	State string `json:"state"`
	Error string `json:"error,omitempty"`
	Added int `json:"added"`
	Updated int `json:"updated"`
	Conflicts int `json:"conflicts"`
	Missing int `json:"missing"`
	Total int `json:"total"`
}

type cardDAVState struct {
	mu sync.Mutex
	ctx context.Context
	cancel context.CancelFunc
	done chan struct{}
	closed bool
	credentials cardDAVCredentialStore
	http *http.Client
	status cardDAVStatus
}

func openCardDAV(ctx context.Context, dir string) (*Store, error) {
	s, err := Open(ctx, dir)
	if err != nil {
		return nil, err
	}
	lifetime, cancel := context.WithCancel(context.Background())
	s.cardDAV = &cardDAVState{
		ctx: lifetime, cancel: cancel, credentials: cardDAVCredentials(),
		http: &http.Client{Timeout: 25*time.Second, CheckRedirect: func(*http.Request, []*http.Request) error {
			return http.ErrUseLastResponse
		}},
		status: cardDAVStatus{State: "idle"},
	}
	return s, nil
}

func (d *cardDAVState) close() {
	d.mu.Lock()
	d.closed = true
	d.cancel()
	done := d.done
	d.mu.Unlock()
	if done != nil {
		<-done
	}
}

func readCardDAVAccount(ctx context.Context, db *sql.DB) (*cardDAVAccount, error) {
	var a cardDAVAccount
	err := db.QueryRowContext(ctx, "SELECT endpoint,username,secret FROM carddav_account WHERE id=1").Scan(&a.Endpoint,&a.Username,&a.Secret)
	if errors.Is(err, sql.ErrNoRows) {
		return nil,nil
	}
	if err != nil { return nil,err }
	return &a,nil
}

func cardDAVURL(raw string) (*url.URL,error) {
	if len(raw)>1024 || strings.ContainsFunc(raw,unicode.IsControl) { return nil,invalid() }
	u,err:=url.Parse(strings.TrimSpace(raw))
	if err!=nil || u.Scheme!="https" || u.Hostname()=="" || u.User!=nil || u.RawQuery!="" || u.ForceQuery || u.Fragment!="" ||
		u.Path=="" || u.Path=="/" || strings.Contains(u.Path,"\\") {
		return nil,invalid()
	}
	// Require a concrete collection URL; no automatic discovery or redirects.
	if !strings.HasSuffix(u.Path,"/") {
		u.Path+="/"
		if u.RawPath!="" { u.RawPath+="/" }
	}
	for _, segment:=range strings.Split(u.Path,"/") {
		if segment=="." || segment==".." { return nil,invalid() }
	}
	return u,nil
}

func (s *Store) CardDAV(ctx context.Context, req cardDAVRequest) (cardDAVStatus,error) {
	d:=s.cardDAV
	if d==nil { return cardDAVStatus{},unavailable() }
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.closed { return cardDAVStatus{},unavailable() }
	account,err:=readCardDAVAccount(ctx,s.db)
	if err!=nil { return cardDAVStatus{},err }
	if req.Command=="status" {
		out:=d.status
		out.Account=account
		return out,nil
	}
	if d.done!=nil { return cardDAVStatus{},unavailable() }
	switch req.Command {
	case "connect":
		endpoint,err:=cardDAVURL(req.Endpoint)
		if err!=nil || strings.TrimSpace(req.Username)=="" || len(req.Username)>256 || strings.ContainsAny(req.Username,":\r\n") ||
			strings.ContainsFunc(req.Username,unicode.IsControl) || req.Password=="" || len(req.Password)>512 || strings.ContainsFunc(req.Password,unicode.IsControl) {
			return cardDAVStatus{},invalid()
		}
		if account!=nil { return cardDAVStatus{},invalid() }
		account=&cardDAVAccount{Endpoint:endpoint.String(),Username:strings.TrimSpace(req.Username),Secret:"carddav-"+newID()}
	case "sync","disconnect":
		if account==nil { return cardDAVStatus{},invalid() }
	default:
		return cardDAVStatus{},invalid()
	}
	d.status=cardDAVStatus{Job:newID(),Operation:req.Command,State:"running"}
	d.done=make(chan struct{})
	done:=d.done
	job:=d.status
	go func() {
		work,cancel:=context.WithTimeout(d.ctx,60*time.Second)
		defer cancel()
		var result cardDAVStatus
		var err error
		switch req.Command {
		case "connect":
			var cards []cardDAVRecord
			cards,err=fetchCardDAV(work,d.http,*account,req.Password)
			if err==nil {
				result.Total=len(cards)
				err=d.credentials.Set(work,account.Secret,[]byte(req.Password))
				if err==nil {
					_,err=s.db.ExecContext(work,"INSERT INTO carddav_account(id,endpoint,username,secret) VALUES(1,?,?,?)",account.Endpoint,account.Username,account.Secret)
					if err!=nil {
						// Best effort: do not leave a usable orphan credential.
						cleanup,stop:=context.WithTimeout(context.Background(),2*time.Second)
						_ = d.credentials.Delete(cleanup,account.Secret)
						stop()
					}
				}
			}
		case "sync":
			var secret []byte
			secret,err=d.credentials.Get(work,account.Secret)
			if err==nil {
				var cards []cardDAVRecord
				cards,err=fetchCardDAV(work,d.http,*account,string(secret))
				clear(secret)
				if err==nil { result,err=s.applyCardDAV(work,*account,cards) }
			}
		case "disconnect":
			err=d.credentials.Delete(work,account.Secret)
			if err==nil { _,err=s.db.ExecContext(work,"DELETE FROM carddav_account WHERE id=1 AND secret=?",account.Secret) }
		}
		result.Job=job.Job
		result.Operation=job.Operation
		result.State="done"
		if err!=nil {
			result=cardDAVStatus{Job:job.Job,Operation:job.Operation,State:"failed",Error:"remote"}
			if errors.Is(err,errCardDAVKeyring) { result.Error="keyring" }
		}
		d.mu.Lock()
		d.status=result
		close(done)
		d.done=nil
		d.mu.Unlock()
	}()
	job.Account=account
	if req.Command=="connect" { job.Account=nil }
	return job,nil
}

type cardDAVRecord struct {
	UID string
	Href string
	ETag string
	Contact Contact
}

type davMultiStatus struct {
	XMLName xml.Name `xml:"DAV: multistatus"`
	Responses []struct {
		Href string `xml:"DAV: href"`
		Status string `xml:"DAV: status"`
		Props []struct {
			Status string `xml:"DAV: status"`
			Prop struct {
				ETag string `xml:"DAV: getetag"`
				Card string `xml:"urn:ietf:params:xml:ns:carddav address-data"`
			} `xml:"DAV: prop"`
		} `xml:"DAV: propstat"`
	} `xml:"DAV: response"`
}

func davOK(status string) bool {
	parts:=strings.Fields(status)
	return len(parts)>=2 && parts[1]=="200"
}

func cardDAVUID(raw string) (string,error) {
	raw=strings.ReplaceAll(strings.ReplaceAll(raw,"\r\n","\n"),"\r","\n")
	raw=strings.ReplaceAll(strings.ReplaceAll(raw,"\n ",""),"\n\t","")
	var uid string
	for _,line:=range strings.Split(raw,"\n") {
		key,value,ok:=strings.Cut(line,":")
		if !ok { continue }
		name,_,_:=strings.Cut(key,";")
		if i:=strings.LastIndexByte(name,'.');i>=0 { name=name[i+1:] }
		if strings.EqualFold(name,"UID") {
			if uid!="" { return "",errCardDAVRemote }
			uid=strings.TrimSpace(unescapeVCard(value))
			if uid=="" || len(uid)>512 || strings.ContainsFunc(uid,unicode.IsControl) { return "",errCardDAVRemote }
		}
	}
	if uid=="" { return "",errCardDAVRemote }
	return uid,nil
}

func fetchCardDAV(ctx context.Context, client *http.Client, account cardDAVAccount,password string) ([]cardDAVRecord,error) {
	base,err:=cardDAVURL(account.Endpoint)
	if err!=nil { return nil,err }
	const report=`<?xml version="1.0" encoding="utf-8"?>
<C:addressbook-query xmlns:D="DAV:" xmlns:C="urn:ietf:params:xml:ns:carddav">
<D:prop><D:getetag/><C:address-data/></D:prop><C:filter/>
</C:addressbook-query>`
	req,err:=http.NewRequestWithContext(ctx,"REPORT",base.String(),strings.NewReader(report))
	if err!=nil { return nil,errCardDAVRemote }
	req.SetBasicAuth(account.Username,password)
	req.Header.Set("Depth","1")
	req.Header.Set("Content-Type","application/xml; charset=utf-8")
	res,err:=client.Do(req)
	if err!=nil { return nil,errCardDAVRemote }
	defer res.Body.Close()
	if res.StatusCode!=http.StatusMultiStatus { return nil,errCardDAVRemote }
	const maxXML=8<<20
	raw,err:=io.ReadAll(io.LimitReader(res.Body,maxXML+1))
	if err!=nil || len(raw)>maxXML { return nil,errCardDAVRemote }
	var data davMultiStatus
	if xml.Unmarshal(raw,&data)!=nil || len(data.Responses)>maxVCards { return nil,errCardDAVRemote }
	seenUID:=map[string]bool{}
	seenHref:=map[string]bool{}
	records:=make([]cardDAVRecord,0,len(data.Responses))
	total:=0
	for _,r:=range data.Responses {
		if r.Status!="" && !davOK(r.Status) { return nil,errCardDAVRemote }
		ref,err:=url.Parse(r.Href)
		if err!=nil { return nil,errCardDAVRemote }
		href:=base.ResolveReference(ref)
		child:=strings.TrimPrefix(href.Path,base.Path)
		if href.Scheme!=base.Scheme || href.Host!=base.Host || href.User!=nil || href.RawQuery!="" || href.ForceQuery || href.Fragment!="" ||
			!strings.HasPrefix(href.Path,base.Path) || child=="" || strings.ContainsAny(child,"/\\") ||
			child=="." || child==".." || strings.ContainsFunc(child,unicode.IsControl) || seenHref[href.String()] {
			return nil,errCardDAVRemote
		}
		var etag,card string
		for _,p:=range r.Props {
			if !davOK(p.Status) { continue }
			if p.Prop.ETag!="" { etag=p.Prop.ETag }
			if p.Prop.Card!="" { card=p.Prop.Card }
		}
		total+=len(card)
		if len(etag)<2 || len(etag)>512 || strings.ContainsFunc(etag,unicode.IsControl) || total>maxVCardBytes { return nil,errCardDAVRemote }
		uid,err:=cardDAVUID(card)
		if err!=nil || seenUID[uid] { return nil,errCardDAVRemote }
		contacts,err:=parseVCards(card)
		if err!=nil || len(contacts)!=1 { return nil,errCardDAVRemote }
		seenUID[uid]=true
		seenHref[href.String()]=true
		records=append(records,cardDAVRecord{UID:uid,Href:href.String(),ETag:etag,Contact:contacts[0]})
	}
	return records,nil
}

func cardDAVAccountKey(a cardDAVAccount) string {
	hash:=sha256.Sum256([]byte(a.Endpoint+"\x00"+a.Username))
	return hex.EncodeToString(hash[:])
}

// Pull-only: never writes or deletes on the server. An unchanged local
// revision authorizes updates; conflicts and missing remote cards are retained.
func (s *Store) applyCardDAV(ctx context.Context,a cardDAVAccount,cards []cardDAVRecord) (cardDAVStatus,error) {
	out:=cardDAVStatus{Total:len(cards)}
	account:=cardDAVAccountKey(a)
	err:=local.Transaction(ctx,s.db,func(tx *sql.Tx) error {
		seen:=map[string]bool{}
		for _,record:=range cards {
			if err:=ctx.Err();err!=nil { return err }
			seen[record.UID]=true
			var id,etag,href string
			var revision int
			err:=tx.QueryRowContext(ctx,"SELECT contact,revision,etag,href FROM carddav_links WHERE account=? AND uid=?",account,record.UID).Scan(&id,&revision,&etag,&href)
			if errors.Is(err,sql.ErrNoRows) {
				// A reused resource URL with a different UID is ambiguous.
				var other string
				err=tx.QueryRowContext(ctx,"SELECT uid FROM carddav_links WHERE account=? AND href=?",account,record.Href).Scan(&other)
				if err==nil { out.Conflicts++;continue }
				if !errors.Is(err,sql.ErrNoRows) { return err }
				c:=record.Contact
				c.ID=newID()
				if err:=saveContact(ctx,tx,c);err!=nil { return err }
				if _,err:=tx.ExecContext(ctx,"INSERT INTO carddav_links(account,uid,href,etag,contact,revision) VALUES(?,?,?,?,?,1)",account,record.UID,record.Href,record.ETag,c.ID);err!=nil { return err }
				out.Added++
				continue
			}
			if err!=nil { return err }
			if etag==record.ETag && href==record.Href { continue }
			var other string
			err=tx.QueryRowContext(ctx,"SELECT uid FROM carddav_links WHERE account=? AND href=? AND uid<>?",account,record.Href,record.UID).Scan(&other)
			if err==nil { out.Conflicts++;continue }
			if !errors.Is(err,sql.ErrNoRows) { return err }
			if etag==record.ETag {
				if _,err:=tx.ExecContext(ctx,"UPDATE carddav_links SET href=? WHERE account=? AND uid=?",record.Href,account,record.UID);err!=nil { return err }
				continue
			}
			current,err:=readContact(ctx,tx,id)
			if err!=nil { return err }
			if current==nil || current.ID!=id || current.Revision!=revision || current.Kind!=record.Contact.Kind { out.Conflicts++;continue }
			c:=record.Contact
			c.ID=id
			c.Revision=revision
			c.Groups=current.Groups
			c.Favorite=current.Favorite
			c.Organization=current.Organization
			for _,channel:=range current.Channels {
				if channel.Kind=="social" { c.Channels=append(c.Channels,channel) }
			}
			if err:=cleanContact(&c);err!=nil { out.Conflicts++;continue }
			// saveContact's UPDATE does not replace the local avatar.
			if err:=saveContact(ctx,tx,c);err!=nil { return err }
			if _,err:=tx.ExecContext(ctx,"UPDATE carddav_links SET href=?,etag=?,revision=? WHERE account=? AND uid=?",record.Href,record.ETag,revision+1,account,record.UID);err!=nil { return err }
			out.Updated++
		}
		rows,err:=tx.QueryContext(ctx,"SELECT uid FROM carddav_links WHERE account=?",account)
		if err!=nil { return err }
		defer rows.Close()
		for rows.Next() {
			var uid string
			if err:=rows.Scan(&uid);err!=nil { return err }
			if !seen[uid] { out.Missing++ }
		}
		return rows.Err()
	})
	if err!=nil { return cardDAVStatus{},err }
	return out,nil
}
