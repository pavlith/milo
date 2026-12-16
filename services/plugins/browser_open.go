package plugins

import (
    "net/url"
    "regexp"
    "strconv"
    "strings"
)

const browserOpenGrant = "browser.open"

var browserHostLabel = regexp.MustCompile("^[a-zA-Z0-9]([a-zA-Z0-9-]{0,61}[a-zA-Z0-9])?$")

// Strict, bounded HTTP(S) URLs only. This authorizes a user-visible browser
// request, not network access by the host. Never canonicalize to a different
// destination after confirmation.
func validExternalURL(raw string) bool {
    if len(raw) == 0 || len(raw) > 2048 || !(strings.HasPrefix(raw, "https://") || strings.HasPrefix(raw, "http://")) {
        return false
    }
    for i, r := range raw {
        if r < 33 || r > 126 || r == 96 || strings.ContainsRune("\\<>\"", r) {
            return false
        }
        if r == '%' {
            if i+2 >= len(raw) { return false }
            for _, c := range raw[i+1:i+3] {
                if !strings.ContainsRune("0123456789abcdefABCDEF", c) { return false }
            }
        }
    }
    parsed, err := url.Parse(raw)
    if err != nil || parsed.User != nil || parsed.Opaque != "" || parsed.Host == "" {
        return false
    }
    host := parsed.Hostname()
    if host == "" || len(host) > 253 { return false }
    for _, label := range strings.Split(host, ".") {
        if !browserHostLabel.MatchString(label) { return false }
    }
    if strings.Contains(parsed.Host, ":") {
        port, err := strconv.Atoi(parsed.Port())
        if err != nil || port < 1 || port > 65535 { return false }
    }
    return true
}
