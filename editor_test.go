package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestVersionComparison(t *testing.T) {
	for _, tc := range []struct {
		a, b string
		want bool
	}{
		{"v1.1.0", "1.0.0", true}, {"1.10.0", "1.9.9", true}, {"1.1.0", "v1.1.0", false}, {"1.0.0", "1.1.0", false}, {"2.0.0-beta.1", "1.1.0", false}, {"01.0.0", "1.0.0", false}, {"1.0", "0.9.0", false},
	} {
		if got := newer(tc.a, tc.b); got != tc.want {
			t.Errorf("newer(%q,%q)=%v want %v", tc.a, tc.b, got, tc.want)
		}
	}
}
func TestMarkdownSave(t *testing.T) {
	dir := t.TempDir()
	real, err := canonical(dir)
	if err != nil {
		t.Fatal(err)
	}
	a := App{cfg: Config{Roots: []string{real}}}
	p := filepath.Join(real, "test.md")
	orig := []byte("\xef\xbb\xbf# Before\r\nText\r\n")
	if err := os.WriteFile(p, orig, 0644); err != nil {
		t.Fatal(err)
	}
	result, err := a.writeMarkdown(p, "# After\nNew\n", revision(orig))
	if err != nil {
		t.Fatal(err)
	}
	b, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	if string(b) != "\xef\xbb\xbf# After\r\nNew\r\n" {
		t.Fatalf("unexpected text %q", b)
	}
	if result["revision"] != revision(b) {
		t.Fatal("bad revision")
	}
	if _, err = a.writeMarkdown(p, "conflict", revision(orig)); err == nil || !strings.Contains(err.Error(), "changed") {
		t.Fatalf("expected conflict: %v", err)
	}
	after, _ := os.ReadFile(p)
	if string(after) != string(b) {
		t.Fatal("conflict overwrote file")
	}
	outside := filepath.Join(t.TempDir(), "outside.md")
	os.WriteFile(outside, []byte("private"), 0644)
	if _, err = a.writeMarkdown(outside, "changed", revision([]byte("private"))); err == nil {
		t.Fatal("unauthorized write succeeded")
	}
}
func TestNewMarkdown(t *testing.T) {
	dir := t.TempDir()
	real, _ := canonical(dir)
	a := App{cfg: Config{Roots: []string{real}}}
	p, e := a.newMarkdown(real, "Notes")
	if e != nil || filepath.Base(p) != "Notes.md" {
		t.Fatalf("new: %v %v", p, e)
	}
	if _, e = a.newMarkdown(real, "Notes"); e == nil {
		t.Fatal("overwrote existing file")
	}
	for _, name := range []string{"../escape", "CON", "a:b", "a/b", ".."} {
		if _, e = a.newMarkdown(real, name); e == nil {
			t.Errorf("accepted %q", name)
		}
	}
}
