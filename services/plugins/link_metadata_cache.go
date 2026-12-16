package plugins

import (
	"context"
	"crypto/sha256"
	"net/url"
	"sync"
	"time"
)

const metadataCacheLimit = 64
const metadataCacheTTL = 10 * time.Minute

type metadataCacheEntry struct {
	value linkMetadata
	expires time.Time
}

type linkMetadataCache struct {
	mu sync.Mutex
	entries map[[32]byte]metadataCacheEntry
}

// Scope every hit to the activation that consented to the request. URLs
// containing query parameters or fragments are never cached. No URL, token,
// response body, disk data or error is stored.
func metadataCacheKey(session, raw string) ([32]byte, bool) {
	u, err := url.Parse(raw)
	if session == "" || err != nil || !validMetadataURL(raw) || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" {
		return [32]byte{}, false
	}
	return sha256.Sum256([]byte(session + "\x00" + raw)), true
}

func (c *linkMetadataCache) get(key [32]byte, now time.Time) (linkMetadata, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()
	entry, ok := c.entries[key]
	if !ok || !now.Before(entry.expires) {
		delete(c.entries,key)
		return linkMetadata{}, false
	}
	return entry.value, true
}

func (c *linkMetadataCache) put(key [32]byte, value linkMetadata, now time.Time) {
	c.mu.Lock()
	defer c.mu.Unlock()
	if c.entries == nil { c.entries = make(map[[32]byte]metadataCacheEntry) }
	for key, entry := range c.entries {
		if !now.Before(entry.expires) { delete(c.entries,key) }
	}
	if _, exists := c.entries[key]; !exists && len(c.entries) >= metadataCacheLimit {
		var oldest [32]byte
		var expires time.Time
		for k, entry := range c.entries {
			if expires.IsZero() || entry.expires.Before(expires) { oldest,expires = k,entry.expires }
		}
		delete(c.entries,oldest)
	}
	c.entries[key] = metadataCacheEntry{value:value,expires:now.Add(metadataCacheTTL)}
}

var sessionMetadataCache linkMetadataCache

func cachedLinkMetadata(ctx context.Context, session, raw string) (linkMetadata, error) {
	return loadCachedMetadata(ctx,&sessionMetadataCache,session,raw,time.Now,fetchLinkMetadata)
}

func loadCachedMetadata(ctx context.Context, cache *linkMetadataCache, session, raw string, now func() time.Time, fetch func(context.Context,string)(linkMetadata,error)) (linkMetadata,error) {
	if err := ctx.Err(); err != nil { return linkMetadata{},err }
	key, cacheable := metadataCacheKey(session,raw)
	if cacheable {
		if value, ok := cache.get(key,now()); ok { return value,nil }
	}
	value,err := fetch(ctx,raw)
	if err != nil { return linkMetadata{},err }
	if err := ctx.Err(); err != nil { return linkMetadata{},err }
	if cacheable { cache.put(key,value,now()) }
	return value,nil
}
