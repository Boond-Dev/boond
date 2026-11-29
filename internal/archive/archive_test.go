package archive

import (
	"bytes"
	"context"
	"strings"
	"testing"
)

func TestSanitizeHTML(t *testing.T) {
	out, err := SanitizeHTML("https://example.com/a/", []byte(`<html><head><script>alert(1)</script></head>
<body onload="x()"><a href="javascript:alert(1)" onclick="x()">bad</a>
<img src="/img.png"><a href="next">next</a><iframe src="https://evil"></iframe></body></html>`))
	if err != nil {
		t.Fatal(err)
	}
	got := string(out)
	for _, forbidden := range []string{"<script", "onload", "onclick", "javascript:", "<iframe"} {
		if strings.Contains(got, forbidden) {
			t.Fatalf("sanitized output contains %q: %s", forbidden, got)
		}
	}
	if !strings.Contains(got, "https://example.com/img.png") || !strings.Contains(got, "https://example.com/a/next") {
		t.Fatalf("relative URLs not resolved: %s", got)
	}
}

func TestCaptureRejectsPrivateHost(t *testing.T) {
	if _, err := Capture(context.Background(), "http://127.0.0.1/", Options{MaxBytes: 1024}); err != ErrInvalidOrigin {
		t.Fatalf("err=%v", err)
	}
}

func TestSanitizeTruncated(t *testing.T) {
	out, err := SanitizeHTML("https://example.com/", []byte(`<p>hello`))
	if err != nil || !bytes.Contains(out, []byte("hello")) {
		t.Fatalf("out=%s err=%v", out, err)
	}
}
