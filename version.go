package main

import (
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"
)

//go:embed VERSION
var versionFile string
var repository = "deswinar/Folio"

func versionInfo() map[string]string {
	return map[string]string{"version": strings.TrimSpace(versionFile), "releases": "https://github.com/" + repository + "/releases"}
}

var stablePattern = regexp.MustCompile(`^v?(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$`)

func stableVersion(v string) ([3]uint64, bool) {
	var out [3]uint64
	m := stablePattern.FindStringSubmatch(v)
	if m == nil {
		return out, false
	}
	for i := 0; i < 3; i++ {
		n, e := strconv.ParseUint(m[i+1], 10, 64)
		if e != nil {
			return out, false
		}
		out[i] = n
	}
	return out, true
}
func newer(a, b string) bool {
	x, ok := stableVersion(a)
	y, ok2 := stableVersion(b)
	if !ok || !ok2 {
		return false
	}
	for i := 0; i < 3; i++ {
		if x[i] != y[i] {
			return x[i] > y[i]
		}
	}
	return false
}
func checkUpdate() (map[string]any, error) {
	if !regexp.MustCompile(`^[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+$`).MatchString(repository) {
		return nil, errors.New("Release channel is not configured.")
	}
	client := &http.Client{Timeout: 8 * time.Second, CheckRedirect: func(r *http.Request, via []*http.Request) error { return http.ErrUseLastResponse }}
	req, e := http.NewRequest("GET", "https://api.github.com/repos/"+repository+"/releases/latest", nil)
	if e != nil {
		return nil, e
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "Folio/"+strings.TrimSpace(versionFile))
	res, e := client.Do(req)
	if e != nil {
		return nil, errors.New("Can't reach GitHub. Try again later.")
	}
	defer res.Body.Close()
	if res.StatusCode == 404 {
		return nil, errors.New("No public release is available yet.")
	}
	if res.StatusCode != 200 {
		return nil, fmt.Errorf("Update check unavailable (HTTP %d).", res.StatusCode)
	}
	var release struct {
		Tag        string `json:"tag_name"`
		Draft      bool   `json:"draft"`
		Prerelease bool   `json:"prerelease"`
		Assets     []struct {
			Name string `json:"name"`
		} `json:"assets"`
	}
	if e = json.NewDecoder(io.LimitReader(res.Body, 2<<20)).Decode(&release); e != nil {
		return nil, errors.New("Invalid release response.")
	}
	if _, ok := stableVersion(release.Tag); !ok || release.Draft || release.Prerelease {
		return nil, errors.New("No stable release is available.")
	}
	available := false
	for _, asset := range release.Assets {
		if asset.Name == "Folio-Windows-x64.zip" {
			available = true
		}
	}
	if !available {
		return nil, errors.New("The latest release has no Windows package yet.")
	}
	return map[string]any{"current": strings.TrimSpace(versionFile), "latest": strings.TrimPrefix(release.Tag, "v"), "available": newer(release.Tag, strings.TrimSpace(versionFile)), "url": "https://github.com/" + repository + "/releases/tag/" + release.Tag}, nil
}
