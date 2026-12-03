//go:build windows

package main

import (
	"encoding/base64"
	"encoding/binary"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"syscall"
	"unicode/utf16"
	"unsafe"
)

func hidden(c *exec.Cmd) {
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
}
func pick(kind string) (string, error) {
	script := `Add-Type -AssemblyName System.Windows.Forms; [Console]::OutputEncoding = New-Object System.Text.UTF8Encoding($false); `
	if kind == "folder" {
		script += `$d=New-Object System.Windows.Forms.FolderBrowserDialog; $d.Description='Open a folder in Folio'; $d.ShowNewFolderButton=$false; if($d.ShowDialog() -eq 'OK'){[Console]::Write($d.SelectedPath)}`
	} else {
		script += `$d=New-Object System.Windows.Forms.OpenFileDialog; $d.Title='Open Markdown'; $d.Filter='Markdown (*.md;*.markdown;*.mdown;*.mkd;*.mdx)|*.md;*.markdown;*.mdown;*.mkd;*.mdx'; if($d.ShowDialog() -eq 'OK'){[Console]::Write($d.FileName)}`
	}
	u := utf16.Encode([]rune(script))
	b := make([]byte, len(u)*2)
	for i, v := range u {
		binary.LittleEndian.PutUint16(b[i*2:], v)
	}
	c := exec.Command("powershell.exe", "-NoLogo", "-NoProfile", "-STA", "-NonInteractive", "-EncodedCommand", base64.StdEncoding.EncodeToString(b))
	hidden(c)
	out, e := c.Output()
	return strings.TrimSpace(string(out)), e
}
func reveal(p string) error {
	st, e := os.Stat(p)
	if e != nil {
		return e
	}
	if st.IsDir() {
		return exec.Command("explorer.exe", p).Start()
	}
	return exec.Command("explorer.exe", "/select,", p).Start()
}
func launch(url string) error {
	paths := []string{filepath.Join(os.Getenv("ProgramFiles(x86)"), "Microsoft", "Edge", "Application", "msedge.exe"), filepath.Join(os.Getenv("ProgramFiles"), "Microsoft", "Edge", "Application", "msedge.exe"), filepath.Join(os.Getenv("LOCALAPPDATA"), "Microsoft", "Edge", "Application", "msedge.exe")}
	edge := ""
	for _, p := range paths {
		if _, e := os.Stat(p); e == nil {
			edge = p
			break
		}
	}
	if edge == "" {
		return fmt.Errorf("Microsoft Edge is required. Install or enable Edge and reopen Folio.")
	}
	profile, e := os.MkdirTemp("", "Folio-Edge-")
	if e != nil {
		return e
	}
	defer os.RemoveAll(profile)
	c := exec.Command(edge, "--app="+url, "--user-data-dir="+profile, "--no-first-run", "--no-default-browser-check", "--disable-background-mode", "--disable-sync", "--disable-features=msEdgeSidebarV2", "--window-size=1440,900")
	return c.Run()
}
func fatal(e error) {
	title, _ := syscall.UTF16PtrFromString("Folio Markdown")
	msg, _ := syscall.UTF16PtrFromString(e.Error())
	syscall.NewLazyDLL("user32.dll").NewProc("MessageBoxW").Call(0, uintptr(unsafe.Pointer(msg)), uintptr(unsafe.Pointer(title)), 0x10)
}
