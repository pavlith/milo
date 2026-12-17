package backend

import (
	"context"
	"strconv"
)

func (j *accountJobs) contentAction(current func()(*Store,error), attachment bool)func(context.Context,map[string]string)error{
	return func(ctx context.Context,args map[string]string)error{
		id,err:=strconv.ParseInt(args["id"],10,64)
		ref:=contentRef{FolderID:args["folderId"],ID:id}
		job:=args["job"]
		count,kind:=3,"hydrate"
		if attachment{
			count,kind=4,"attachment"
			if _,ok:=parseMIMESection(args["section"]);!ok{return invalidInput()}
		}
		if err!=nil || !ref.valid() || len(args)!=count || job=="" || len(job)>64{return invalidInput()}
		if j.credentials==nil{return ErrCredentialUnavailable}
		store,err:=current()
		if err!=nil{return err}
		if err:=ctx.Err();err!=nil{return err}
		return j.start(job,kind,"",func(ctx context.Context)(string,error){
			if attachment{return ref.FolderID,store.prepareAttachment(ctx,ref.FolderID,ref.ID,args["section"],j.credentials,nil)}
			return ref.FolderID,store.hydrateContent(ctx,ref.FolderID,ref.ID,j.credentials,nil)
		})
	}
}
