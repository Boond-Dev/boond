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
	featured, _ := Search("", 60)
	if len(featured) != 1 || featured[0].Title != "Icons8 Flat Color" || len(featured[0].Icons) < 10 {
		t.Fatalf("unexpected featured icons: %+v", featured)
	}
}

func TestIcons8Asset(t *testing.T) {
	groups, err := Search("bookmark", 60)
	if err != nil {
		t.Fatal(err)
	}
	var found *Icon
	for gi := range groups {
		for ii := range groups[gi].Icons {
			if groups[gi].Icons[ii].Pack == "i8" {
				found = &groups[gi].Icons[ii]
				break
			}
		}
	}
	if found == nil || found.Asset == "" || found.Glyph != "" {
		t.Fatalf("Icons8 icon not found: %+v", groups)
	}
	data, contentType, ok := Asset("i8", found.Key)
	if !ok || len(data) < 100 || contentType != "image/svg+xml" {
		t.Fatalf("asset missing for %+v", found)
	}
	if _, _, ok := Asset("dev", found.Key); ok {
		t.Fatal("asset lookup ignored pack")
	}
}
