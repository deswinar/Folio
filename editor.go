package main

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"
)

func revision(b []byte) string { h := sha256.Sum256(b); return hex.EncodeToString(h[:]) }
func validName(n string) bool {
	if n == "" || n == "." || n == ".." || strings.ContainsAny(n, "/\\:*?\"<>|\x00") || strings.HasSuffix(n, ".") || strings.HasSuffix(n, " ") {
		return false
	}
	stem := strings.ToUpper(strings.Split(n, ".")[0])
	switch stem {
	case "CON", "PRN", "AUX", "NUL", "COM1", "COM2", "COM3", "COM4", "COM5", "COM6", "COM7", "COM8", "COM9", "LPT1", "LPT2", "LPT3", "LPT4", "LPT5", "LPT6", "LPT7", "LPT8", "LPT9":
		return false
	}
	return true
}
func readEditable(p string) ([]byte, os.FileInfo, error) {
	st, e := os.Stat(p)
	if e != nil {
		return nil, nil, e
	}
	if !st.Mode().IsRegular() || st.Size() > maxFile {
		return nil, nil, errors.New("Choose a Markdown file under 16 MB.")
	}
	b, e := os.ReadFile(p)
	if e != nil {
		return nil, nil, e
	}
	if len(b) > maxFile {
		return nil, nil, errors.New("File is too large.")
	}
	return b, st, nil
}
func (a *App) writeMarkdown(p, text, expected string) (map[string]any, error) {
	p, e := a.authorizedPath(p, false)
	if e != nil {
		return nil, e
	}
	if !isMD(p) {
		return nil, errors.New("Not a Markdown file.")
	}
	old, st, e := readEditable(p)
	if e != nil {
		return nil, e
	}
	if !utf8.Valid(old) || !utf8.ValidString(text) {
		return nil, errors.New("Only UTF-8 Markdown can be edited.")
	}
	if expected == "" || revision(old) != expected {
		return nil, errors.New("File changed on disk. Copy your edits before reloading; the original was not overwritten.")
	}
	// Preserve BOM and the existing dominant newline convention.
	text = strings.ReplaceAll(text, "\r\n", "\n")
	if strings.Contains(string(old), "\r\n") && strings.Count(string(old), "\r\n") == strings.Count(string(old), "\n") {
		text = strings.ReplaceAll(text, "\n", "\r\n")
	}
	if strings.HasPrefix(string(old), "\xef\xbb\xbf") {
		text = "\xef\xbb\xbf" + text
	}
	b := []byte(text)
	if len(b) > maxFile {
		return nil, errors.New("File exceeds 16 MB.")
	}
	f, e := os.CreateTemp(filepath.Dir(p), ".folio-save-*")
	if e != nil {
		return nil, e
	}
	defer os.Remove(f.Name())
	defer f.Close()
	if e = f.Chmod(st.Mode().Perm()); e != nil {
		return nil, e
	}
	if _, e = f.Write(b); e != nil {
		return nil, e
	}
	if e = f.Sync(); e != nil {
		return nil, e
	}
	if e = f.Close(); e != nil {
		return nil, e
	}
	latest, _, e := readEditable(p)
	if e != nil {
		return nil, e
	}
	if revision(latest) != expected {
		return nil, errors.New("File changed during save. Your edits are still in the editor.")
	}
	if e = os.Rename(f.Name(), p); e != nil {
		return nil, e
	}
	st, e = os.Stat(p)
	if e != nil {
		return nil, e
	}
	return map[string]any{"revision": revision(b), "modified": st.ModTime().UnixNano(), "size": st.Size()}, nil
}
func (a *App) newMarkdown(dir, name string) (string, error) {
	dir, e := a.authorizedPath(dir, false)
	if e != nil {
		return "", e
	}
	name = strings.TrimSpace(name)
	if !validName(name) || strings.HasPrefix(name, ".") {
		return "", errors.New("Choose a valid file name.")
	}
	if !isMD(name) {
		name += ".md"
	}
	if !validName(name) || strings.HasPrefix(name, ".") {
		return "", errors.New("Choose a valid file name.")
	}
	p := filepath.Join(dir, name)
	f, e := os.OpenFile(p, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
	if e != nil {
		return "", e
	}
	return p, f.Close()
}
