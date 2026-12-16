package plugins

import (
	"context"
	"crypto/tls"
	"encoding/xml"
	"errors"
	"io"
	"mime"
	"net"
	"net/http"
	"net/netip"
	"net/url"
	"strings"
	"unicode"
	"unicode/utf8"
)

const linkMetadataGrant = "link.metadata"
const linkMetadataFetch = "link.metadata.fetch"
const maxMetadataHTML = 512 << 10

var metadataSlots = make(chan struct{}, 2)
var metadataDenied = errors.New("metadata target unavailable")

type linkMetadata struct {
	Title string `json:"title"`
	Description string `json:"description"`
	SiteName string `json:"siteName"`
}

// Initial contract: public DNS names, HTTPS and the default TLS port.
// Never pass arbitrary schemes, userinfo, local hostnames or IP literals.
func validMetadataURL(raw string) bool {
	if !validExternalURL(raw) || !strings.HasPrefix(raw, "https://") {
		return false
	}
	u, err := url.Parse(raw)
	if err != nil || u.Port() != "" && u.Port() != "443" {
		return false
	}
	host := strings.ToLower(u.Hostname())
	if !strings.Contains(host, ".") || net.ParseIP(host) != nil {
		return false
	}
	for _, suffix := range []string{".local", ".localhost", ".internal", ".home.arpa", ".onion", ".test", ".invalid", ".example"} {
		if strings.HasSuffix(host, suffix) {
			return false
		}
	}
	return true
}

// IsGlobalUnicast alone also permits RFC1918 and some special-use ranges.
// Limit this initial transport to public IPv4, including exclusion of CGNAT,
// link-local metadata endpoints, benchmark and documentation ranges.
var metadataBlocked = []netip.Prefix{
	netip.MustParsePrefix("0.0.0.0/8"), netip.MustParsePrefix("10.0.0.0/8"),
	netip.MustParsePrefix("100.64.0.0/10"), netip.MustParsePrefix("127.0.0.0/8"),
	netip.MustParsePrefix("169.254.0.0/16"), netip.MustParsePrefix("172.16.0.0/12"),
	netip.MustParsePrefix("192.0.0.0/24"), netip.MustParsePrefix("192.0.2.0/24"),
	netip.MustParsePrefix("192.88.99.0/24"), netip.MustParsePrefix("192.168.0.0/16"),
	netip.MustParsePrefix("198.18.0.0/15"), netip.MustParsePrefix("198.51.100.0/24"),
	netip.MustParsePrefix("203.0.113.0/24"), netip.MustParsePrefix("224.0.0.0/3"),
}

func publicMetadataIP(ip netip.Addr) bool {
	if !ip.Is4() || !ip.IsGlobalUnicast() {
		return false
	}
	for _, prefix := range metadataBlocked {
		if prefix.Contains(ip) {
			return false
		}
	}
	return true
}

func fetchLinkMetadata(ctx context.Context, raw string) (linkMetadata, error) {
	if !validMetadataURL(raw) {
		return linkMetadata{}, metadataDenied
	}
	select {
	case metadataSlots <- struct{}{}:
		defer func(){ <-metadataSlots }()
	case <-ctx.Done():
		return linkMetadata{}, ctx.Err()
	default:
		return linkMetadata{}, metadataDenied
	}
	u, _ := url.Parse(raw)
	host := u.Hostname()
	// Resolve once, without search-suffix expansion. Reject mixed public/private
	// answers rather than selecting a private fallback after a failed dial.
	ips, err := net.DefaultResolver.LookupNetIP(ctx, "ip4", host + ".")
	if err != nil || len(ips) == 0 || len(ips) > 16 {
		return linkMetadata{}, metadataDenied
	}
	for _, ip := range ips {
		if !publicMetadataIP(ip) {
			return linkMetadata{}, metadataDenied
		}
	}
	transport := &http.Transport{
		Proxy: nil,
		DisableCompression: true,
		DisableKeepAlives: true,
		MaxResponseHeaderBytes: 32 << 10,
		TLSClientConfig: &tls.Config{MinVersion: tls.VersionTLS12},
		DialContext: func(ctx context.Context, network, address string) (net.Conn, error) {
			target, port, err := net.SplitHostPort(address)
			if err != nil || !strings.EqualFold(target, host) || port != "443" {
				return nil, metadataDenied
			}
			// Pin the connection to the validated IP, preserving the original
			// hostname for TLS verification. No second DNS lookup, no proxy.
			return (&net.Dialer{}).DialContext(ctx, "tcp4", net.JoinHostPort(ips[0].String(), port))
		},
	}
	defer transport.CloseIdleConnections()
	client := &http.Client{Transport: transport, CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}
	request, err := http.NewRequestWithContext(ctx, http.MethodGet, raw, nil)
	if err != nil {
		return linkMetadata{}, metadataDenied
	}
	request.Header.Set("Accept", "text/html")
	request.Header.Set("Accept-Encoding", "identity")
	request.Header.Set("User-Agent", "Milo-Link-Metadata/1")
	response, err := client.Do(request)
	if err != nil {
		return linkMetadata{}, metadataDenied
	}
	defer response.Body.Close()
	kind, params, err := mime.ParseMediaType(response.Header.Get("Content-Type"))
	encoding := strings.TrimSpace(response.Header.Get("Content-Encoding"))
	if response.StatusCode != http.StatusOK || err != nil || kind != "text/html" ||
		(encoding != "" && !strings.EqualFold(encoding, "identity")) ||
		(params["charset"] != "" && !strings.EqualFold(params["charset"], "utf-8")) {
		return linkMetadata{}, metadataDenied
	}
	return readLinkMetadata(response.Body)
}

// Conservative, bounded head-only parser. This is not a browser or an HTML
// sanitizer: unsupported/malformed pages may require manual metadata. Only
// plain text is returned, never tags, image URLs, scripts or response bytes.
func readLinkMetadata(input io.Reader) (linkMetadata, error) {
	decoder := xml.NewDecoder(io.LimitReader(input, maxMetadataHTML))
	decoder.Strict = false
	decoder.AutoClose = xml.HTMLAutoClose
	decoder.Entity = xml.HTMLEntity
	var title, description, ogTitle, ogDescription, siteName string
	var head, inTitle bool
	var ignored string
	for {
		token, err := decoder.RawToken()
		if err != nil {
			return linkMetadata{}, metadataDenied
		}
		switch t := token.(type) {
		case xml.StartElement:
			name := strings.ToLower(t.Name.Local)
			if ignored != "" {
				continue
			}
			if name == "head" {
				head = true
			}
			if name == "body" {
				return finishLinkMetadata(title, description, ogTitle, ogDescription, siteName)
			}
			if !head {
				continue
			}
			switch name {
			case "script", "style", "template", "noscript":
				ignored = name
			case "title":
				inTitle = true
			case "meta":
				var key, property, value string
				for _, attr := range t.Attr {
					switch strings.ToLower(attr.Name.Local) {
					case "name":
						key = strings.ToLower(attr.Value)
					case "property":
						property = strings.ToLower(attr.Value)
					case "content":
						value = attr.Value
					}
				}
				if key == "description" && description == "" { description = value }
				if property == "og:title" && ogTitle == "" { ogTitle = value }
				if property == "og:description" && ogDescription == "" { ogDescription = value }
				if property == "og:site_name" && siteName == "" { siteName = value }
			}
		case xml.EndElement:
			name := strings.ToLower(t.Name.Local)
			if ignored != "" {
				if name == ignored { ignored = "" }
				continue
			}
			if name == "title" { inTitle = false }
			if name == "head" && head {
				return finishLinkMetadata(title, description, ogTitle, ogDescription, siteName)
			}
		case xml.CharData:
			if head && inTitle && ignored == "" && len(title) < 4096 {
				title += string(t)
			}
		}
	}
}

func finishLinkMetadata(title, description, ogTitle, ogDescription, siteName string) (linkMetadata, error) {
	if ogTitle != "" { title = ogTitle }
	if ogDescription != "" { description = ogDescription }
	value := linkMetadata{Title: boundedMetadataText(title, 256), Description: boundedMetadataText(description, 1024), SiteName: boundedMetadataText(siteName, 128)}
	if value.Title == "" && value.Description == "" && value.SiteName == "" { return linkMetadata{}, metadataDenied }
	return value, nil
}

func boundedMetadataText(value string, limit int) string {
	value = strings.Join(strings.FieldsFunc(value, func(r rune) bool {
		return unicode.IsSpace(r) || unicode.IsControl(r) || r == utf8.RuneError
	}), " ")
	var out strings.Builder
	units := 0
	for _, r := range value {
		n := 1
		if r > 0xffff { n = 2 }
		if units+n > limit { break }
		units += n
		out.WriteRune(r)
	}
	return strings.TrimSpace(out.String())
}
