package backend

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/url"
	"path"
	"strconv"
	"strings"
	"time"

	"github.com/pavlith/milo/sdk/go/local"
	"github.com/pavlith/milo/sdk/go/protocol"
)

const diskAPI = "https://cloud-api.yandex.net/v1/disk"

type yandexProvider struct {
	store *Store
	http  *http.Client
	token oauthToken
}

var _ streamProvider = (*yandexProvider)(nil)

type remoteResource struct {
	Path      string     `json:"path"`
	Name      string     `json:"name"`
	Type      string     `json:"type"`
	Size      int        `json:"size"`
	MIME      string     `json:"mime_type"`
	Created   time.Time  `json:"created"`
	Modified  time.Time  `json:"modified"`
	PublicURL string     `json:"public_url"`
	Preview   string     `json:"preview"`
	Embedded  remotePage `json:"_embedded"`
}

type remotePage struct {
	Items []remoteResource `json:"items"`
	Total *int             `json:"total"`
}

type remoteDisk struct {
	Used  int64 `json:"used_space"`
	Total int64 `json:"total_space"`
	User  struct {
		UID   string `json:"uid"`
		Login string `json:"login"`
		Name  string `json:"display_name"`
	} `json:"user"`
}

type remoteLink struct {
	Href      string `json:"href"`
	Method    string `json:"method"`
	Templated bool   `json:"templated"`
}

type apiFailure struct {
	reason     failure
	retryAfter time.Duration
}

func (e apiFailure) Error() string { return e.reason.Error() }
func (e apiFailure) Unwrap() error { return e.reason }

func remoteStatus(resp *http.Response) error {
	var code failure
	switch resp.StatusCode {
	case 400:
		code = "invalidName"
	case 401:
		code = errAuth
	case 403:
		code = errAccess
	case 404:
		code = errNotFound
	case 409, 412:
		code = errConflict
	case 413:
		code = "remoteTooLarge"
	case 423:
		code = "resourceLocked"
	case 429:
		code = errRate
	case 507:
		code = "diskFull"
	default:
		code = errNetwork
	}
	retry := time.Second
	if seconds, err := strconv.Atoi(resp.Header.Get("Retry-After")); err == nil && seconds >= 0 {
		retry = time.Duration(min(seconds, 60)) * time.Second
	} else if at, err := http.ParseTime(resp.Header.Get("Retry-After")); err == nil {
		retry = min(max(time.Until(at), time.Second), time.Minute)
	}
	return apiFailure{reason: code, retryAfter: retry}
}

func transportFailure(ctx context.Context) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	return errNetwork
}

func (y *yandexProvider) api(ctx context.Context, method, address string, q url.Values, out any) (int, error) {
	ctx, cancel := context.WithTimeout(ctx, 4*time.Second)
	defer cancel()
	if len(q) > 0 {
		address += "?" + q.Encode()
	}
	req, err := http.NewRequestWithContext(ctx, method, address, nil)
	if err != nil {
		return 0, errNetwork
	}
	req.Header.Set("Authorization", "OAuth "+y.token.Access)
	resp, err := y.http.Do(req)
	if err != nil {
		return 0, transportFailure(ctx)
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return resp.StatusCode, remoteStatus(resp)
	}
	if out != nil && resp.StatusCode != http.StatusNoContent {
		if err := json.NewDecoder(io.LimitReader(resp.Body, 4<<20)).Decode(out); err != nil {
			return 0, errNetwork
		}
	}
	return resp.StatusCode, nil
}

func (y *yandexProvider) quota(ctx context.Context) (remoteDisk, error) {
	var disk remoteDisk
	_, err := y.api(ctx, http.MethodGet, diskAPI, nil, &disk)
	return disk, err
}

func pathID(account, value string) string {
	switch value {
	case "disk:/":
		return cloudRoot
	case "trash:/":
		return cloudTrash
	}
	digest := sha256.Sum256([]byte(account + "\x00" + value))
	return "yd:" + hex.EncodeToString(digest[:16])
}

func (y *yandexProvider) resolve(ctx context.Context, id string) (string, error) {
	switch id {
	case cloudRoot:
		return "disk:/", nil
	case cloudTrash:
		return "trash:/", nil
	}
	if len(id) != 35 || !strings.HasPrefix(id, "yd:") {
		return "", errNotFound
	}
	var value string
	err := y.store.QueryRowContext(ctx, "SELECT path FROM cloud_paths WHERE id=? AND account=?", id, y.token.Account).Scan(&value)
	if errors.Is(err, sql.ErrNoRows) {
		err = errNotFound
	}
	return value, err
}

func parentPath(value string) string {
	namespace, rest, _ := strings.Cut(value, ":")
	return namespace + ":" + path.Dir(rest)
}

func (y *yandexProvider) rememberPaths(ctx context.Context, paths []string) error {
	return local.Transaction(ctx, y.store.DB, func(tx *sql.Tx) error {
		statement, err := tx.PrepareContext(ctx, "INSERT OR IGNORE INTO cloud_paths(id,account,path) VALUES(?,?,?)")
		if err != nil {
			return err
		}
		defer statement.Close()
		for _, value := range paths {
			id := pathID(y.token.Account, value)
			if id == cloudRoot || id == cloudTrash || value == "" {
				continue
			}
			if _, err := statement.ExecContext(ctx, id, y.token.Account, value); err != nil {
				return err
			}
		}
		return nil
	})
}

func (y *yandexProvider) model(item remoteResource) Entry {
	kind := "file"
	if item.Type == "dir" {
		kind = "folder"
	}
	return Entry{
		ID: pathID(y.token.Account, item.Path), Parent: pathID(y.token.Account, parentPath(item.Path)),
		Kind: kind, Name: item.Name, Path: item.Path, Size: item.Size, MIME: item.MIME,
		Created: item.Created.UnixMilli(), Updated: item.Modified.UnixMilli(), PublicURL: item.PublicURL,
		Trashed: strings.HasPrefix(item.Path, "trash:/"),
	}
}

func resourceURL(value string) string {
	if strings.HasPrefix(value, "trash:/") {
		return diskAPI + "/trash/resources"
	}
	return diskAPI + "/resources"
}

func (y *yandexProvider) metadata(ctx context.Context, value string) (remoteResource, error) {
	var item remoteResource
	_, err := y.api(ctx, http.MethodGet, resourceURL(value), url.Values{"path": {value}, "limit": {"0"}, "preview_size": {"S"}}, &item)
	if err == nil && item.Path != value {
		return item, errNotFound
	}
	return item, err
}

func (y *yandexProvider) entry(ctx context.Context, id string) (Entry, error) {
	value, err := y.resolve(ctx, id)
	if err != nil {
		return Entry{}, err
	}
	item, err := y.metadata(ctx, value)
	if err != nil {
		return Entry{}, err
	}
	return y.model(item), y.rememberPaths(ctx, []string{parentPath(value)})
}

func (y *yandexProvider) list(ctx context.Context, req browseRequest) (Directory, error) {
	result := Directory{Items: []Entry{}, Path: []PathItem{}}
	offset, err := pageOffset(req.After)
	if err != nil {
		return result, err
	}
	sort := strings.Replace(req.Sort, "updated", "modified", 1)
	switch strings.TrimPrefix(sort, "-") {
	case "", "name", "created", "modified", "size":
	default:
		return result, local.Invalid()
	}
	if sort == "" {
		sort = "name"
	}

	const listLimit = pageSize
	params := url.Values{"limit": {strconv.Itoa(listLimit)}, "offset": {strconv.Itoa(offset)}}
	var page remotePage
	var paths []string
	switch req.Resource {
	case cloudRecent:
		params.Del("offset")
		_, err = y.api(ctx, http.MethodGet, diskAPI+"/resources/last-uploaded", params, &page)
	case cloudShared:
		_, err = y.api(ctx, http.MethodGet, diskAPI+"/resources/public", params, &page)
	default:
		var value string
		value, err = y.resolve(ctx, req.Resource)
		if err != nil {
			return result, err
		}
		params.Set("path", value)
		params.Set("sort", sort)
		var folder remoteResource
		_, err = y.api(ctx, http.MethodGet, resourceURL(value), params, &folder)
		if err == nil && folder.Type != "dir" {
			return result, errNotFound
		}
		page = folder.Embedded
		if strings.HasPrefix(value, "disk:/") {
			var current = "disk:"
			for _, name := range strings.Split(strings.TrimPrefix(value, "disk:/"), "/") {
				if name == "" {
					continue
				}
				current += "/" + name
				paths = append(paths, current)
				result.Path = append(result.Path, PathItem{ID: pathID(y.token.Account, current), Name: name})
			}
		}
	}
	if err != nil {
		return result, err
	}
	finishedFolders := false
	for _, item := range page.Items {
		if req.Folders && item.Type != "dir" {
			finishedFolders = true
			break
		}
		if !strings.HasPrefix(item.Path, "disk:/") && !strings.HasPrefix(item.Path, "trash:/") {
			continue
		}
		result.Items = append(result.Items, y.model(item))
		paths = append(paths, item.Path, parentPath(item.Path))
	}
	next := offset + len(page.Items)
	if !finishedFolders && req.Resource != cloudRecent &&
		((page.Total != nil && next < *page.Total && next > offset) ||
			(page.Total == nil && len(page.Items) == listLimit)) {
		result.Next = strconv.Itoa(next)
	}
	return result, y.rememberPaths(ctx, paths)
}

func (y *yandexProvider) apply(ctx context.Context, op fileOperation, ref Ref) (*Entry, error) {
	method, endpoint := http.MethodPut, diskAPI+"/resources"
	params := url.Values{}
	if op.Operation == "mkdir" {
		target, err := y.destination(ctx, op.Parent, op.Name)
		if err != nil {
			return nil, err
		}
		params.Set("path", target)
	} else {
		origin, err := y.resolve(ctx, ref.ID)
		if err != nil {
			return nil, err
		}
		if origin == "disk:/" || origin == "trash:/" || strings.HasPrefix(origin, "trash:/") != (op.Operation == "restore") {
			return nil, local.Invalid()
		}
		params.Set("path", origin)
		switch op.Operation {
		case "move", "rename", "copy":
			parent, name := op.Parent, path.Base(origin)
			if op.Operation == "rename" {
				parent, name = pathID(y.token.Account, parentPath(origin)), op.Name
				if err := y.rememberPaths(ctx, []string{parentPath(origin)}); err != nil {
					return nil, err
				}
			}
			target, err := y.destination(ctx, parent, name)
			if err != nil {
				return nil, err
			}
			if op.Operation != "copy" && target == origin {
				return nil, nil
			}
			if strings.HasPrefix(target, origin+"/") {
				return nil, local.Invalid()
			}
			params.Set("from", origin)
			params.Set("path", target)
			params.Set("overwrite", "false")
			method = http.MethodPost
			if op.Operation == "copy" {
				endpoint += "/copy"
			} else {
				endpoint += "/move"
			}
		case "trash":
			method = http.MethodDelete
			params.Set("permanently", "false")
		case "restore":
			endpoint = diskAPI + "/trash/resources/restore"
			params.Set("overwrite", "false")
		case "publish", "unpublish":
			endpoint += "/" + op.Operation
		default:
			return nil, errUnsupported
		}
	}
	var link remoteLink
	status, err := y.api(ctx, method, endpoint, params, &link)
	if err != nil {
		return nil, err
	}
	if status == http.StatusAccepted {
		if err := y.poll(ctx, link); err != nil {
			return nil, err
		}
	}
	if op.Operation == "publish" {
		item, err := y.entry(ctx, ref.ID)
		return &item, err
	}
	return nil, nil
}

func (y *yandexProvider) destination(ctx context.Context, parent, name string) (string, error) {
	if name != strings.TrimSpace(name) || !nameOK(name) {
		return "", failure("invalidName")
	}
	folder, err := y.resolve(ctx, parent)
	if err != nil {
		return "", err
	}
	if !strings.HasPrefix(folder, "disk:/") {
		return "", local.Invalid()
	}
	return strings.TrimSuffix(folder, "/") + "/" + name, nil
}

func (y *yandexProvider) poll(ctx context.Context, link remoteLink) error {
	u, err := url.Parse(link.Href)
	if err != nil || u.Scheme != "https" || u.Host != "cloud-api.yandex.net" || u.User != nil ||
		!strings.HasPrefix(u.Path, "/v1/disk/operations/") || link.Templated {
		return errNetwork
	}
	delay := 350 * time.Millisecond
	for {
		select {
		case <-ctx.Done():
			return ctx.Err()
		case <-time.After(delay):
		}
		var result struct {
			Status string `json:"status"`
		}
		if _, err := y.api(ctx, http.MethodGet, u.String(), nil, &result); err != nil {
			var retry apiFailure
			if errors.As(err, &retry) && retry.reason == errRate {
				delay = retry.retryAfter
				continue
			}
			return err
		}
		switch result.Status {
		case "success":
			return nil
		case "failed":
			return failure("actionFailed")
		case "in-progress":
			delay = min(delay*2, 4*time.Second)
		default:
			return errNetwork
		}
	}
}

func allowedDownload(u *url.URL) bool {
	if u == nil || u.Scheme != "https" || u.User != nil || (u.Port() != "" && u.Port() != "443") {
		return false
	}
	host := strings.ToLower(u.Hostname())
	return strings.HasSuffix(host, ".yandex.net") || strings.HasSuffix(host, ".yandex.ru") ||
		strings.HasSuffix(host, ".yandex.com") || strings.HasSuffix(host, ".yandexcloud.net")
}

func (y *yandexProvider) signed(ctx context.Context, method, address string, body io.Reader, size int64) (*http.Response, error) {
	u, err := url.Parse(address)
	if err != nil || !allowedDownload(u) {
		return nil, errNetwork
	}
	client := *y.http
	client.CheckRedirect = func(req *http.Request, via []*http.Request) error {
		if len(via) >= 5 || !allowedDownload(req.URL) || req.Method != method {
			return http.ErrUseLastResponse
		}
		return nil
	}
	req, err := http.NewRequestWithContext(ctx, method, address, body)
	if err != nil {
		return nil, errNetwork
	}
	if body != nil {
		req.ContentLength = size
		req.Header.Set("Content-Type", "application/octet-stream")
	}
	resp, err := client.Do(req)
	if err != nil {
		return nil, transportFailure(ctx)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		resp.Body.Close()
		return nil, remoteStatus(resp)
	}
	return resp, nil
}

func (y *yandexProvider) download(ctx context.Context, id string) (io.ReadCloser, error) {
	value, err := y.resolve(ctx, id)
	if err != nil {
		return nil, err
	}
	var link remoteLink
	_, err = y.api(ctx, http.MethodGet, diskAPI+"/resources/download", url.Values{"path": {value}}, &link)
	if err != nil {
		return nil, err
	}
	if link.Templated {
		return nil, errNetwork
	}
	resp, err := y.signed(ctx, http.MethodGet, link.Href, nil, 0)
	if err != nil {
		return nil, err
	}
	return resp.Body, nil
}

func (y *yandexProvider) upload(ctx context.Context, value string, input io.Reader, size int64) error {
	var link remoteLink
	_, err := y.api(ctx, http.MethodGet, diskAPI+"/resources/upload", url.Values{"path": {value}, "overwrite": {"false"}}, &link)
	if err != nil {
		return err
	}
	if link.Templated {
		return errNetwork
	}
	method := http.MethodPut
	if link.Method == http.MethodPatch {
		return errUnsupported
	}
	if size == 0 {
		input = http.NoBody
	}
	resp, err := y.signed(ctx, method, link.Href, input, size)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusAccepted {
		var operation remoteLink
		if err := json.NewDecoder(io.LimitReader(resp.Body, 8192)).Decode(&operation); err != nil {
			return errNetwork
		}
		return y.poll(ctx, operation)
	}
	return nil
}

// Disk REST offers a paginated flat file listing. The Header's bounded result
// set searches immediate matches and paths already encountered during browsing.
func (d *desktopDrive) searchCloud(ctx context.Context, text string, limit int) []protocol.Result {
	ctx, cancel := context.WithTimeout(ctx, 1200*time.Millisecond)
	defer cancel()
	y, err := d.cloud(ctx)
	if err != nil {
		return nil
	}
	var result []protocol.Result
	seen := map[string]bool{}
	appendMatch := func(value string) {
		id := pathID(y.token.Account, value)
		if len(result) >= limit || seen[id] || id == cloudRoot {
			return
		}
		seen[id] = true
		result = append(result, protocol.Result{ID: id, Title: path.Base(value),
			Action: &protocol.Reference{ID: ID + ".open", Args: map[string]string{"resource": id}}})
	}
	rows, err := d.store.QueryContext(ctx, "SELECT path FROM cloud_paths WHERE account=? AND substr(path,1,6)='disk:/'", y.token.Account)
	if err == nil {
		for rows.Next() && len(result) < limit {
			var value string
			if rows.Scan(&value) == nil && strings.Contains(strings.ToLower(path.Base(value)), strings.ToLower(text)) {
				appendMatch(value)
			}
		}
		rows.Close()
	}
	if len(result) >= limit {
		return result
	}
	const searchLimit = 100
	pattern := strings.ToLower(strings.TrimSpace(text))
	for offset := 0; ctx.Err() == nil && len(result) < limit; offset += searchLimit {
		var page remotePage
		params := url.Values{"limit": {strconv.Itoa(searchLimit)}, "offset": {strconv.Itoa(offset)}, "fields": {"items.path"}}
		if _, err := y.api(ctx, http.MethodGet, diskAPI+"/resources/files", params, &page); err != nil {
			break
		}
		var matches []string
		for _, item := range page.Items {
			if strings.HasPrefix(item.Path, "disk:/") && strings.Contains(strings.ToLower(path.Base(item.Path)), pattern) {
				matches = append(matches, item.Path)
			}
		}
		if y.rememberPaths(ctx, matches) != nil {
			break
		}
		for _, match := range matches {
			appendMatch(match)
		}
		if len(page.Items) < searchLimit {
			break
		}
	}
	return result
}
