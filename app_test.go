package main

import (
	"encoding/json"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func testLibrary(t *testing.T) (*App, string) {
	t.Helper()
	root, err := canonical(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	return &App{prefix: "/session/", configPath: filepath.Join(t.TempDir(), "settings.json"), cfg: Config{Roots: []string{root}}}, root
}
func requestApp(a *App, route, body string, origin bool) *httptest.ResponseRecorder {
	req := httptest.NewRequest("POST", "http://127.0.0.1/session/api/"+route, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if origin {
		req.Header.Set("Origin", "http://127.0.0.1")
	}
	w := httptest.NewRecorder()
	a.handler(w, req)
	return w
}
func TestMutationOrigin(t *testing.T) {
	a, root := testLibrary(t)
	body, _ := json.Marshal(map[string]string{"path": root, "name": "Blocked"})
	w := requestApp(a, "mkdir", string(body), false)
	if w.Code != 403 {
		t.Fatalf("status %d", w.Code)
	}
	if _, err := os.Stat(filepath.Join(root, "Blocked")); !os.IsNotExist(err) {
		t.Fatal("cross-origin write")
	}
}
func TestFolderNamesAndJSONErrors(t *testing.T) {
	a, root := testLibrary(t)
	for _, name := range []string{"CON", "NUL.txt", "COM1", "../outside", "bad\x00name"} {
		body, _ := json.Marshal(map[string]string{"path": root, "name": name})
		w := requestApp(a, "mkdir", string(body), true)
		if w.Code != 400 || !strings.HasPrefix(w.Header().Get("Content-Type"), "application/json") {
			t.Fatalf("%q: %d %s", name, w.Code, w.Header().Get("Content-Type"))
		}
	}
	body, _ := json.Marshal(map[string]string{"path": root, "name": "New notes"})
	if w := requestApp(a, "mkdir", string(body), true); w.Code != 200 {
		t.Fatal(w.Body.String())
	}
}
func TestRenameAndLibraryBoundary(t *testing.T) {
	a, root := testLibrary(t)
	original := filepath.Join(root, "before.md")
	os.WriteFile(original, []byte("# Original"), 0600)
	a.cfg.Last = original
	a.cfg.Recent = []string{original}
	a.cfg.Files = []string{original}
	body, _ := json.Marshal(map[string]string{"path": original, "name": "after.md"})
	w := requestApp(a, "rename", string(body), true)
	if w.Code != 200 {
		t.Fatal(w.Body.String())
	}
	want := filepath.Join(root, "after.md")
	if a.cfg.Last != want || a.cfg.Recent[0] != want || a.cfg.Files[0] != want {
		t.Fatal("renamed paths were not updated")
	}
	outside := t.TempDir()
	body, _ = json.Marshal(map[string]string{"path": outside, "name": "outside"})
	if w = requestApp(a, "mkdir", string(body), true); w.Code != 400 {
		t.Fatal("write outside library allowed")
	}
}
func TestDocumentLinksCannotEscapeLibrary(t *testing.T) {
	a, root := testLibrary(t)
	p := filepath.Join(root, "note.md")
	os.WriteFile(p, []byte("# Notes"), 0600)
	body, _ := json.Marshal(map[string]string{"path": p, "name": "../private.md"})
	if w := requestApp(a, "resolve", string(body), true); w.Code != 400 {
		t.Fatal("outside document resolved")
	}
}
