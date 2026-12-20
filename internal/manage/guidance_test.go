package manage

import (
	"bytes"
	"strings"
	"testing"

	"evospec/resources"
)

func TestBlockLifecycle(t *testing.T) {
	for _, prefix := range []string{"", "\uFEFF"} {
		for _, nl := range []string{"\n", "\r\n"} {
			for _, s := range []string{"", "   ", "# 约定", "abcd" + nl + "中文", "~~~js\nx\n~~~", "<!-- custom -->", "<pre>\nexample\n</pre>"} {
				for n := 0; n < 4; n++ {
					original := []byte(prefix + s + strings.Repeat(nl, n))
					b, code := parseBlock(original, true)
					if code != "" {
						t.Fatalf("%q: %s", original, code)
					}
					installed := b.replace(original, resources.Version, resources.Guide)
					tail := []byte("用户新增\n")
					modified := append(installed, tail...)
					fresh, code := parseBlock(modified, true)
					if code != "" || fresh.edited || fresh.origin != "existing" {
						t.Fatalf("%q -> %v", original, code)
					}
					if !bytes.Equal(modified, fresh.replace(modified, resources.Version, resources.Guide)) {
						t.Fatal("non-idempotent")
					}
					retained := fresh.replace(modified, "", nil)
					want := bytes.Clone(original)
					if n == 0 && s != "" {
						want = append(want, b.nl...)
					}
					if !bytes.Equal(retained, append(want, tail...)) {
						t.Fatal(string(retained))
					}
				}
			}
		}
	}
}

func editGuideBody(t *testing.T, data []byte, line string) []byte {
	t.Helper()
	if bytes.Count(data, []byte(endMarker)) != 1 {
		t.Fatal("expected one guidance block")
	}
	return bytes.Replace(data, []byte(endMarker), []byte(line+"\n"+endMarker), 1)
}

func TestRejectMalformedGuidance(t *testing.T) {
	b, _ := parseBlock(nil, false)
	x := string(b.render(resources.Version, resources.Guide))
	if len(x) == 0 {
		t.Fatal("empty")
	}
	for _, s := range []string{
		x + x, x[:len(x)-1], x[:len(x)-12], "\x00" + x, "\xff" + x,
		strings.Replace(x, "created", "existing", 1), strings.Replace(x, "evospec:begin", "broken", 1),
		strings.Replace(x, "format=\"1\"", "format=\"9\"", 1),
		strings.Replace(x, "sha256=\"", "sha256=\"extra", 1),
		"\x60\x60\x60markdown\n" + x + "\x60\x60\x60\n", "<!--\n" + x + "-->\n", "> " + x,
		"~~~~~\nsample\n~~~\n" + x, "<pre>\n" + x + "</pre>", "    " + x,
		"  <!-- example", "~~~example\nabc", string(resources.Guide),
	} {
		if _, code := parseBlock([]byte(s), true); code == "" {
			t.Errorf("accepted %.30q", s)
		}
	}
	raw := editGuideBody(t, []byte(x), "个人偏好")
	if b, c := parseBlock(raw, true); !b.edited || c != "" {
		t.Errorf("edit not recognized: %s", c)
	}
}

func FuzzGuidance(f *testing.F) {
	f.Add([]byte("line1\r\n"))
	f.Add([]byte("# hello\n"))
	f.Add([]byte("\uFEFF源码 👋"))
	f.Fuzz(func(t *testing.T, src []byte) {
		b, c := parseBlock(src, true)
		if c != "" || b.version != "" {
			return
		}
		installed := b.replace(src, resources.Version, resources.Guide)
		b, c = parseBlock(installed, true)
		if c != "" || b.edited || !bytes.Equal(b.replace(installed, "", nil), src) {
			t.Fatalf("round-trip: %s %q", c, src)
		}
	})
}
