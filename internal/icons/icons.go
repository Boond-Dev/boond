package icons

import (
	"embed"
	"encoding/json"
	"sort"
	"strings"
	"sync"
)

//go:embed assets/*.manifest.json assets/*.woff2 assets/*/*.svg
var assets embed.FS

type Icon struct {
	Key   string   `json:"key"`
	Pack  string   `json:"pack"`
	Title string   `json:"title"`
	Glyph string   `json:"glyph"`
	PNG   string   `json:"png,omitempty"`
	Terms []string `json:"terms,omitempty"`
	Asset string   `json:"-"`
}

type Group struct {
	Title string `json:"title"`
	Icons []Icon `json:"icons"`
}

type manifestEntry struct {
	Glyph string   `json:"glyph"`
	File  string   `json:"file"`
	Terms []string `json:"terms"`
}

var (
	once     sync.Once
	byKey    map[string]Icon
	byPack   map[string][]Icon
	loadErr  error
	packName = map[string]string{
		"sh": "selfh.st Icons", "dev": "Devicon", "di": "Dashboard Icons",
		"mat": "Material Icon Theme", "fl": "Fluent Emoji",
		"fs": "Fluent UI System", "fc": "Flat Color Icons",
		"si": "Simple Icons", "ex": "Extra Icons", "i8": "Icons8 Flat Color",
		"bx": "Boxicons", "md": "Material Icons", "fa": "Font Awesome",
		"fe": "Feather", "io": "Ionicons", "bi": "Bootstrap Icons",
		"ri": "Remix Icon", "he": "Heroicons", "cg": "css.gg",
	}
)

func load() {
	byKey = map[string]Icon{}
	byPack = map[string][]Icon{}
	entries, err := assets.ReadDir("assets")
	if err != nil {
		loadErr = err
		return
	}
	for _, e := range entries {
		name := e.Name()
		if !strings.HasSuffix(name, ".manifest.json") {
			continue
		}
		pack := strings.TrimSuffix(name, ".manifest.json")
		raw, err := assets.ReadFile("assets/" + name)
		if err != nil {
			loadErr = err
			return
		}
		var wrapper struct {
			Icons map[string]manifestEntry `json:"icons"`
		}
		if err := json.Unmarshal(raw, &wrapper); err != nil {
			loadErr = err
			return
		}
		for key, m := range wrapper.Icons {
			title := key
			if len(m.Terms) > 0 {
				title = m.Terms[0]
			}
			icon := Icon{Key: key, Pack: pack, Title: title, Glyph: m.Glyph, Terms: m.Terms, Asset: m.File}
			byKey[key] = icon
			byPack[pack] = append(byPack[pack], icon)
		}
	}
}

func all() map[string]Icon {
	once.Do(load)
	return byKey
}

func Search(query string, limit int) ([]Group, error) {
	once.Do(load)
	if loadErr != nil {
		return nil, loadErr
	}
	if limit <= 0 || limit > 200 {
		limit = 60
	}
	query = strings.ToLower(strings.TrimSpace(query))
	if query == "" {
		return featured(), nil
	}
	type scored struct {
		icon  Icon
		score int
	}
	var found []scored
	for _, icon := range byKey {
		score := 0
		title := strings.ToLower(icon.Title)
		key := strings.ToLower(icon.Key)
		switch {
		case title == query || key == query:
			score = 100
		case strings.HasPrefix(title, query) || strings.HasPrefix(key, query):
			score = 80
		case strings.Contains(title, query):
			score = 60
		case strings.Contains(key, query):
			score = 50
		default:
			for _, term := range icon.Terms {
				if strings.Contains(strings.ToLower(term), query) {
					score = 40
					break
				}
			}
		}
		if score > 0 {
			found = append(found, scored{icon: icon, score: score})
		}
	}
	sort.SliceStable(found, func(i, j int) bool {
		if found[i].score != found[j].score {
			return found[i].score > found[j].score
		}
		return found[i].icon.Key < found[j].icon.Key
	})
	groups := map[string][]Icon{}
	order := []string{}
	for _, item := range found {
		if len(item.icon.Pack) == 0 {
			continue
		}
		if _, ok := groups[item.icon.Pack]; !ok {
			order = append(order, item.icon.Pack)
		}
		if countIcons(groups) >= limit {
			break
		}
		groups[item.icon.Pack] = append(groups[item.icon.Pack], item.icon)
	}
	out := make([]Group, 0, len(order))
	for _, pack := range order {
		title := packName[pack]
		if title == "" {
			title = pack
		}
		out = append(out, Group{Title: title, Icons: groups[pack]})
	}
	return out, nil
}

func featured() []Group {
	once.Do(load)
	keys := []string{
		"i8-home", "i8-bookmark", "i8-folder", "i8-opened_folder",
		"i8-like", "i8-idea", "i8-settings", "i8-camera",
		"i8-music", "i8-video_file", "i8-link", "i8-lock",
		"i8-shop", "i8-reading_ebook", "i8-address_book", "i8-calendar",
		"i8-globe", "i8-search",
	}
	out := make([]Icon, 0, len(keys))
	for _, key := range keys {
		if icon, ok := byKey[key]; ok {
			out = append(out, icon)
		}
	}
	return []Group{{Title: packName["i8"], Icons: out}}
}

// Asset returns a bundled image for a manifest entry that does not use a font
// glyph, along with its content type.
func Asset(pack, key string) ([]byte, string, bool) {
	icon, ok := all()[key]
	if !ok || icon.Pack != strings.ToLower(strings.TrimSpace(pack)) || icon.Asset == "" {
		return nil, "", false
	}
	data, err := assets.ReadFile("assets/" + icon.Asset)
	if err != nil {
		return nil, "", false
	}
	// New SVG packs are monochrome and use currentColor or no fill at all.
	// Render them in a neutral grey so they stay visible on light and dark
	// collection sidebars. Icons8 assets keep their original color palette.
	if icon.Pack != "i8" {
		data = neutralSVG(data)
	}
	return data, "image/svg+xml", true
}

const iconInk = "#9aa0a6"

func neutralSVG(data []byte) []byte {
	s := strings.ReplaceAll(string(data), "currentColor", iconInk)
	// Filled SVGs that rely on the implicit black default need an explicit fill.
	if !strings.Contains(s, "fill=") && !strings.Contains(s, "stroke=") {
		if end := strings.Index(s, ">"); end >= 0 {
			s = s[:end] + ` fill="` + iconInk + `"` + s[end:]
		}
	}
	return []byte(s)
}

func countIcons(groups map[string][]Icon) int {
	n := 0
	for _, icons := range groups {
		n += len(icons)
	}
	return n
}

func Font(pack string) ([]byte, bool) {
	pack = strings.ToLower(strings.TrimSpace(pack))
	if pack == "" {
		return nil, false
	}
	for _, r := range pack {
		if (r < 'a' || r > 'z') && (r < '0' || r > '9') {
			return nil, false
		}
	}
	data, err := assets.ReadFile("assets/" + pack + ".woff2")
	return data, err == nil
}

func Count() int {
	return len(all())
}
