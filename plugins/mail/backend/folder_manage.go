package backend

import (
	"context"
	"crypto/x509"
	"database/sql"
	"errors"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/emersion/go-imap/v2"
)

const folderManagementMigration = `ALTER TABLE folder_metadata ADD COLUMN delimiter TEXT NOT NULL DEFAULT '';
ALTER TABLE folder_metadata ADD COLUMN subscribed INTEGER CHECK(subscribed IN (0,1));`

var (
	ErrFolderOperation = errors.New("remote folder operation failed")
	ErrFolderProtected = errors.New("special or parent folder is protected")
	ErrFolderNotEmpty = errors.New("remote folder is not empty")
	ErrFolderUncertain = errors.New("remote folder change may have succeeded; refresh before retrying")
)

type folderMutation struct {
	account, folder, operation, name, confirm string
}

func validFolderName(name string) bool {
	return name != "" && len(name)<=512 && utf8.ValidString(name) &&
		strings.TrimSpace(name)==name && !strings.ContainsAny(name,"*%") &&
		!strings.ContainsFunc(name,unicode.IsControl) && !strings.EqualFold(name,inboxName)
}

func validFolderPath(name,delimiter string) bool {
	if !validFolderName(name) {return false}
	if delimiter=="" {return true}
	for _,segment:=range strings.Split(name,delimiter){
		if segment=="" || segment=="." || segment==".." || strings.TrimSpace(segment)!=segment {return false}
	}
	return true
}

func catalogFolder(catalog []remoteFolder,name string)(remoteFolder,bool){
	for _,f:=range catalog{if f.name==name{return f,true}}
	return remoteFolder{},false
}

func folderHasChildren(catalog []remoteFolder, folder remoteFolder)bool{
	if folder.delimiter==""{return false}
	for _,candidate:=range catalog{
		if strings.HasPrefix(candidate.name,folder.name+folder.delimiter){return true}
	}
	return false
}

// Only ordinary leaf folders may be renamed or deleted. DELETE additionally
// requires a fresh zero-message STATUS and an exact user confirmation. IMAP
// cannot make the empty check atomic with DELETE, so the UI must disclose that.
func (s *Store) manageFolder(ctx context.Context, req folderMutation, credentials CredentialStore, roots *x509.CertPool)(string,error){
	if _,busy:=s.inboxSyncs.LoadOrStore(req.account,struct{}{});busy{return "",ErrIMAPSyncRunning}
	defer s.inboxSyncs.Delete(req.account)
	var config IMAPConfig
	var reset bool
	err:=s.db.QueryRowContext(ctx,"SELECT host,port,username,reset_inbox FROM imap_accounts WHERE account_id=?",req.account).
		Scan(&config.Host,&config.Port,&config.Username,&reset)
	if errors.Is(err,sql.ErrNoRows){return "",ErrIMAPAccountMissing}
	if err!=nil{return "",err}
	if reset{return "",ErrMessageStale}
	var name string
	var localValidity uint32
	if req.operation!="create"{
		if err:=s.db.QueryRowContext(ctx,"SELECT name,uid_validity FROM folders WHERE id=? AND account_id=?",req.folder,req.account).
			Scan(&name,&localValidity);err!=nil{return "",ErrMessageStale}
	}
	if credentials==nil{return "",ErrCredentialUnavailable}
	password,err:=credentials.Get(ctx,req.account)
	if err!=nil || len(password)==0{return "",ErrCredentialUnavailable}
	client,release,err:=s.imapPool.acquire(ctx,req.account,config,string(password),roots)
	if err!=nil{return "",err}
	// A selected mailbox can change after RENAME/DELETE. Discard the
	// leased connection instead of reusing its potentially stale state.
	defer release(false)
	before,err:=discoverFolders(client)
	if err!=nil{return "",err}
	inbox,_:=catalogFolder(before,inboxName)
	var source remoteFolder
	var oldValidity uint32
	if req.operation!="create"{
		var exists bool
		source,exists=catalogFolder(before,name)
		if !exists{return "",ErrMessageStale}
	}
	switch req.operation{
	case "create","rename":
		delimiter:=inbox.delimiter
		if req.operation=="rename"{delimiter=source.delimiter}
		if !validFolderPath(req.name,delimiter){return "",ErrFolderOperation}
		if _,exists:=catalogFolder(before,req.name);exists{return "",ErrFolderOperation}
		// Refuse adopting an existing hierarchy or ambiguous destination.
		if folderHasChildren(before,remoteFolder{name:req.name,delimiter:delimiter}){return "",ErrFolderProtected}
		if req.operation=="rename"{
			if source.role!="" || folderHasChildren(before,source){return "",ErrFolderProtected}
			if delimiter!="" && strings.HasPrefix(req.name,name+delimiter){return "",ErrFolderProtected}
			status,err:=client.Status(name,&imap.StatusOptions{UIDValidity:true}).Wait()
			if err!=nil || status.UIDValidity==0{return "",ErrFolderOperation}
			oldValidity=status.UIDValidity
			if err:=client.Rename(name,req.name,nil).Wait();err!=nil{return "",ErrFolderUncertain}
		}else{
			err=client.Create(req.name,nil).Wait()
		}
		if err!=nil{return "",ErrFolderUncertain}
	case "delete":
		if source.role!="" || folderHasChildren(before,source){return "",ErrFolderProtected}
		if req.confirm!=name{return "",ErrFolderOperation}
		status,err:=client.Status(name,&imap.StatusOptions{UIDValidity:true,NumMessages:true}).Wait()
		if err!=nil || status.NumMessages==nil || status.UIDValidity==0{return "",ErrFolderOperation}
		if *status.NumMessages!=0{return "",ErrFolderNotEmpty}
		if err:=client.Delete(name).Wait();err!=nil{return "",ErrFolderUncertain}
	case "subscribe","unsubscribe":
		if req.operation=="subscribe"{err=client.Subscribe(name).Wait()}else{err=client.Unsubscribe(name).Wait()}
		if err!=nil{return "",ErrFolderUncertain}
	default:return "",ErrFolderOperation
	}
	after,err:=discoverFolders(client)
	if err!=nil{return "",ErrFolderUncertain}
	target:=name
	switch req.operation{
	case "rename","create":target=req.name
	case "delete":target=""
	}
	if target!=""{
		if _,exists:=catalogFolder(after,target);!exists{return "",ErrFolderUncertain}
	}
	if req.operation=="rename" || req.operation=="delete"{
		if _,exists:=catalogFolder(after,name);exists{return "",ErrFolderUncertain}
	}
	var newValidity uint32
	if req.operation=="rename"{
		status,err:=client.Status(target,&imap.StatusOptions{UIDValidity:true}).Wait()
		if err!=nil || status.UIDValidity==0{return "",ErrFolderUncertain}
		newValidity=status.UIDValidity
	}
	tx,err:=s.db.BeginTx(ctx,nil)
	if err!=nil{return "",ErrFolderUncertain}
	defer tx.Rollback()
	if req.operation=="rename"{
		// Retain folder identity; retain message IDs only if both server
		// generations agree with the locally cached generation.
		if oldValidity!=newValidity || localValidity!=oldValidity{
			if _,err:=tx.ExecContext(ctx,"DELETE FROM messages WHERE folder_id=?",req.folder);err!=nil{return "",ErrFolderUncertain}
			if _,err:=tx.ExecContext(ctx,"DELETE FROM folder_sync_state WHERE folder_id=?",req.folder);err!=nil{return "",ErrFolderUncertain}
		}
		result,err:=tx.ExecContext(ctx,"UPDATE folders SET name=?,uid_validity=? WHERE id=? AND account_id=? AND name=?",target,newValidity,req.folder,req.account,name)
		if err!=nil{return "",ErrFolderUncertain}
		if count,err:=result.RowsAffected();err!=nil || count!=1{return "",ErrFolderUncertain}
	}
	if err:=saveFolderCatalog(ctx,tx,req.account,after);err!=nil{return "",ErrFolderUncertain}
	var id string
	if target!=""{
		if err:=tx.QueryRowContext(ctx,"SELECT id FROM folders WHERE account_id=? AND name=?",req.account,target).Scan(&id);err!=nil{return "",ErrFolderUncertain}
		if req.operation=="subscribe" || req.operation=="unsubscribe"{
			if _,err:=tx.ExecContext(ctx,"UPDATE folder_metadata SET subscribed=? WHERE folder_id=?",req.operation=="subscribe",id);err!=nil{return "",ErrFolderUncertain}
		}
	}
	if err:=tx.Commit();err!=nil{return "",ErrFolderUncertain}
	return id,nil
}

func (j *accountJobs) folderAction(current func()(*Store,error))func(context.Context,map[string]string)error{
	return func(ctx context.Context,args map[string]string)error{
		req:=folderMutation{account:args["account"],folder:args["folderId"],operation:args["operation"],name:args["name"],confirm:args["confirm"]}
		job:=args["job"]
		if job=="" || len(job)>64 || req.account=="" || len(req.account)>128 || len(req.folder)>128{return invalidInput()}
		switch req.operation{
		case "create":
			if len(args)!=4 || req.folder!="" || !validFolderName(req.name){return invalidInput()}
		case "rename":
			if len(args)!=5 || req.folder=="" || !validFolderName(req.name){return invalidInput()}
		case "delete":
			if len(args)!=5 || req.folder=="" || req.confirm=="" || len(req.confirm)>512{return invalidInput()}
		case "subscribe","unsubscribe":
			if len(args)!=4 || req.folder==""{return invalidInput()}
		default:return invalidInput()
		}
		if j.credentials==nil{return ErrCredentialUnavailable}
		store,err:=current()
		if err!=nil{return err}
		if err:=ctx.Err();err!=nil{return err}
		return j.start(job,"folder",req.account,func(ctx context.Context)(string,error){
			return store.manageFolder(ctx,req,j.credentials,nil)
		})
	}
}
