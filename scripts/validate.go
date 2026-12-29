package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"net/url"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

type Manifest struct {
	Name        string   `json:"name"`
	Repo        string   `json:"repo"`
	Homepage    string   `json:"homepage,omitempty"`
	Cover       string   `json:"cover,omitempty"`
	Description string   `json:"description"`
	Author      string   `json:"author"`
	Tags        []string `json:"tags,omitempty"`
}

type Index struct {
	Version  int        `json:"version"`
	Packages []Manifest `json:"packages"`
}

var (
	nameRe = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{1,31}$`)
	pkgRe  = regexp.MustCompile(`(?m)^\s*pkg\s*\{`)
)

var reservedNames = map[string]bool{
	"govex": true, "gox": true, "runtime": true, "styles": true,
	"router": true, "server": true, "flow": true, "std": true,
	"fmt": true, "io": true, "os": true, "net": true, "http": true,
	"strings": true, "bytes": true, "context": true, "time": true,
}

var allowedCoverExts = map[string]bool{
	".png":  true,
	".jpg":  true,
	".jpeg": true,
	".webp": true,
	".gif":  true,
	".svg":  true,
	".avif": true,
	".mp4":  true,
	".webm": true,
}

func validateHTTPSURL(raw string) (*url.URL, error) {
	u, err := url.Parse(strings.TrimSpace(raw))
	if err != nil {
		return nil, err
	}
	if !strings.EqualFold(u.Scheme, "https") || u.Host == "" {
		return nil, fmt.Errorf("must be a valid https:// URL")
	}
	if u.User != nil {
		return nil, fmt.Errorf("must not contain embedded credentials")
	}
	return u, nil
}

func decodeStrictManifest(raw []byte) (Manifest, error) {
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	var m Manifest
	if err := dec.Decode(&m); err != nil {
		return Manifest{}, err
	}
	return m, nil
}

func verifyRemoteGoxRepo(repoURL string) error {
	tmp, err := os.MkdirTemp("", "govex-registry-verify-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(tmp)

	cmd := exec.Command("git", "clone", "--depth", "1", "--filter=blob:none", repoURL, tmp)
	cmd.Env = append(os.Environ(), "GIT_TERMINAL_PROMPT=0")
	if out, err := cmd.CombinedOutput(); err != nil {
		return fmt.Errorf("cannot clone %q: %v (%s)", repoURL, err, strings.TrimSpace(string(out)))
	}

	var modContent []byte
	for _, candidate := range []string{"_mod.gox", "_mods.gox"} {
		b, err := os.ReadFile(filepath.Join(tmp, candidate))
		if err == nil {
			modContent = b
			break
		}
	}
	if len(modContent) == 0 {
		return fmt.Errorf("repository %q does not contain a root _mod.gox file", repoURL)
	}
	if !pkgRe.Match(modContent) {
		return fmt.Errorf("repository %q _mod.gox must declare a pkg { ... } block", repoURL)
	}
	return nil
}

func main() {
	pkgDir := flag.String("packages", "packages", "directory containing package manifests")
	outDir := flag.String("out", "", "optional output directory for static index.json and p/<name>.json")
	verifyRepo := flag.String("verify-repo", "", "optional single manifest file whose remote Git repository must be cloned and checked for _mod.gox pkg { ... }")
	flag.Parse()

	entries, err := os.ReadDir(*pkgDir)
	if err != nil {
		fatalf("read %s: %v", *pkgDir, err)
	}

	var manifests []Manifest
	seen := make(map[string]bool)
	seenRepos := make(map[string]string)
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".json") {
			continue
		}
		expectedName := strings.TrimSuffix(e.Name(), ".json")
		fullPath := filepath.Join(*pkgDir, e.Name())
		raw, err := os.ReadFile(fullPath)
		if err != nil {
			fatalf("read %s: %v", e.Name(), err)
		}
		m, err := decodeStrictManifest(raw)
		if err != nil {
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
		repoU, err := validateHTTPSURL(m.Repo)
		if err != nil {
			fatalf("%s: repo %q %v", e.Name(), m.Repo, err)
		}
		normRepo := strings.TrimSuffix(strings.ToLower(repoU.Host+repoU.Path), ".git")
		normRepo = strings.TrimSuffix(normRepo, "/")
		if prev, dup := seenRepos[normRepo]; dup {
			fatalf("%s: repo %q is already registered under package %q", e.Name(), m.Repo, prev)
		}
		seenRepos[normRepo] = m.Name
		m.Repo = strings.TrimSpace(m.Repo)

		if strings.TrimSpace(m.Homepage) != "" {
			if _, err := validateHTTPSURL(m.Homepage); err != nil {
				fatalf("%s: homepage %q %v", e.Name(), m.Homepage, err)
			}
			m.Homepage = strings.TrimSpace(m.Homepage)
		}
		if strings.TrimSpace(m.Cover) != "" {
			u, err := validateHTTPSURL(m.Cover)
			if err != nil {
				fatalf("%s: cover %q %v", e.Name(), m.Cover, err)
			}
			ext := strings.ToLower(path.Ext(u.Path))
			if !allowedCoverExts[ext] {
				fatalf("%s: cover %q must end with a supported image or video extension (.png, .jpg, .jpeg, .webp, .gif, .svg, .avif, .mp4, .webm)", e.Name(), m.Cover)
			}
			m.Cover = strings.TrimSpace(m.Cover)
		}
		if strings.TrimSpace(m.Description) == "" || strings.TrimSpace(m.Author) == "" {
			fatalf("%s: description and author are required", e.Name())
		}
		if len(m.Description) > 280 {
			fatalf("%s: description exceeds 280 characters (%d)", e.Name(), len(m.Description))
		}
		if len(m.Tags) > 10 {
			fatalf("%s: too many tags (%d, max 10)", e.Name(), len(m.Tags))
		}
		manifests = append(manifests, m)
	}

	if strings.TrimSpace(*verifyRepo) != "" {
		raw, err := os.ReadFile(*verifyRepo)
		if err != nil {
			fatalf("read %s: %v", *verifyRepo, err)
		}
		m, err := decodeStrictManifest(raw)
		if err != nil {
			fatalf("%s: invalid JSON: %v", *verifyRepo, err)
		}
		if err := verifyRemoteGoxRepo(m.Repo); err != nil {
			fatalf("%s: %v", *verifyRepo, err)
		}
		fmt.Printf("Verified remote GoVex extension repository %s\n", m.Repo)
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
