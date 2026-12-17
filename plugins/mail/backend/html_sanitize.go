package backend

import (
	"html"
	"regexp"
	"strconv"
	"strings"

	xhtml "golang.org/x/net/html"
)

// The result is a freshly generated fragment, not a modified copy of
// attacker-supplied markup. No URL-bearing attribute survives this policy.
// CID placeholders contain only validated numeric IMAP section paths.
const (
	maxSafeHTMLBytes = 16 << 10
	maxSafeHTMLNodes = 1024
	maxSafeHTMLDepth = 32
)

type safeMailHTML struct {
	HTML           string
	Text           string
	Images         int
	Links          int
	Partial        bool
	InlineSections []string
}

var mailHTMLTags = func() map[string]bool {
	tags := strings.Fields("div span p br hr wbr h1 h2 h3 h4 h5 h6 blockquote pre code b i u s strong em mark small sub sup del ins strike abbr cite q kbd samp bdi ul ol li dl dt dd table thead tbody tfoot tr th td caption colgroup col center font big tt address")
	result := make(map[string]bool, len(tags))
	for _, tag := range tags {
		result[tag] = true
	}
	return result
}()

var mailHTMLDrop = func() map[string]bool {
	tags := strings.Fields("head script style template noscript iframe frame frameset object embed applet svg math form input textarea select option button audio video canvas map area link meta base portal title")
	result := make(map[string]bool, len(tags))
	for _, tag := range tags {
		result[tag] = true
	}
	return result
}()

var safeColor = regexp.MustCompile(`^(#[0-9a-f]{3}|#[0-9a-f]{6}|black|white|red|green|blue|gray|grey|navy|teal|maroon|purple|silver|transparent)$`)
var safeLength = regexp.MustCompile(`^[0-9]{1,3}(px|%)$`)

func safeMailStyle(raw string) string {
	// Strict property/value grammar. No escapes, functions, custom
	// properties, URLs, positioning, imports, or arbitrary CSS tokens.
	var result []string
	for _, declaration := range strings.Split(raw, ";") {
		key, value, ok := strings.Cut(declaration, ":")
		if !ok {
			continue
		}
		key, value = strings.ToLower(strings.TrimSpace(key)), strings.ToLower(strings.TrimSpace(value))
		allowed := false
		switch key {
		case "color", "background-color":
			allowed = safeColor.MatchString(value)
		case "text-align":
			allowed = value == "left" || value == "right" || value == "center" || value == "justify"
		case "font-weight":
			allowed = value == "normal" || value == "bold" || value == "400" || value == "600" || value == "700"
		case "font-style":
			allowed = value == "normal" || value == "italic"
		case "text-decoration":
			allowed = value == "none" || value == "underline" || value == "line-through"
		case "font-size":
			if strings.HasSuffix(value, "px") && safeLength.MatchString(value) {
				n, _ := strconv.Atoi(strings.TrimSuffix(value, "px"))
				allowed = n >= 9 && n <= 48
			}
		}
		if allowed {
			result = append(result, key+":"+value)
		}
		if len(result) >= 12 {
			break
		}
	}
	return strings.Join(result, ";")
}

func safeMailAttrs(node *xhtml.Node, tag string) string {
	var out strings.Builder
	seen := make(map[string]bool)
	for _, attr := range node.Attr {
		if attr.Namespace != "" || seen[attr.Key] {
			continue
		}
		seen[attr.Key] = true
		key, value := attr.Key, strings.TrimSpace(attr.Val)
		switch key {
		case "style":
			value = safeMailStyle(value)
		case "align":
			value = strings.ToLower(value)
			if value != "left" && value != "right" && value != "center" && value != "justify" {
				continue
			}
		case "dir":
			value = strings.ToLower(value)
			if value != "ltr" && value != "rtl" && value != "auto" {
				continue
			}
		case "colspan", "rowspan":
			if tag != "td" && tag != "th" {
				continue
			}
			n, err := strconv.Atoi(value)
			if err != nil || n < 1 || n > 20 {
				continue
			}
			value = strconv.Itoa(n)
		case "color", "bgcolor":
			value = strings.ToLower(value)
			if !safeColor.MatchString(value) {
				continue
			}
		default:
			continue
		}
		if value != "" {
			out.WriteString(" " + key + "=\"" + html.EscapeString(value) + "\"")
		}
	}
	return out.String()
}

func mailHTMLAttr(node *xhtml.Node, name string) string {
	for _, a := range node.Attr {
		if a.Namespace == "" && a.Key == name {
			return a.Val
		}
	}
	return ""
}

func sanitizeMailHTML(raw string) safeMailHTML {
	return sanitizeMailHTMLWithCID(raw, nil)
}

func sanitizeMailHTMLWithCID(raw string, parts []mimePart) safeMailHTML {
	var result safeMailHTML
	candidates := inlineCandidates(parts)
	inlineOccurrences := 0
	seen := make(map[string]bool)
	if len(raw) > maxHTMLBytes {
		raw = boundedUTF8(raw, maxHTMLBytes)
		result.Partial = true
	}
	doc, err := xhtml.Parse(strings.NewReader(raw))
	if err != nil {
		result.Partial = true
		return result
	}
	var out, text strings.Builder
	nodes := 0
	overflow := false
	write := func(value string) {
		if out.Len()+len(value) > maxSafeHTMLBytes {
			overflow = true
			return
		}
		if !overflow {
			out.WriteString(value)
		}
	}
	var walk func(*xhtml.Node, int)
	walk = func(node *xhtml.Node, depth int) {
		if nodes >= maxSafeHTMLNodes || depth > maxSafeHTMLDepth {
			result.Partial = true
			return
		}
		nodes++
		switch node.Type {
		case xhtml.TextNode:
			write(html.EscapeString(node.Data))
			if text.Len() < maxTextBytes {
				text.WriteString(boundedUTF8(node.Data, maxTextBytes-text.Len()))
			}
			return
		case xhtml.DocumentNode:
			// Only inspect the parsed document tree.
		case xhtml.ElementNode:
			if node.Namespace != "" || mailHTMLDrop[node.Data] {
				return
			}
			switch node.Data {
			case "img", "picture":
				section := ""
				if node.Data == "img" {
					section = candidates[parseCIDURL(mailHTMLAttr(node, "src"))]
				}
				if section != "" && inlineOccurrences < 8 && (seen[section] || len(result.InlineSections) < maxInlineImages) {
					inlineOccurrences++
					if !seen[section] {
						seen[section] = true
						result.InlineSections = append(result.InlineSections, section)
					}
					write("<span data-mail-inline=\"" + section + "\"></span>")
				} else {
					result.Images++
				}
				alt := mailHeader(mailHTMLAttr(node, "alt"))
				if alt != "" {
					write("<span>" + html.EscapeString(alt) + "</span>")
					if text.Len() < maxTextBytes {
						text.WriteString(boundedUTF8(alt, maxTextBytes-text.Len()))
					}
				}
				return
			case "a":
				if mailHTMLAttr(node, "href") != "" {
					result.Links++
				}
				// Display label only. No click, navigation, or URL escape
				// until the host supplies an explicit safe-open contract.
				write("<span>")
				for child := node.FirstChild; child != nil && nodes < maxSafeHTMLNodes; child = child.NextSibling {
					walk(child, depth+1)
				}
				write("</span>")
				return
			}
		default:
			return
		}
		tag := ""
		if node.Type == xhtml.ElementNode && mailHTMLTags[node.Data] {
			tag = node.Data
			write("<" + tag + safeMailAttrs(node, tag) + ">")
			switch tag {
			case "br", "hr", "wbr", "col":
				if text.Len() < maxTextBytes {
					text.WriteByte('\n')
				}
				return
			}
		}
		for child := node.FirstChild; child != nil; child = child.NextSibling {
			if nodes >= maxSafeHTMLNodes {
				result.Partial = true
				break
			}
			walk(child, depth+1)
		}
		if tag != "" {
			write("</" + tag + ">")
			switch tag {
			case "div", "p", "li", "tr", "h1", "h2", "h3", "h4", "h5", "h6", "blockquote", "pre":
				if text.Len() < maxTextBytes {
					text.WriteByte('\n')
				}
			}
		}
	}
	walk(doc, 0)
	result.Text = strings.TrimSpace(text.String())
	if overflow {
		// Never slice serialized markup at an arbitrary byte boundary.
		// Fall back to the bounded plain-text projection instead.
		result.Partial = true
		result.InlineSections = nil
		return result
	}
	if result.Text != "" || len(result.InlineSections) != 0 {
		result.HTML = out.String()
	}
	return result
}
