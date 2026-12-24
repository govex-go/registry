package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

type Manifest struct {
	Name        string   `json:"name"`
	Repo        string   `json:"repo"`
	Description string   `json:"description"`
	Author      string   `json:"author"`
	Tags        []string `json:"tags,omitempty"`
}

type Index struct {
	Version  int        `json:"version"`
	Packages []Manifest `json:"packages"`
}

var nameRe = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{1,31}$`)

var reservedNames = map[string]bool{
	"govex": true, "gox": true, "runtime": true, "styles": true,
	"router": true, "server": true, "flow": true, "std": true,
	"fmt": true, "io": true, "os": true, "net": true, "http": true,
	"strings": true, "bytes": true, "context": true, "time": true,
}

func main() {
	pkgDir := flag.String("packages", "packages", "directory containing package manifests")
	outDir := flag.String("out", "", "optional output directory for static index.json and p/<name>.json")
	flag.Parse()

	entries, err := os.ReadDir(*pkgDir)
	if err != nil {
		fatalf("read %s: %v", *pkgDir, err)
	}

	var manifests []Manifest
	seen := make(map[string]bool)
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		expectedName := strings.TrimSuffix(e.Name(), ".json")
		raw, err := os.ReadFile(filepath.Join(*pkgDir, e.Name()))
		if err != nil {
			fatalf("read %s: %v", e.Name(), err)
		}
		var m Manifest
		if err := json.Unmarshal(raw, &m); err != nil {
			fatalf("%s: invalid JSON: %v", e.Name(), err)
		}
		if m.Name != expectedName {
			fatalf("%s: name %q must match filename %q", e.Name(), m.Name, expectedName)
		}
		if !nameRe.MatchString(m.Name) {
			fatalf("%s: invalid name %q (must match ^[a-z0-9][a-z0-9-]{1,31}$)", e.Name(), m.Name)
		}
		if reservedNames[m.Name] {
			fatalf("%s: name %q is reserved", e.Name(), m.Name)
		}
		if seen[m.Name] {
			fatalf("%s: duplicate package %q", e.Name(), m.Name)
		}
		seen[m.Name] = true
		if !strings.HasPrefix(m.Repo, "https://") {
			fatalf("%s: repo %q must use https://", e.Name(), m.Repo)
		}
		if strings.TrimSpace(m.Description) == "" || strings.TrimSpace(m.Author) == "" {
			fatalf("%s: description and author are required", e.Name())
		}
		manifests = append(manifests, m)
	}

	sort.Slice(manifests, func(i, j int) bool {
		return manifests[i].Name < manifests[j].Name
	})
	fmt.Printf("Validated %d package manifest(s)\n", len(manifests))

	if *outDir != "" {
		if err := os.MkdirAll(filepath.Join(*outDir, "p"), 0o755); err != nil {
			fatalf("mkdir %s: %v", *outDir, err)
		}
		idxBytes, err := json.MarshalIndent(Index{Version: 1, Packages: manifests}, "", "  ")
		if err != nil {
			fatalf("marshal index: %v", err)
		}
		if err := os.WriteFile(filepath.Join(*outDir, "index.json"), append(idxBytes, '\n'), 0o644); err != nil {
			fatalf("write index.json: %v", err)
		}
		for _, m := range manifests {
			b, err := json.MarshalIndent(m, "", "  ")
			if err != nil {
				fatalf("marshal %s: %v", m.Name, err)
			}
			if err := os.WriteFile(filepath.Join(*outDir, "p", m.Name+".json"), append(b, '\n'), 0o644); err != nil {
				fatalf("write p/%s.json: %v", m.Name, err)
			}
		}
		fmt.Printf("Built static index in %s\n", *outDir)
	}
}

func fatalf(format string, args ...any) {
	fmt.Fprintf(os.Stderr, "error: "+format+"\n", args...)
	os.Exit(1)
}
