package platform

import "testing"

func TestNormalizeURLCollides(t *testing.T) {
	a, err := NormalizeURL("http://www.Example.com/a/?utm_source=x#frag")
	if err != nil {
		t.Fatal(err)
	}
	b, err := NormalizeURL("https://example.com/a")
	if err != nil {
		t.Fatal(err)
	}
	if a.DuplicateKey != b.DuplicateKey {
		t.Fatalf("keys differ: %q vs %q", a.DuplicateKey, b.DuplicateKey)
	}
	if a.Domain != "example.com" {
		t.Fatalf("domain=%q", a.Domain)
	}
}

func TestNormalizeURLKeepsPathCase(t *testing.T) {
	a, _ := NormalizeURL("https://example.com/A")
	b, _ := NormalizeURL("https://example.com/a")
	if a.DuplicateKey == b.DuplicateKey {
		t.Fatal("path case must be significant")
	}
}

func TestNormalizeURLRejectsBadScheme(t *testing.T) {
	if _, err := NormalizeURL("ftp://example.com/a"); err == nil {
		t.Fatal("expected error")
	}
	if _, err := NormalizeURL(""); err == nil {
		t.Fatal("expected error")
	}
}

func TestSlugify(t *testing.T) {
	cases := map[string]string{
		"Hello World": "hello-world",
		"  !!!  ":     "collection",
		"a/b_c.d":     "a-b-c-d",
	}
	for in, want := range cases {
		if got := Slugify(in); got != want {
			t.Errorf("Slugify(%q)=%q want %q", in, got, want)
		}
	}
}
