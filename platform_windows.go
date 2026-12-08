//go:build windows

package main

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"syscall"
	"unsafe"
)

func hidden(c *exec.Cmd) {
	c.SysProcAttr = &syscall.SysProcAttr{HideWindow: true, CreationFlags: 0x08000000}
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
	if err := c.Start(); err != nil {
		return err
	}
	edgePID.Store(uint32(c.Process.Pid))
	defer edgePID.Store(0)
	return c.Wait()
}
func fatal(e error) {
	title, _ := syscall.UTF16PtrFromString("Folio Markdown")
	msg, _ := syscall.UTF16PtrFromString(e.Error())
	syscall.NewLazyDLL("user32.dll").NewProc("MessageBoxW").Call(0, uintptr(unsafe.Pointer(msg)), uintptr(unsafe.Pointer(title)), 0x10)
}
