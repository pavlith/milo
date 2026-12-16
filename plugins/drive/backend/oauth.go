package backend

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"io"
	"net/http"
	"net/url"
	"os/exec"
	"regexp"
	"strings"
	"time"
)

const oauthHost = "https://oauth.yandex.ru"
const credentialID = "yandex-oauth"

type credentialStore interface {
	Get(context.Context, string) ([]byte, error)
	Set(context.Context, string, []byte) error
	Delete(context.Context, string) error
}

type oauthToken struct {
	Access       string    `json:"access"`
	Expires      time.Time `json:"expires"`
	Account      string    `json:"account"`
	Refresh      string    `json:"refresh,omitempty"`
	ClientID     string    `json:"clientID,omitempty"`
	ClientSecret string    `json:"clientSecret,omitempty"`
}

type oauthAttempt struct {
	clientID string
	verifier string
	expires  time.Time
}

var oauthClientID = regexp.MustCompile(`^[a-zA-Z0-9_-]{16,128}$`)
var oauthCode = regexp.MustCompile(`^[a-zA-Z0-9_-]{4,128}$`)

func shellOpen(value string) error {
	command := exec.Command("xdg-open", value)
	if err := command.Start(); err != nil {
		return errUnsupported
	}
	go func() { _ = command.Wait() }()
	return nil
}

func (d *desktopDrive) beginAuth(ctx context.Context, clientID string) (string, error) {
	clientID = strings.TrimSpace(clientID)
	if !oauthClientID.MatchString(clientID) {
		return "", failure("invalidClientID")
	}
	random := make([]byte, 32)
	_, _ = rand.Read(random)
	verifier := base64.RawURLEncoding.EncodeToString(random)
	hash := sha256.Sum256([]byte(verifier))
	params := url.Values{
		"client_id": {clientID}, "response_type": {"code"}, "code_challenge_method": {"S256"},
		"code_challenge": {base64.RawURLEncoding.EncodeToString(hash[:])},
		"redirect_uri":   {oauthHost + "/verification_code"},
		"force_confirm":  {"yes"},
	}
	address := oauthHost + "/authorize?" + params.Encode()
	d.mu.Lock()
	d.attempt = oauthAttempt{clientID, verifier, time.Now().Add(10 * time.Minute)}
	d.mu.Unlock()
	// Also return the public URL so it can be copied if the desktop cannot launch a browser.
	_ = d.open(address)
	return address, ctx.Err()
}

func (d *desktopDrive) finishAuth(ctx context.Context, code, clientSecret string) error {
	if len(clientSecret) > 512 || strings.ContainsAny(clientSecret, "\r\n") {
		return failure("invalidClientSecret")
	}
	code = strings.TrimSpace(code)
	if !oauthCode.MatchString(code) {
		return failure("invalidCode")
	}
	d.mu.Lock()
	attempt := d.attempt
	d.mu.Unlock()
	if attempt.verifier == "" || time.Now().After(attempt.expires) {
		return failure("authExpired")
	}
	form := url.Values{"grant_type": {"authorization_code"}, "client_id": {attempt.clientID},
		"code": {code}, "code_verifier": {attempt.verifier}}
	if clientSecret != "" {
		form.Set("client_secret", clientSecret)
	}
	token, err := d.exchangeToken(ctx, form, failure("invalidCode"))
	if err != nil {
		return err
	}
	token.ClientID, token.ClientSecret = attempt.clientID, clientSecret
	disk, err := (&yandexProvider{store: d.store, http: d.http, token: token}).quota(ctx)
	if err != nil {
		return err
	}
	token.Account = disk.User.UID
	if token.Account == "" {
		token.Account = disk.User.Login
	}
	if token.Account == "" {
		return errAuth
	}
	encoded, err := json.Marshal(token)
	if err != nil {
		return err
	}

	d.mu.Lock()
	defer d.mu.Unlock()
	if d.attempt != attempt {
		return failure("authExpired")
	}
	if d.activeTransfersLocked() {
		return failure("transfersActive")
	}
	d.authMu.Lock()
	defer d.authMu.Unlock()
	if err := d.credentials.Set(ctx, credentialID, encoded); err != nil {
		return err
	}
	d.resetAccountLocked()
	return nil
}

// exchangeToken never returns token values in errors or writes them to logs.
func (d *desktopDrive) exchangeToken(ctx context.Context, form url.Values, invalid failure) (oauthToken, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, oauthHost+"/token", strings.NewReader(form.Encode()))
	if err != nil {
		return oauthToken{}, errNetwork
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	client := *d.http
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	resp, err := client.Do(req)
	if err != nil {
		return oauthToken{}, transportFailure(ctx)
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusBadRequest || resp.StatusCode == http.StatusUnauthorized {
		return oauthToken{}, invalid
	}
	if resp.StatusCode != http.StatusOK {
		return oauthToken{}, remoteStatus(resp)
	}
	var reply struct {
		Access  string `json:"access_token"`
		Refresh string `json:"refresh_token"`
		Expires int64  `json:"expires_in"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, 64<<10)).Decode(&reply); err != nil || reply.Access == "" {
		return oauthToken{}, errAuth
	}
	token := oauthToken{Access: reply.Access, Refresh: reply.Refresh}
	if reply.Expires > 0 && reply.Expires <= 10*365*24*60*60 {
		token.Expires = time.Now().Add(time.Duration(reply.Expires) * time.Second)
	}
	return token, nil
}

func (d *desktopDrive) disconnect(ctx context.Context) error {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.activeTransfersLocked() {
		return failure("transfersActive")
	}
	d.authMu.Lock()
	defer d.authMu.Unlock()
	if err := d.credentials.Delete(ctx, credentialID); err != nil {
		return err
	}
	d.resetAccountLocked()
	return nil
}

func (d *desktopDrive) resetAccountLocked() {
	d.attempt = oauthAttempt{}
	d.accountCancel()
	d.accountContext, d.accountCancel = context.WithCancel(d.ctx)
	d.syncRunning = false
	d.syncStatus = metadataSyncStatus{}
	d.previews = nil
	d.operations = make(map[string]*operationResult)
	d.transfers = nil
}

func (d *desktopDrive) cloud(ctx context.Context) (*yandexProvider, error) {
	// Serialize keyring access and refresh-token rotation. Account changes take
	// d.mu before authMu; this path never acquires d.mu.
	d.authMu.Lock()
	defer d.authMu.Unlock()
	raw, err := d.credentials.Get(ctx, credentialID)
	if err != nil {
		return nil, err
	}
	var token oauthToken
	if err := json.Unmarshal(raw, &token); err != nil || token.Access == "" || token.Account == "" {
		return nil, errAuth
	}
	if !token.Expires.IsZero() && time.Until(token.Expires) <= time.Minute {
		if token.Refresh != "" && token.ClientID != "" {
			form := url.Values{"grant_type": {"refresh_token"}, "refresh_token": {token.Refresh}, "client_id": {token.ClientID}}
			if token.ClientSecret != "" {
				form.Set("client_secret", token.ClientSecret)
			}
			next, err := d.exchangeToken(ctx, form, errAuth)
			if err != nil {
				if !time.Now().Before(token.Expires) || ctx.Err() != nil {
					return nil, err
				}
			} else {
				next.Account, next.ClientID, next.ClientSecret = token.Account, token.ClientID, token.ClientSecret
				if next.Refresh == "" {
					next.Refresh = token.Refresh
				}
				encoded, err := json.Marshal(next)
				if err != nil {
					return nil, err
				}
				if err := d.credentials.Set(ctx, credentialID, encoded); err != nil {
					return nil, err
				}
				token = next
			}
		} else if !time.Now().Before(token.Expires) {
			return nil, errAuth
		}
	}
	return &yandexProvider{store: d.store, http: d.http, token: token}, nil
}
