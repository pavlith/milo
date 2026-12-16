package plugins

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"
)

func TestMetadataCacheScopeExpiryAndPrivateQueries(t *testing.T) {
	var cache linkMetadataCache
	now := time.Unix(100,0)
	clock := func() time.Time { return now }
	calls := 0
	fetch := func(context.Context,string)(linkMetadata,error) {
		calls++
		return linkMetadata{Title:"Title",SiteName:"Site"},nil
	}
	load := func(session, raw string) {
		t.Helper()
		value,err := loadCachedMetadata(t.Context(),&cache,session,raw,clock,fetch)
		if err != nil || value.SiteName != "Site" { t.Fatalf("load: %+v %v",value,err) }
	}
	raw := "https://example.com/docs"
	load("a",raw); load("a",raw)
	if calls != 1 { t.Fatal("cache hit missed") }
	load("b",raw)
	if calls != 2 { t.Fatal("activation scope leaked") }
	now = now.Add(metadataCacheTTL)
	load("a",raw)
	if calls != 3 { t.Fatal("expired hit reused") }
	for _, suffix := range []string{"?token=private","?","#private"} {
		load("a",raw+suffix); load("a",raw+suffix)
	}
	if calls != 9 { t.Fatal("query or fragment cached") }
}

func TestMetadataCacheBoundAndFailedRequests(t *testing.T) {
	var cache linkMetadataCache
	now := time.Unix(100,0)
	for i:=0;i<metadataCacheLimit+5;i++ {
		key,ok:=metadataCacheKey("a",fmt.Sprintf("https://example.com/%d",i))
		if !ok { t.Fatal("invalid key") }
		cache.put(key,linkMetadata{Title:"title"},now.Add(time.Duration(i)*time.Second))
	}
	if len(cache.entries)!=metadataCacheLimit { t.Fatal("cache limit exceeded") }
	key,_:=metadataCacheKey("a","https://example.com/0")
	if _,ok:=cache.get(key,now);ok { t.Fatal("oldest entry retained") }
	calls:=0
	failed:=func(context.Context,string)(linkMetadata,error){calls++;return linkMetadata{},errors.New("failed")}
	for i:=0;i<2;i++ {
		if _,err:=loadCachedMetadata(t.Context(),&cache,"a","https://example.com/missing",func()time.Time{return now},failed);err==nil { t.Fatal("failure lost") }
	}
	if calls!=2 { t.Fatal("failure cached") }
	ctx,cancel:=context.WithCancel(t.Context());cancel()
	if _,err:=loadCachedMetadata(ctx,&cache,"a","https://example.com/63",func()time.Time{return now},failed);err==nil { t.Fatal("cancelled cache hit returned") }
}
