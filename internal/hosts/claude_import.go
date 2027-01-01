package hosts

import (
	"bytes"
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"

	"evospec/resources"
)

// A marker copied into an example is not a management boundary. In ambiguous
// Markdown prefer leaving the original file in place.
func TopLevel(src []byte) bool {
	fence, closeTag := "", ""
	for _, line := range strings.Split(string(bytes.TrimPrefix(src, []byte("\uFEFF"))), "\n") {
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

const ImportEnd = "<!-- evospec:import:end -->"
const ImportBody = "@AGENTS.md\n"

var importHeader = regexp.MustCompile(`^<!-- evospec:import format="1" file="existing" sep="([012])" sha256="([a-f0-9]{64})" -->$`)

func ImportHash(sep int) string {
	return resources.Hash([]byte(fmt.Sprintf("import|1|existing|%d\n%s", sep, ImportBody)))
}

func ImportRisk(text []byte) bool {
	return bytes.Contains(text, []byte("\x60\x60\x60")) || bytes.Contains(text, []byte("~~~")) || bytes.Contains(text, []byte("<!--"))
}

type ImportBlock struct {
	Start, End, Sep int
	NL              string
	Body            []byte
	Edited          bool
}

// ParseImport distinguishes an edited body from ambiguous boundaries. Offsets
// refer to the original bytes, including only the separators we added.
func ParseImport(src []byte) (*ImportBlock, error) {
	count := bytes.Count(bytes.ToLower(src), []byte("evospec:import"))
	if count == 0 {
		return nil, nil
	}
	bad := fmt.Errorf("CLAUDE.md 的受管导入标记或上下文不明确，已保留原文")
	i := bytes.Index(src, []byte("<!-- evospec:import "))
	if count != 2 || i < 0 || !utf8.Valid(src) || bytes.ContainsAny(resources.LF(src), "\r\x00") ||
		i > 0 && src[i-1] != '\n' && string(src[:i]) != "\uFEFF" || !TopLevel(src[:i]) {
		return nil, bad
	}
	header, _, ok := bytes.Cut(src[i:], []byte("\n"))
	m := importHeader.FindSubmatch(bytes.TrimSuffix(header, []byte("\r")))
	if !ok || m == nil {
		return nil, bad
	}
	sep := int(m[1][0] - '0')
	nl := "\n"
	if bytes.HasSuffix(header, []byte("\r")) {
		nl = "\r\n"
	}
	start := i - sep*len(nl)
	body := i + len(header) + 1
	j := bytes.Index(src, []byte(ImportEnd+nl))
	if string(m[2]) != ImportHash(sep) || start < 0 || string(src[start:i]) != strings.Repeat(nl, sep) ||
		j < body || src[j-1] != '\n' || !TopLevel(src[body:j]) {
		return nil, bad
	}
	return &ImportBlock{Start: start, End: j + len(ImportEnd+nl), Sep: sep, NL: nl, Body: src[body:j], Edited: string(resources.LF(src[body:j])) != ImportBody}, nil
}
