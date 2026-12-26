package manage

import (
	"bytes"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"unicode/utf8"

	"evospec/resources"
)

const endMarker = "<!-- evospec:end -->"

var startPattern = regexp.MustCompile(`^<!-- evospec:begin format="1" version="([0-9]+\.[0-9]+\.[0-9]+)" file="(existing|created)" sep="([012])" sha256="([a-f0-9]{64})" -->$`)
var indexPattern = regexp.MustCompile(`^<!-- evospec:begin format="2" file="(existing|created)" sep="([012])" sha256="([a-f0-9]{64})" -->$`)
var bom = []byte{0xef, 0xbb, 0xbf}

type block struct {
	version, origin, nl string
	sep, start, end     int
	body                []byte
	edited, index       bool
}

func checksum(version, origin string, sep int, body []byte) string {
	return resources.BlockHash(version, origin, sep, body)
}

func (b block) expectedGuide() []byte {
	return bytes.Replace(resources.Guide, []byte("EvoSpec "+resources.Version+"\n"), []byte("EvoSpec "+b.version+"\n"), 1)
}

func (b block) originalHash() string {
	if prev := resources.Previous; prev != nil && b.version == prev.Version {
		return prev.Blocks[fmt.Sprint(b.origin, b.sep)]
	}
	return checksum(b.version, b.origin, b.sep, b.expectedGuide())
}

func (b block) indexHash() string {
	return resources.Hash(append([]byte(fmt.Sprintf("2|%s|%d\n", b.origin, b.sep)), resources.Index...))
}

func (b block) render(version string, body []byte) []byte {
	var marker string
	if bytes.Equal(resources.LF(body), resources.Index) {
		marker = fmt.Sprintf(`<!-- evospec:begin format="2" file="%s" sep="%d" sha256="%s" -->`, b.origin, b.sep, b.indexHash())
	} else {
		marker = fmt.Sprintf(`<!-- evospec:begin format="1" version="%s" file="%s" sep="%d" sha256="%s" -->`, version, b.origin, b.sep, checksum(version, b.origin, b.sep, body))
	}
	return []byte(strings.Repeat(b.nl, b.sep) + marker + b.nl + strings.ReplaceAll(string(resources.LF(body)), "\n", b.nl) + endMarker + b.nl)
}

func (b block) replace(src []byte, version string, body []byte) []byte {
	var out bytes.Buffer
	out.Write(src[:b.start])
	if body != nil {
		out.Write(b.render(version, body))
	} else if b.sep > 0 && joinsLines(src[:b.start], src[b.end:]) {
		out.WriteString(b.nl)
	}
	out.Write(src[b.end:])
	return out.Bytes()
}

// If someone appended their own line after the managed region, removing
// all separators would merge it with the preceding unterminated text.
func joinsLines(prefix, suffix []byte) bool {
	return len(prefix) > 0 && len(suffix) > 0 && prefix[len(prefix)-1] != '\n' && suffix[0] != '\n' && suffix[0] != '\r'
}

// A marker copied into an example is not a management boundary. In ambiguous
// Markdown prefer leaving the original file in place.
func topLevel(src []byte) bool {
	fence, closeTag := "", ""
	for _, line := range strings.Split(string(bytes.TrimPrefix(src, bom)), "\n") {
		s := strings.ToLower(strings.TrimLeft(line, " \t>"))
		if fence != "" {
			seq := strings.TrimLeft(s, fence[:1])
			if len(s)-len(seq) >= len(fence) && strings.TrimSpace(seq) == "" {
				fence = ""
			}
			continue
		}
		if closeTag == "" && (strings.HasPrefix(s, "\x60\x60\x60") || strings.HasPrefix(s, "~~~")) {
			fence = s[:len(s)-len(strings.TrimLeft(s, s[:1]))]
			continue
		}
		for len(s) > 0 {
			if closeTag != "" {
				_, rest, ok := strings.Cut(s, closeTag)
				if !ok {
					break
				}
				closeTag = ""
				s = rest
				continue
			}
			_, s, _ = strings.Cut(s, "<")
			switch {
			case strings.HasPrefix(s, "!--"):
				closeTag = "-->"
			case strings.HasPrefix(s, "pre>") || strings.HasPrefix(s, "pre "):
				closeTag = "</pre>"
			case strings.HasPrefix(s, "code>") || strings.HasPrefix(s, "code "):
				closeTag = "</code>"
			case strings.HasPrefix(s, "script>"):
				closeTag = "</script>"
			case strings.HasPrefix(s, "style>"):
				closeTag = "</style>"
			}
		}
	}
	return fence == "" && closeTag == ""
}

func parseBlock(src []byte, exists bool) (block, string) {
	b := block{start: len(src), end: len(src), origin: "existing", nl: "\n"}
	if !exists {
		b.origin = "created"
	}
	normalized := resources.LF(src)
	if !utf8.Valid(src) || bytes.ContainsAny(normalized, "\r\x00") {
		return b, "UNSUPPORTED_TEXT"
	}
	text := bytes.TrimPrefix(src, bom)
	if bytes.Contains(text, []byte("\r\n")) {
		b.nl = "\r\n"
	}
	lower := bytes.ToLower(src)
	markers := bytes.Count(lower, []byte("evospec:begin")) + bytes.Count(lower, []byte("evospec:end"))
	if markers == 0 {
		if bytes.Contains(lower, []byte("本项目已启用 evospec")) || bytes.Contains(text, []byte("@evospec/guidance.md")) || !topLevel(src) {
			return b, "GUIDANCE_AMBIGUOUS"
		}
		if len(text) > 0 {
			if !bytes.HasSuffix(text, []byte("\n")) {
				b.sep = 2
			} else if !bytes.HasSuffix(normalized, []byte("\n\n")) {
				b.sep = 1
			}
		}
		return b, ""
	}
	const bad = "GUIDANCE_AMBIGUOUS"
	if markers != 2 {
		return b, bad
	}
	i := bytes.Index(src, []byte("<!-- evospec:begin "))
	if i < 0 || (!bytes.Equal(src[:i], bom) && i > 0 && src[i-1] != '\n') || !topLevel(src[:i]) {
		return b, bad
	}
	header, _, ok := bytes.Cut(src[i:], []byte("\n"))
	if !ok {
		return b, bad
	}
	b.nl = "\n"
	if bytes.HasSuffix(header, []byte("\r")) {
		b.nl = "\r\n"
	}
	line := string(bytes.TrimSuffix(header, []byte("\r")))
	var digest string
	if m := indexPattern.FindStringSubmatch(line); m != nil {
		b.index, b.origin, digest = true, m[1], m[3]
		b.sep, _ = strconv.Atoi(m[2])
	} else if m := startPattern.FindStringSubmatch(line); m != nil && resources.ValidVersion(m[1]) {
		b.version, b.origin, digest = m[1], m[2], m[4]
		b.sep, _ = strconv.Atoi(m[3])
	} else if strings.HasPrefix(line, `<!-- evospec:begin format="`) && !strings.HasPrefix(line, `<!-- evospec:begin format="1"`) && !strings.HasPrefix(line, `<!-- evospec:begin format="2"`) {
		return b, "FORMAT_UNSUPPORTED"
	} else {
		return b, bad
	}
	b.start = i - b.sep*len(b.nl)
	if b.start < 0 || string(src[b.start:i]) != strings.Repeat(b.nl, b.sep) ||
		(b.origin == "created" && b.sep != 0) {
		return b, bad
	}
	start := i + len(header) + 1
	j := bytes.Index(src, []byte(endMarker+b.nl))
	if j <= start || src[j-1] != '\n' {
		return b, bad
	}
	b.end = j + len(endMarker) + len(b.nl)
	b.body = src[start:j]
	if !topLevel(b.body) {
		return b, bad
	}
	if b.index {
		if digest != b.indexHash() {
			return b, bad
		}
		b.edited = !bytes.Equal(resources.LF(b.body), resources.Index)
		return b, ""
	}
	if checksum(b.version, b.origin, b.sep, b.body) != digest {
		// Explicit replacement is only offered if the original boundary
		// fields can be recovered from our own known release.
		if b.originalHash() != digest {
			return b, bad
		}
		b.edited = true
	} else {
		if !bytes.HasPrefix(resources.LF(b.body), []byte("## 本项目已启用 EvoSpec "+b.version+"\n")) {
			return b, bad
		}
		if b.version == resources.Version && !bytes.Equal(resources.LF(b.body), resources.Guide) {
			return b, "VERSION_CONFLICT"
		}
	}
	return b, ""
}
