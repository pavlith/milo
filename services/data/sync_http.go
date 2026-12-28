package data

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"
)

const recordSyncTimeout = 30 * time.Second

// RecordSyncHandler exchanges one transaction in either direction. Mount it on
// a TLS server with header and request timeouts. Pairing is configured locally.
func (s *Service) RecordSyncHandler(pair SyncPair) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.TLS == nil {
			http.Error(w, "TLS required", http.StatusForbidden)
			return
		}
		if r.Method != http.MethodPost {
			w.Header().Set("Allow", http.MethodPost)
			w.WriteHeader(http.StatusMethodNotAllowed)
			return
		}

		ctx, cancel := context.WithTimeout(r.Context(), recordSyncTimeout)
		defer cancel()
		r.Body = http.MaxBytesReader(w, r.Body, maxSyncBytes)
		wire, err := io.ReadAll(r.Body)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}
		if err := s.ImportRecords(ctx, pair, wire); err != nil {
			switch err {
			case ErrSyncConflict:
				w.WriteHeader(http.StatusConflict)
			case ErrUnavailable:
				w.WriteHeader(http.StatusServiceUnavailable)
			default:
				w.WriteHeader(http.StatusForbidden)
			}
			return
		}
		wire, err = s.ExportRecords(ctx, pair)
		if err != nil {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		w.Header().Set("Content-Type", "application/octet-stream")
		w.Header().Set("Cache-Control", "no-store")
		_, _ = w.Write(wire)
	})
}

// ExchangeRecords performs a single round trip with the peer. The caller
// configures TLS trust. Retrying after a lost response resumes from the durable
// checkpoints on both devices.
func (s *Service) ExchangeRecords(ctx context.Context, pair SyncPair, endpoint string, client *http.Client) error {
	target, err := url.Parse(endpoint)
	if err != nil || target.Scheme != "https" || target.Hostname() == "" || target.User != nil || target.Fragment != "" {
		return ErrInvalid
	}
	ctx, cancel := context.WithTimeout(ctx, recordSyncTimeout)
	defer cancel()
	wire, err := s.ExportRecords(ctx, pair)
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, target.String(), bytes.NewReader(wire))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/octet-stream")
	transport := *http.DefaultClient
	if client != nil {
		transport = *client
	}
	transport.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	resp, err := transport.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	switch resp.StatusCode {
	case http.StatusOK:
	case http.StatusConflict:
		return ErrSyncConflict
	default:
		return fmt.Errorf("record sync peer returned HTTP %d", resp.StatusCode)
	}
	wire, err = io.ReadAll(io.LimitReader(resp.Body, maxSyncBytes+1))
	if err != nil {
		return err
	}
	return s.ImportRecords(ctx, pair, wire)
}
