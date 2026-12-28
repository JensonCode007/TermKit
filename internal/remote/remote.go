// Package remote syncs a single, bounded snapshot of editable source.
// Remote code is data. The CLI never compiles it or launches a remote preview.
package remote

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"termkit.local/gallery/internal/policy"
	"time"
	"unicode"
	"unicode/utf8"
)

const MaxSize = 8 << 20

type Item struct {
	Origin                                                                *Origin `json:"origin,omitempty"`
	ID                                                                    string  `json:"slug"`
	Name, Description, Category, Author, Version, Package, SHA256, Source string
}
type Origin struct {
	Repository, Commit, Path, Login string
	UserID                          int64
}

var repository = regexp.MustCompile("^[a-zA-Z0-9-]+/[a-zA-Z0-9_.-]+$")
var commitID = regexp.MustCompile("^[a-f0-9]{40}$")
var account = regexp.MustCompile("^[a-zA-Z0-9-]+(\\[bot\\])?$")

func (o Origin) valid(id string) bool {
	return repository.MatchString(o.Repository) && !strings.Contains(o.Repository, "/..") && !strings.HasSuffix(o.Repository, "/.") && commitID.MatchString(o.Commit) &&
		(o.Path == "components/"+id+"/component.go" || o.Path == "community/"+id+"/component.go") &&
		((o.Login == "" && o.UserID == 0) || (account.MatchString(o.Login) && o.UserID > 0))
}
func (o Origin) String() string {
	s := "https://github.com/" + o.Repository + "/blob/" + o.Commit + "/" + o.Path
	if o.Login != "" {
		s += fmt.Sprintf("\nCommit account @%s (GitHub ID %d)", o.Login, o.UserID)
	}
	return s
}

type Index struct {
	Schema    int
	Framework string
	Items     []Item
}
type Snapshot struct {
	URL  string
	Hash string
	Data []byte
}

var slug = regexp.MustCompile("^[a-z][a-z0-9-]{0,47}$")
var version = regexp.MustCompile("^[0-9]+[.][0-9]+[.][0-9]+$")

func Hash(b []byte) string { sum := sha256.Sum256(b); return hex.EncodeToString(sum[:]) }

func Parse(data []byte) (Index, error) {
	var index Index
	if len(data) > MaxSize || !utf8.Valid(data) || json.Unmarshal(data, &index) != nil || index.Schema != 1 || index.Framework != "bubbletea/v2" || len(index.Items) == 0 || len(index.Items) > 1000 {
		return Index{}, errors.New("invalid or unsupported registry snapshot")
	}
	seen := map[string]bool{}
	for _, i := range index.Items {
		if !slug.MatchString(i.ID) || !filepath.IsLocal(i.ID) || seen[i.ID] || !version.MatchString(i.Version) || len(i.Version) > 32 {
			return Index{}, errors.New("invalid or duplicate component ID or version")
		}
		seen[i.ID] = true
		for _, s := range []string{i.Name, i.Description, i.Category, i.Author} {
			if strings.TrimSpace(s) == "" || len(s) > 256 || strings.IndexFunc(s, func(r rune) bool { return !unicode.IsPrint(r) }) >= 0 {
				return Index{}, fmt.Errorf("invalid metadata for %s", i.ID)
			}
		}
		if len(i.Source) > 256<<10 || Hash([]byte(i.Source)) != i.SHA256 {
			return Index{}, fmt.Errorf("source size or checksum mismatch for %s", i.ID)
		}
		if i.Origin != nil && !i.Origin.valid(i.ID) {
			return Index{}, fmt.Errorf("invalid origin for %s", i.ID)
		}
		pkg, err := policy.Source([]byte(i.Source), false)
		if err != nil {
			return Index{}, fmt.Errorf("source policy for %s: %w", i.ID, err)
		}
		if pkg != i.Package {
			return Index{}, fmt.Errorf("unsupported source for %s", i.ID)
		}
	}
	return index, nil
}

func endpoint(raw string) error {
	u, err := url.Parse(raw)
	if err != nil || u.Hostname() == "" || u.User != nil || u.RawQuery != "" || u.Fragment != "" || u.Opaque != "" {
		return errors.New("provide a public registry URL without credentials or query parameters")
	}
	if u.Scheme == "https" {
		return nil
	}
	if u.Scheme == "http" && (u.Hostname() == "localhost" || u.Hostname() == "127.0.0.1" || u.Hostname() == "::1") {
		return nil
	}
	return errors.New("registry must use HTTPS except on localhost")
}

func cachePath() (string, error) {
	dir := os.Getenv("TERMKIT_HOME")
	if dir == "" {
		home, err := os.UserConfigDir()
		if err != nil {
			return "", err
		}
		dir = filepath.Join(home, "termkit")
	}
	return filepath.Join(dir, "registry-v1.json"), nil
}

func Load() (Snapshot, Index, error) {
	var s Snapshot
	path, err := cachePath()
	if err != nil {
		return s, Index{}, err
	}
	f, err := os.Open(path)
	if errors.Is(err, os.ErrNotExist) {
		return s, Index{}, nil
	}
	if err != nil {
		return s, Index{}, err
	}
	defer f.Close()
	if json.NewDecoder(io.LimitReader(f, 2*MaxSize)).Decode(&s) != nil || endpoint(s.URL) != nil || Hash(s.Data) != s.Hash {
		return Snapshot{}, Index{}, errors.New("invalid cache, run termkit sync URL again")
	}
	idx, err := Parse(s.Data)
	return s, idx, err
}

func Sync(raw, pin string) (Index, string, error) {
	if err := endpoint(raw); err != nil {
		return Index{}, "", err
	}
	client := http.Client{Timeout: 15 * time.Second, CheckRedirect: func(_ *http.Request, _ []*http.Request) error { return http.ErrUseLastResponse }}
	resp, err := client.Get(raw)
	if err != nil {
		return Index{}, "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return Index{}, "", fmt.Errorf("registry HTTP %d", resp.StatusCode)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, MaxSize+1))
	if err != nil {
		return Index{}, "", err
	}
	hash := Hash(data)
	if pin != "" && !strings.EqualFold(pin, hash) {
		return Index{}, "", errors.New("registry digest does not match requested SHA-256")
	}
	idx, err := Parse(data)
	if err != nil {
		return Index{}, "", err
	}
	path, err := cachePath()
	if err != nil {
		return Index{}, "", err
	}
	dir := filepath.Dir(path)
	if err = os.MkdirAll(dir, 0700); err != nil {
		return Index{}, "", err
	}
	f, err := os.CreateTemp(dir, ".sync-*")
	if err != nil {
		return Index{}, "", err
	}
	defer os.Remove(f.Name())
	err = json.NewEncoder(f).Encode(Snapshot{raw, hash, data})
	if err = errors.Join(err, f.Close()); err != nil {
		return Index{}, "", err
	}
	if err = os.Rename(f.Name(), path); err != nil {
		return Index{}, "", err
	}
	return idx, hash, nil
}

func Find(idx Index, id string) (Item, bool) {
	for _, item := range idx.Items {
		if item.ID == id {
			return item, true
		}
	}
	return Item{}, false
}
