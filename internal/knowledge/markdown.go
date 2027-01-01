package knowledge

import (
	"net/url"
	"strings"
	"unicode"
	"unicode/utf8"
)

type mdLink struct {
	Line   int
	Target string
}

type heading struct {
	Line int
	Text string
}

// maskIgnored marks fenced code, inline code and HTML comments so example
// links inside them are not treated as real references.
func maskIgnored(src string) []bool {
	n := len(src)
	mask := make([]bool, n)
	i := 0
	for i < n {
		if strings.HasPrefix(src[i:], "<!--") {
			end := strings.Index(src[i+4:], "-->")
			stop := n
			if end >= 0 {
				stop = i + 4 + end + 3
			}
			for j := i; j < stop; j++ {
				mask[j] = true
			}
			i = stop
			continue
		}
		if atLineStart(src, i) {
			if fence, width, ok := openFence(src, i); ok {
				j := i
				for j < n && src[j] != '\n' {
					mask[j] = true
					j++
				}
				if j < n {
					mask[j] = true
					j++
				}
				for j < n {
					lineStart := j
					for j < n && src[j] != '\n' {
						j++
					}
					if closeFence(src[lineStart:j], fence, width) {
						for k := lineStart; k < j; k++ {
							mask[k] = true
						}
						if j < n {
							mask[j] = true
							j++
						}
						i = j
						break
					}
					for k := lineStart; k < j; k++ {
						mask[k] = true
					}
					if j < n {
						mask[j] = true
						j++
					}
				}
				if j >= n {
					i = n
				}
				continue
			}
		}
		if src[i] == '`' {
			run := 0
			for i+run < n && src[i+run] == '`' {
				run++
			}
			close := findClosingTicks(src, i+run, run)
			if close >= 0 {
				stop := close + run
				for j := i; j < stop; j++ {
					mask[j] = true
				}
				i = stop
				continue
			}
		}
		i++
	}
	return mask
}

func atLineStart(src string, i int) bool {
	return i == 0 || src[i-1] == '\n'
}

func openFence(src string, i int) (byte, int, bool) {
	j := i
	for j < len(src) && (src[j] == ' ' || src[j] == '\t') && j-i < 4 {
		j++
	}
	if j >= len(src) || (src[j] != '`' && src[j] != '~') {
		return 0, 0, false
	}
	ch := src[j]
	width := 0
	for j+width < len(src) && src[j+width] == ch {
		width++
	}
	if width < 3 {
		return 0, 0, false
	}
	return ch, width, true
}

func closeFence(line string, ch byte, width int) bool {
	j := 0
	for j < len(line) && (line[j] == ' ' || line[j] == '\t') && j < 4 {
		j++
	}
	n := 0
	for j+n < len(line) && line[j+n] == ch {
		n++
	}
	if n < width {
		return false
	}
	rest := strings.TrimSpace(line[j+n:])
	return rest == ""
}

func findClosingTicks(src string, start, run int) int {
	for i := start; i < len(src); i++ {
		if src[i] != '`' {
			continue
		}
		n := 0
		for i+n < len(src) && src[i+n] == '`' {
			n++
		}
		if n == run {
			return i
		}
		i += n - 1
	}
	return -1
}

func extractLinks(src string) []mdLink {
	mask := maskIgnored(src)
	var links []mdLink
	line := 1
	for i := 0; i < len(src); i++ {
		if src[i] == '\n' {
			line++
			continue
		}
		if mask[i] {
			continue
		}
		if src[i] == '!' && i+1 < len(src) && src[i+1] == '[' && !mask[i+1] {
			if link, next, ok := parseInlineLink(src, mask, i+1); ok {
				link.Line = line
				links = append(links, link)
				i = next - 1
			}
			continue
		}
		if src[i] == '[' {
			if link, next, ok := parseInlineLink(src, mask, i); ok {
				link.Line = line
				links = append(links, link)
				i = next - 1
			}
		}
	}
	return links
}

func parseInlineLink(src string, mask []bool, i int) (mdLink, int, bool) {
	if i >= len(src) || src[i] != '[' || mask[i] {
		return mdLink{}, i, false
	}
	j := i + 1
	depth := 1
	for j < len(src) && depth > 0 {
		if src[j] == '`' {
			run := 0
			for j+run < len(src) && src[j+run] == '`' {
				run++
			}
			if close := findClosingTicks(src, j+run, run); close >= 0 {
				j = close + run
				continue
			}
		}
		switch src[j] {
		case '[':
			depth++
		case ']':
			depth--
		case '\n':
			return mdLink{}, i, false
		}
		j++
	}
	if depth != 0 || j >= len(src) || src[j] != '(' || mask[j] {
		return mdLink{}, i, false
	}
	j++
	for j < len(src) && (src[j] == ' ' || src[j] == '\t') {
		j++
	}
	if j >= len(src) {
		return mdLink{}, i, false
	}
	var dest string
	if src[j] == '<' {
		k := j + 1
		for k < len(src) && src[k] != '>' && src[k] != '\n' {
			k++
		}
		if k >= len(src) || src[k] != '>' {
			return mdLink{}, i, false
		}
		dest = src[j+1 : k]
		j = k + 1
	} else {
		k := j
		depth := 0
		for k < len(src) && src[k] != '\n' {
			switch src[k] {
			case '(':
				depth++
			case ')':
				if depth == 0 {
					goto destDone
				}
				depth--
			case ' ', '\t':
				if depth == 0 {
					goto destDone
				}
			}
			k++
		}
	destDone:
		dest = src[j:k]
		j = k
	}
	for j < len(src) && (src[j] == ' ' || src[j] == '\t') {
		j++
	}
	if j < len(src) && (src[j] == '"' || src[j] == '\'' || src[j] == '(') {
		quote := src[j]
		end := byte(')')
		if quote != '(' {
			end = quote
		}
		j++
		for j < len(src) && src[j] != end && src[j] != '\n' {
			j++
		}
		if j >= len(src) || src[j] != end {
			return mdLink{}, i, false
		}
		j++
		for j < len(src) && (src[j] == ' ' || src[j] == '\t') {
			j++
		}
	}
	if j >= len(src) || src[j] != ')' {
		return mdLink{}, i, false
	}
	return mdLink{Target: dest}, j + 1, true
}

func extractHeadings(src string) []heading {
	mask := maskIgnored(src)
	lines := strings.Split(src, "\n")
	offset := 0
	var out []heading
	for i, line := range lines {
		raw := line
		if strings.HasSuffix(raw, "\r") {
			raw = strings.TrimSuffix(raw, "\r")
		}
		lineMasked := offset < len(mask) && mask[offset]
		if !lineMasked {
			if text, ok := atxHeading(raw); ok {
				out = append(out, heading{Line: i + 1, Text: text})
			} else if i+1 < len(lines) && isSetextUnderline(strings.TrimRight(lines[i+1], "\r")) && strings.TrimSpace(raw) != "" {
				out = append(out, heading{Line: i + 1, Text: strings.TrimSpace(raw)})
			}
		}
		offset += len(line) + 1
	}
	return out
}

func atxHeading(line string) (string, bool) {
	i := 0
	for i < len(line) && line[i] == ' ' && i < 3 {
		i++
	}
	if i >= len(line) || line[i] != '#' {
		return "", false
	}
	n := 0
	for i+n < len(line) && line[i+n] == '#' {
		n++
	}
	if n == 0 || n > 6 {
		return "", false
	}
	rest := line[i+n:]
	if rest != "" && rest[0] != ' ' && rest[0] != '\t' {
		return "", false
	}
	text := strings.TrimSpace(rest)
	text = strings.TrimRight(text, "#")
	text = strings.TrimSpace(text)
	return text, true
}

func isSetextUnderline(line string) bool {
	s := strings.TrimSpace(line)
	if s == "" {
		return false
	}
	ch := s[0]
	if ch != '=' && ch != '-' {
		return false
	}
	for i := 0; i < len(s); i++ {
		if s[i] != ch {
			return false
		}
	}
	return true
}

func headingPlain(text string) string {
	var b strings.Builder
	i := 0
	for i < len(text) {
		if text[i] == '`' {
			run := 0
			for i+run < len(text) && text[i+run] == '`' {
				run++
			}
			close := findClosingTicks(text, i+run, run)
			if close >= 0 {
				b.WriteString(text[i+run : close])
				i = close + run
				continue
			}
		}
		if text[i] == '[' {
			if link, next, ok := parseInlineLink(text, make([]bool, len(text)), i); ok {
				innerEnd := strings.Index(text[i:], "](")
				if innerEnd > 0 {
					b.WriteString(text[i+1 : i+innerEnd])
				} else {
					b.WriteString(link.Target)
				}
				i = next
				continue
			}
		}
		r, size := utf8.DecodeRuneInString(text[i:])
		if r == '*' || r == '_' {
			i += size
			continue
		}
		b.WriteRune(r)
		i += size
	}
	return b.String()
}

func gfmSlug(text string) string {
	text = strings.ToLower(headingPlain(text))
	var b strings.Builder
	for _, r := range text {
		switch {
		case unicode.IsLetter(r) || unicode.IsNumber(r) || unicode.Is(unicode.Mn, r) || r == '-' || r == '_':
			b.WriteRune(r)
		case r == ' ' || r == '\t':
			b.WriteByte('-')
		}
	}
	return b.String()
}

type slugger struct {
	seen map[string]int
}

func (s *slugger) unique(base string) string {
	if s.seen == nil {
		s.seen = map[string]int{}
	}
	slug := base
	for {
		if _, ok := s.seen[slug]; !ok {
			s.seen[slug] = 0
			return slug
		}
		s.seen[base]++
		slug = base + "-" + itoa(s.seen[base])
	}
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	return string(buf[i:])
}

func headingSlugs(src string) map[string]bool {
	out := map[string]bool{}
	var s slugger
	for _, h := range extractHeadings(src) {
		out[s.unique(gfmSlug(h.Text))] = true
	}
	return out
}

func splitTarget(raw string) (path, frag string, external bool) {
	raw = strings.TrimSpace(raw)
	if raw == "" {
		return "", "", false
	}
	lower := strings.ToLower(raw)
	for _, prefix := range []string{"http://", "https://", "mailto:", "file://", "ftp://", "data:", "irc://", "ssh://"} {
		if strings.HasPrefix(lower, prefix) {
			return "", "", true
		}
	}
	if strings.HasPrefix(raw, "//") {
		return "", "", true
	}
	if i := strings.Index(raw, "#"); i >= 0 {
		path, frag = raw[:i], raw[i+1:]
	} else {
		path = raw
	}
	if q := strings.Index(path, "?"); q >= 0 {
		path = path[:q]
	}
	if decoded, err := url.PathUnescape(path); err == nil {
		path = decoded
	}
	if decoded, err := url.PathUnescape(frag); err == nil {
		frag = decoded
	}
	return path, frag, false
}
