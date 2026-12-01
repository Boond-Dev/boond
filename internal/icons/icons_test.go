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
	if g.Pack == "" || (g.Glyph == "" && g.Asset == "" && g.Remote == "") {
		t.Fatalf("bad icon: %+v", g)
	}
	if g.Glyph != "" {
		font, ok := Font(g.Pack)
		if !ok || len(font) < 100 {
			t.Fatalf("font missing for %s", g.Pack)
		}
	}
	featured, _ := Search("", 60)
	if len(featured) != 1 || featured[0].Title != "Icons8 Flat Color" || len(featured[0].Icons) < 10 {
		t.Fatalf("unexpected featured icons: %+v", featured)
	}
}

func TestCommonPacksSearch(t *testing.T) {
	found := map[string]bool{}
	for _, query := range []string{"home", "house"} {
		groups, err := Search(query, 60)
		if err != nil {
			t.Fatal(err)
		}
		for _, group := range groups {
			for _, icon := range group.Icons {
				found[icon.Pack] = true
				if icon.Asset != "" {
					if _, _, ok := Asset(icon.Pack, icon.Key); !ok {
						t.Errorf("asset missing for %s/%s", icon.Pack, icon.Key)
					}
				}
				if icon.Remote != "" {
					if _, ok := RemoteURL(icon.Pack, icon.Key); !ok {
						t.Errorf("remote URL missing for %s/%s", icon.Pack, icon.Key)
					}
				}
			}
		}
	}
	for _, pack := range []string{"bx", "md", "fa", "fe", "io", "bi", "ri", "he", "cg", "i8"} {
		if !found[pack] {
			t.Errorf("pack %s missing from common search", pack)
		}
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
