package icons

import (
	"embed"
	"encoding/json"
	"sort"
	"strings"
	"sync"
)

//go:embed assets/*.manifest.json assets/*.woff2
var assets embed.FS

type Icon struct {
	Key   string   `json:"key"`
	Pack  string   `json:"pack"`
	Title string   `json:"title"`
	Glyph string   `json:"glyph"`
	Terms []string `json:"terms,omitempty"`
}

type Group struct {
	Title string `json:"title"`
	Icons []Icon `json:"icons"`
}

type manifestEntry struct {
	Glyph string   `json:"glyph"`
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
		"si": "Simple Icons", "ex": "Extra Icons",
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
			icon := Icon{Key: key, Pack: pack, Title: title, Glyph: m.Glyph, Terms: m.Terms}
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
		return []Group{}, nil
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
