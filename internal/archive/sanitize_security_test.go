package archive

import (
	"strings"
	"testing"
)

func TestSanitizeHTMLRemovesObfuscatedSchemes(t *testing.T) {
	raw := []byte(`<html><body>
<a href="java&#9;script:alert(1)">a</a>
<a href="java&#10;script:alert(2)">b</a>
<a href="&#1;javascript:alert(3)">c</a>
<a href="https://example.com/ok">ok</a>
<img src="javascript:x" onerror="alert(1)">
<svg><script>alert(1)</script></svg>
<base href="https://evil.example/">
</body></html>`)
	out, err := SanitizeHTML("https://example.com/page", raw)
	if err != nil {
		t.Fatal(err)
	}
	html := strings.ToLower(string(out))
	for _, needle := range []string{"javascript:", "onerror", "<svg", "<base"} {
		if strings.Contains(html, needle) {
			t.Fatalf("sanitized html still contains %q: %s", needle, html)
		}
	}
	if !strings.Contains(html, "https://example.com/ok") {
		t.Fatalf("safe link lost: %s", html)
	}
}
