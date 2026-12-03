//go:build !windows

package main

import (
	"fmt"
	"os"
	"os/exec"
)

func pick(kind string) (string, error) {
	return "", fmt.Errorf("Native picker is available on Windows.")
}
func reveal(p string) error   { return exec.Command("xdg-open", p).Start() }
func launch(url string) error { fmt.Println(url); select {} }
func fatal(e error)           { fmt.Fprintln(os.Stderr, e) }
