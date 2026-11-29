package icons

import "testing"

func TestSearchAndFont(t *testing.T) {
	groups, err := Search("docker", 60)
	if err != nil {
		t.Fatal(err)
	}
	if len(groups) == 0 || len(groups[0].Icons) == 0 {
		t.Fatalf("no results: %+v", groups)
	}
	g := groups[0].Icons[0]
	if g.Glyph == "" || g.Pack == "" {
		t.Fatalf("bad icon: %+v", g)
	}
	font, ok := Font(g.Pack)
	if !ok || len(font) < 100 {
		t.Fatalf("font missing for %s", g.Pack)
	}
	if got, _ := Search("", 60); len(got) != 0 {
		t.Fatalf("empty query returned %d groups", len(got))
	}
}
