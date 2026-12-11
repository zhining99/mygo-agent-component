// Command gengallery builds the static gallery data from Arc's registry and
// the exported Go symbols in this repository. Every registry item gets one
// entry, so the gallery cannot drift from catalog/.
package main

import (
	"bufio"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"time"
)

const modulePath = "github.com/zhining99/mygo-agent-component"

var funcLine = regexp.MustCompile(`^func ([A-Z][A-Za-z0-9_]*)(?:\[.*\])?\(`)

type item struct {
	Name        string `json:"name"`
	Title       string `json:"title"`
	Description string `json:"description"`
	Category    string `json:"category"`
	Kind        string `json:"kind"`
	Symbol      string `json:"symbol"`
	Package     string `json:"package"`
	PackageName string `json:"packageName"`
	Source      string `json:"source"`
	SourceURL   string `json:"sourceURL"`
	Ready       bool   `json:"ready"`
}

func normalized(s string) string {
	var b strings.Builder
	for _, r := range s {
		if r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' {
			b.WriteRune(r | 0x20)
		}
	}
	return b.String()
}

func main() {
	registry := flag.String("registry", "registry.json", "Arc registry.json")
	root := flag.String("root", "..", "repository root to scan for Go symbols")
	out := flag.String("out", "../docs/assets/data.js", "generated JavaScript file")
	flag.Parse()

	var reg struct {
		Items []struct {
			Name        string   `json:"name"`
			Type        string   `json:"type"`
			Title       string   `json:"title"`
			Description string   `json:"description"`
			Categories  []string `json:"categories"`
		} `json:"items"`
	}
	b, err := os.ReadFile(*registry)
	if err != nil {
		panic(err)
	}
	if err := json.Unmarshal(b, &reg); err != nil {
		panic(err)
	}

	exact := map[string]string{}
	loose := map[string]string{}
	err = filepath.Walk(*root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() && (info.Name() == ".git" || info.Name() == "node_modules") {
			return filepath.SkipDir
		}
		if info.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		rel, err := filepath.Rel(*root, path)
		if err != nil {
			return err
		}
		f, err := os.Open(path)
		if err != nil {
			return err
		}
		defer f.Close()
		sc := bufio.NewScanner(f)
		for sc.Scan() {
			m := funcLine.FindStringSubmatch(sc.Text())
			if m == nil {
				continue
			}
			symbol := m[1]
			if _, exists := exact[symbol]; !exists {
				exact[symbol] = filepath.ToSlash(rel)
			}
			key := normalized(symbol)
			if _, exists := loose[key]; !exists {
				loose[key] = filepath.ToSlash(rel)
			}
		}
		return sc.Err()
	})
	if err != nil {
		panic(err)
	}

	var items []item
	counts := map[string]int{}
	for _, raw := range reg.Items {
		if strings.HasPrefix(raw.Name, "arc-") {
			continue
		}
		category := "components"
		if len(raw.Categories) > 0 {
			category = raw.Categories[0]
		}
		kind := "component"
		if raw.Type == "registry:block" {
			kind = "block"
			category = "blocks"
		}
		pascal := ""
		for _, word := range strings.Split(raw.Name, "-") {
			if word == "" {
				continue
			}
			pascal += strings.ToUpper(word[:1]) + word[1:]
		}
		source := exact[pascal]
		if source == "" {
			source = loose[normalized(raw.Name)]
		}
		symbol := pascal
		if source == "" {
			// Keep the row visible even if the symbol uses a different spelling.
			source = ""
		} else {
			dir := filepath.ToSlash(filepath.Dir(source))
			if dir == "." {
				symbol = pascal
			}
		}
		pkg := modulePath
		pkgName := "myarc"
		if dir := filepath.ToSlash(filepath.Dir(source)); dir != "." && dir != "" {
			pkg = modulePath + "/" + dir
			pkgName = filepath.Base(dir)
		}
		counts[category]++
		items = append(items, item{
			Name: raw.Name, Title: raw.Title, Description: raw.Description,
			Category: category, Kind: kind, Symbol: symbol, Package: pkg,
			PackageName: pkgName, Source: source,
			SourceURL: "https://github.com/zhining99/mygo-agent-component/blob/main/" + source,
			Ready:     source != "",
		})
	}
	sort.Slice(items, func(i, j int) bool {
		if items[i].Category == items[j].Category {
			return items[i].Name < items[j].Name
		}
		return items[i].Category < items[j].Category
	})

	ready := 0
	for _, it := range items {
		if it.Ready {
			ready++
		}
	}
	payload := map[string]any{
		"total":      len(items),
		"ready":      ready,
		"categories": counts,
		"generated":  time.Now().UTC().Format("2006-01-02"),
		"items":      items,
	}
	j, err := json.MarshalIndent(payload, "", "  ")
	if err != nil {
		panic(err)
	}
	if err := os.MkdirAll(filepath.Dir(*out), 0o755); err != nil {
		panic(err)
	}
	if err := os.WriteFile(*out, append([]byte("window.MYARC_DATA = "), append(j, ';')...), 0o644); err != nil {
		panic(err)
	}
	fmt.Printf("wrote %s: %d items, %d with Go symbols\n", *out, len(items), ready)
}
