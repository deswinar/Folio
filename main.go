package main

import (
	"crypto/rand"
	"embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"log"
	"net"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

//go:embed ui/*
var assets embed.FS

const maxFile = 16 << 20

type Config struct {
	Roots   []string `json:"roots"`
	Files   []string `json:"files"`
	Recent  []string `json:"recent"`
	Last    string   `json:"last"`
	Theme   string   `json:"theme"`
	Zoom    int      `json:"zoom"`
	Wide    bool     `json:"wide"`
	Outline *bool    `json:"outline"`
	Sidebar *bool    `json:"sidebar"`
}
type Entry struct {
	Name string `json:"name"`
	Path string `json:"path"`
	Dir  bool   `json:"dir"`
}
type App struct {
	mu         sync.Mutex
	cfg        Config
	configPath string
	prefix     string
	lastSeen   time.Time
	server     *http.Server
}

func canonical(p string) (string, error) {
	p, e := filepath.Abs(p)
	if e != nil {
		return "", e
	}
	return filepath.EvalSymlinks(p)
}
func isMD(p string) bool {
	switch strings.ToLower(filepath.Ext(p)) {
	case ".md", ".markdown", ".mdown", ".mkd", ".mdx":
		return true
	}
	return false
}
func within(root, p string) bool {
	rel, e := filepath.Rel(root, p)
	return e == nil && rel != ".." && !strings.HasPrefix(rel, ".."+string(filepath.Separator)) && !filepath.IsAbs(rel)
}
func same(a, b string) bool { return within(a, b) && within(b, a) }
func (a *App) allowed(p string, images bool) bool {
	for _, r := range a.cfg.Roots {
		if within(r, p) {
			return true
		}
	}
	for _, f := range a.cfg.Files {
		if same(f, p) || (images && within(filepath.Dir(f), p)) {
			return true
		}
	}
	return false
}
func (a *App) save() {
	b, e := json.MarshalIndent(a.cfg, "", "  ")
	if e != nil {
		return
	}
	os.MkdirAll(filepath.Dir(a.configPath), 0700)
	tmp := a.configPath + ".tmp"
	if os.WriteFile(tmp, b, 0600) == nil {
		if e = os.Rename(tmp, a.configPath); e != nil {
			os.Remove(tmp)
		}
	}
}
func addUnique(arr []string, p string) []string {
	for _, v := range arr {
		if same(v, p) {
			return arr
		}
	}
	return append(arr, p)
}
func remove(arr []string, p string) []string {
	out := []string{}
	for _, v := range arr {
		if !same(v, p) {
			out = append(out, v)
		}
	}
	return out
}
func (a *App) addPath(p string) error {
	p, e := canonical(p)
	if e != nil {
		return e
	}
	st, e := os.Stat(p)
	if e != nil {
		return e
	}
	if st.IsDir() {
		a.cfg.Roots = addUnique(a.cfg.Roots, p)
	} else if isMD(p) {
		a.cfg.Files = addUnique(a.cfg.Files, p)
		a.cfg.Last = p
	} else {
		return errors.New("Choose a Markdown file.")
	}
	a.save()
	return nil
}
func (a *App) authorizedPath(p string, image bool) (string, error) {
	p, e := canonical(p)
	if e != nil {
		return "", e
	}
	if !a.allowed(p, image) {
		return "", errors.New("This location is outside your library.")
	}
	return p, nil
}
func jsonOut(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	json.NewEncoder(w).Encode(v)
}
func fail(w http.ResponseWriter, e error) {
	w.WriteHeader(400)
	jsonOut(w, map[string]string{"error": e.Error()})
}
func (a *App) list(p string) ([]Entry, error) {
	p, e := a.authorizedPath(p, false)
	if e != nil {
		return nil, e
	}
	ds, e := os.ReadDir(p)
	if e != nil {
		return nil, e
	}
	out := []Entry{}
	for _, d := range ds {
		if strings.HasPrefix(d.Name(), ".") || d.Type()&os.ModeSymlink != 0 {
			continue
		}
		if d.IsDir() || isMD(d.Name()) {
			out = append(out, Entry{d.Name(), filepath.Join(p, d.Name()), d.IsDir()})
		}
	}
	sort.Slice(out, func(i, j int) bool {
		if out[i].Dir != out[j].Dir {
			return out[i].Dir
		}
		return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name)
	})
	return out, nil
}
func (a *App) search(q string, content bool) []Entry {
	out := []Entry{}
	seen := map[string]bool{}
	q = strings.ToLower(q)
	count := 0
	add := func(p string) {
		if count >= 12000 || len(out) >= 200 || seen[p] {
			return
		}
		count++
		seen[p] = true
		match := strings.Contains(strings.ToLower(filepath.Base(p)), q)
		if !match && content {
			if st, e := os.Stat(p); e == nil && st.Size() <= 1<<20 {
				if b, e := os.ReadFile(p); e == nil {
					match = strings.Contains(strings.ToLower(string(b)), q)
				}
			}
		}
		if match {
			out = append(out, Entry{filepath.Base(p), p, false})
		}
	}
	for _, root := range a.cfg.Roots {
		filepath.WalkDir(root, func(p string, d fs.DirEntry, e error) error {
			if e != nil {
				return nil
			}
			if len(out) >= 200 || count >= 12000 {
				return filepath.SkipAll
			}
			if d.IsDir() {
				if p != root && strings.HasPrefix(d.Name(), ".") {
					return filepath.SkipDir
				}
				return nil
			}
			if d.Type()&os.ModeSymlink == 0 && isMD(p) {
				add(p)
			}
			return nil
		})
	}
	for _, p := range a.cfg.Files {
		add(p)
	}
	return out
}
func (a *App) handler(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Referrer-Policy", "no-referrer")
	w.Header().Set("Cache-Control", "no-store")
	w.Header().Set("Content-Security-Policy", "default-src 'self'; script-src 'self'; style-src 'self' 'unsafe-inline'; img-src 'self' data:; connect-src 'self'; object-src 'none'; frame-src 'none'; base-uri 'none'; form-action 'none'; frame-ancestors 'none'")
	if !strings.HasPrefix(r.URL.Path, a.prefix) {
		http.NotFound(w, r)
		return
	}
	path := strings.TrimPrefix(r.URL.Path, a.prefix)
	if !strings.HasPrefix(path, "api/") {
		if path == "" {
			path = "index.html"
		}
		if strings.Contains(path, "/") {
			http.NotFound(w, r)
			return
		}
		b, e := assets.ReadFile("ui/" + path)
		if e != nil {
			http.NotFound(w, r)
			return
		}
		switch filepath.Ext(path) {
		case ".html":
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
		case ".css":
			w.Header().Set("Content-Type", "text/css; charset=utf-8")
		case ".js":
			w.Header().Set("Content-Type", "application/javascript; charset=utf-8")
		case ".svg":
			w.Header().Set("Content-Type", "image/svg+xml")
		case ".ico":
			w.Header().Set("Content-Type", "image/x-icon")
		}
		w.Write(b)
		return
	}
	if r.Method != "GET" && r.Method != "POST" {
		w.WriteHeader(405)
		return
	}
	if r.Method == "POST" && (r.Header.Get("Origin") != "http://"+r.Host || !strings.HasPrefix(r.Header.Get("Content-Type"), "application/json")) {
		w.WriteHeader(403)
		return
	}
	a.mu.Lock()
	defer a.mu.Unlock()
	a.lastSeen = time.Now()
	q := r.URL.Query()
	p := q.Get("path")
	var in struct {
		Text     string `json:"text"`
		Revision string `json:"revision"`
		Path     string `json:"path"`
		Kind     string `json:"kind"`
		Name     string `json:"name"`
		Theme    string `json:"theme"`
		Zoom     int    `json:"zoom"`
		Wide     bool   `json:"wide"`
		Outline  bool   `json:"outline"`
		Sidebar  bool   `json:"sidebar"`
	}
	if r.Method == "POST" {
		if e := json.NewDecoder(io.LimitReader(r.Body, (maxFile*6)+4096)).Decode(&in); e != nil {
			fail(w, e)
			return
		}
	}
	if r.Method == "GET" {
		switch path {
		case "api/version":
			jsonOut(w, versionInfo())
		case "api/config":
			jsonOut(w, a.cfg)
		case "api/ping":
			jsonOut(w, true)
		case "api/list":
			v, e := a.list(p)
			if e != nil {
				fail(w, e)
				return
			}
			jsonOut(w, v)
		case "api/search":
			jsonOut(w, a.search(q.Get("q"), q.Get("content") == "1"))
		case "api/read":
			p, e := a.authorizedPath(p, false)
			if e != nil {
				fail(w, e)
				return
			}
			if !isMD(p) {
				fail(w, errors.New("Not a Markdown file."))
				return
			}
			st, e := os.Stat(p)
			if e != nil {
				fail(w, e)
				return
			}
			if st.IsDir() || st.Size() > maxFile {
				fail(w, errors.New("File is too large (16 MB limit)."))
				return
			}
			b, e := os.ReadFile(p)
			if e != nil {
				fail(w, e)
				return
			}
			rev, editable := revision(b), utf8.Valid(b)
			if len(b) >= 3 && string(b[:3]) == "\xef\xbb\xbf" {
				b = b[3:]
			}
			a.cfg.Recent = append([]string{p}, remove(a.cfg.Recent, p)...)
			if len(a.cfg.Recent) > 25 {
				a.cfg.Recent = a.cfg.Recent[:25]
			}
			a.cfg.Last = p
			a.save()
			jsonOut(w, map[string]any{"path": p, "text": string(b), "modified": st.ModTime().UnixNano(), "size": st.Size(), "revision": rev, "editable": editable})
		case "api/stat":
			p, e := a.authorizedPath(p, false)
			if e != nil {
				fail(w, e)
				return
			}
			st, e := os.Stat(p)
			if e != nil {
				fail(w, e)
				return
			}
			jsonOut(w, map[string]any{"modified": st.ModTime().UnixNano(), "size": st.Size()})
		case "api/asset":
			base, e := a.authorizedPath(q.Get("from"), false)
			if e != nil || !isMD(base) {
				http.NotFound(w, r)
				return
			}
			target := q.Get("target")
			if filepath.IsAbs(target) || filepath.VolumeName(target) != "" {
				http.NotFound(w, r)
				return
			}
			p, e = a.authorizedPath(filepath.Join(filepath.Dir(base), filepath.FromSlash(target)), true)
			if e != nil {
				http.NotFound(w, r)
				return
			}
			var mime string
			switch strings.ToLower(filepath.Ext(p)) {
			case ".png":
				mime = "image/png"
			case ".jpg", ".jpeg":
				mime = "image/jpeg"
			case ".gif":
				mime = "image/gif"
			case ".webp":
				mime = "image/webp"
			case ".bmp":
				mime = "image/bmp"
			case ".ico":
				mime = "image/x-icon"
			case ".svg":
				mime = "image/svg+xml"
				w.Header().Set("Content-Security-Policy", "sandbox; default-src 'none'; style-src 'unsafe-inline'")
			default:
				http.NotFound(w, r)
				return
			}
			st, e := os.Stat(p)
			if e != nil || st.IsDir() || st.Size() > 64<<20 {
				http.NotFound(w, r)
				return
			}
			w.Header().Set("Content-Type", mime)
			http.ServeFile(w, r, p)
		default:
			http.NotFound(w, r)
		}
		return
	}
	switch path {
	case "api/update-check":
		a.mu.Unlock()
		v, e := checkUpdate()
		a.mu.Lock()
		if e != nil {
			fail(w, e)
			return
		}
		jsonOut(w, v)
	case "api/save":
		v, e := a.writeMarkdown(in.Path, in.Text, in.Revision)
		if e != nil {
			fail(w, e)
			return
		}
		jsonOut(w, v)
	case "api/new":
		p, e := a.newMarkdown(in.Path, in.Name)
		if e != nil {
			fail(w, e)
			return
		}
		jsonOut(w, map[string]string{"path": p})
	case "api/pick":
		a.mu.Unlock()
		v, e := pick(in.Kind)
		a.mu.Lock()
		if e != nil {
			fail(w, e)
			return
		}
		if v != "" {
			if e = a.addPath(v); e != nil {
				fail(w, e)
				return
			}
		}
		jsonOut(w, map[string]any{"path": v, "config": a.cfg})
	case "api/remove":
		if in.Kind == "folder" {
			a.cfg.Roots = remove(a.cfg.Roots, in.Path)
		} else {
			a.cfg.Files = remove(a.cfg.Files, in.Path)
		}
		if !a.allowed(a.cfg.Last, false) {
			a.cfg.Last = ""
		}
		recent := []string{}
		for _, v := range a.cfg.Recent {
			if a.allowed(v, false) {
				recent = append(recent, v)
			}
		}
		a.cfg.Recent = recent
		a.save()
		jsonOut(w, a.cfg)
	case "api/resolve":
		base, e := a.authorizedPath(in.Path, false)
		if e != nil {
			fail(w, e)
			return
		}
		if filepath.IsAbs(in.Name) || filepath.VolumeName(in.Name) != "" {
			fail(w, errors.New("Only relative document links are supported."))
			return
		}
		target, e := a.authorizedPath(filepath.Join(filepath.Dir(base), filepath.FromSlash(in.Name)), false)
		if e != nil {
			fail(w, e)
			return
		}
		if !isMD(target) {
			fail(w, errors.New("This is not a Markdown document."))
			return
		}
		jsonOut(w, map[string]string{"path": target})
	case "api/reveal":
		p, e := a.authorizedPath(in.Path, false)
		if e != nil {
			fail(w, e)
			return
		}
		if e = reveal(p); e != nil {
			fail(w, e)
			return
		}
		jsonOut(w, true)
	case "api/mkdir", "api/rename":
		p, e := a.authorizedPath(in.Path, false)
		if e != nil {
			fail(w, e)
			return
		}
		name := strings.TrimSpace(in.Name)
		if name == "" || name == "." || name == ".." || strings.ContainsAny(name, "/\\:*?\"<>|") || strings.HasSuffix(name, ".") || strings.HasSuffix(name, " ") {
			fail(w, errors.New("Choose a valid name."))
			return
		}
		if path == "api/mkdir" {
			target := filepath.Join(p, name)
			e = os.Mkdir(target, 0755)
			if e != nil {
				fail(w, e)
				return
			}
			jsonOut(w, map[string]string{"path": target})
			return
		}
		for _, root := range a.cfg.Roots {
			if same(root, p) {
				fail(w, errors.New("Rename the root folder in File Explorer instead."))
				return
			}
		}
		st, e := os.Stat(p)
		if e != nil {
			fail(w, e)
			return
		}
		if !st.IsDir() && !isMD(name) {
			fail(w, errors.New("Keep a Markdown file extension."))
			return
		}
		target := filepath.Join(filepath.Dir(p), name)
		if _, e = os.Lstat(target); !os.IsNotExist(e) {
			fail(w, errors.New("A file or folder with that name already exists."))
			return
		}
		if e = os.Rename(p, target); e != nil {
			fail(w, e)
			return
		}
		replace := func(v string) string {
			if within(p, v) {
				rel, _ := filepath.Rel(p, v)
				return filepath.Join(target, rel)
			}
			return v
		}
		for i, v := range a.cfg.Files {
			a.cfg.Files[i] = replace(v)
		}
		for i, v := range a.cfg.Recent {
			a.cfg.Recent[i] = replace(v)
		}
		a.cfg.Last = replace(a.cfg.Last)
		a.save()
		jsonOut(w, map[string]any{"path": target, "config": a.cfg})
	case "api/prefs":
		if in.Theme == "light" || in.Theme == "dark" || in.Theme == "system" {
			a.cfg.Theme = in.Theme
		}
		if in.Zoom >= 80 && in.Zoom <= 160 {
			a.cfg.Zoom = in.Zoom
		}
		a.cfg.Wide = in.Wide
		a.cfg.Outline = &in.Outline
		a.cfg.Sidebar = &in.Sidebar
		a.save()
		jsonOut(w, a.cfg)
	default:
		http.NotFound(w, r)
	}
}
func main() {
	dir, e := os.UserConfigDir()
	if e != nil {
		dir = os.TempDir()
	}
	a := &App{configPath: filepath.Join(dir, "Folio Markdown", "settings.json"), lastSeen: time.Now(), cfg: Config{Theme: "system", Zoom: 100}}
	if b, e := os.ReadFile(a.configPath); e == nil {
		json.Unmarshal(b, &a.cfg)
	}
	for _, p := range os.Args[1:] {
		if p != "--dev" {
			a.addPath(p)
		}
	}
	b := make([]byte, 24)
	if _, e = rand.Read(b); e != nil {
		fatal(e)
		return
	}
	a.prefix = "/" + hex.EncodeToString(b) + "/"
	l, e := net.Listen("tcp4", "127.0.0.1:0")
	if e != nil {
		fatal(e)
		return
	}
	a.server = &http.Server{Handler: http.HandlerFunc(a.handler), ReadHeaderTimeout: 5 * time.Second, IdleTimeout: 60 * time.Second}
	go a.server.Serve(l)
	url := "http://" + l.Addr().String() + a.prefix
	if len(os.Args) > 1 && os.Args[1] == "--dev" {
		fmt.Println(url)
		select {}
	}
	if e = launch(url); e != nil {
		fatal(e)
		return
	}
	log.Print("Folio closed")
}
