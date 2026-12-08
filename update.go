package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"syscall"
	"time"
)

const (
	latestURL     = "https://api.github.com/repos/shadowbane/hc-crew/releases/latest"
	checkInterval = 24 * time.Hour
	checkTimeout  = 2 * time.Second
)

// updateCheck is the cache of the last look at GitHub, kept beside the crews.
type updateCheck struct {
	Checked time.Time `json:"checked"`
	Latest  string    `json:"latest"`
}

var releaseRe = regexp.MustCompile(`^v(\d+)\.(\d+)\.(\d+)$`)

// releaseParts parses a plain vX.Y.Z; anything else (dev, git describe, dirty) is not a release.
func releaseParts(v string) ([3]int, bool) {
	var p [3]int
	s := releaseRe.FindStringSubmatch(v)
	if s == nil {
		return p, false
	}
	for i := range p {
		p[i], _ = strconv.Atoi(s[i+1])
	}
	return p, true
}

// newerRelease reports whether latest is a release above current.
func newerRelease(latest, current string) bool {
	l, ok1 := releaseParts(latest)
	c, ok2 := releaseParts(current)
	if !ok1 || !ok2 {
		return false
	}
	for i := range l {
		if l[i] != c[i] {
			return l[i] > c[i]
		}
	}
	return false
}

func updateCheckPath() string { return filepath.Join(stateRoot(), "update-check.json") }

// latestRelease returns the newest release tag, asking GitHub at most once per
// checkInterval. The time of the check is saved before asking, so a machine
// that is offline pays the timeout once a day, not on every command.
func latestRelease(now time.Time, fetch func() (string, error)) string {
	var c updateCheck
	if b, err := os.ReadFile(updateCheckPath()); err == nil {
		_ = json.Unmarshal(b, &c)
	}
	// A check in the future (the clock moved back) counts as stale.
	if age := now.Sub(c.Checked); age >= 0 && age < checkInterval {
		return c.Latest
	}
	c.Checked = now
	saveUpdateCheck(c)
	if tag, err := fetch(); err == nil && tag != "" {
		c.Latest = tag
		saveUpdateCheck(c)
	}
	return c.Latest
}

func saveUpdateCheck(c updateCheck) {
	b, _ := json.Marshal(c)
	_ = os.MkdirAll(filepath.Dir(updateCheckPath()), 0o755)
	_ = os.WriteFile(updateCheckPath(), b, 0o644)
}

func fetchLatestTag() (string, error) {
	client := &http.Client{Timeout: checkTimeout}
	req, err := http.NewRequest("GET", latestURL, nil)
	if err != nil {
		return "", err
	}
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("User-Agent", "hc-crew/"+version)
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("github: %s", resp.Status)
	}
	var r struct {
		Tag string `json:"tag_name"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&r); err != nil {
		return "", err
	}
	return r.Tag, nil
}

// autoUpdate keeps hc-crew current. With install it installs a newer release
// and re-runs the same command on it (start and resume); without, it only
// says one is out (dash and ls). HC_CREW_NO_UPDATE=1 turns it off.
func autoUpdate(install bool) {
	if os.Getenv("HC_CREW_NO_UPDATE") != "" || os.Getenv("HC_CREW_UPDATED") != "" {
		return
	}
	if _, ok := releaseParts(version); !ok {
		return
	}
	latest := latestRelease(time.Now(), fetchLatestTag)
	if !newerRelease(latest, version) {
		return
	}
	if !install {
		fmt.Fprintf(os.Stderr, "hc-crew %s is out (you have %s): run hc-crew update\n", latest, version)
		return
	}
	fmt.Fprintf(os.Stderr, "hc-crew: updating %s -> %s\n", version, latest)
	if err := cmdUpdate(); err != nil {
		fmt.Fprintf(os.Stderr, "hc-crew: update failed (%v); carrying on with %s\n", err, version)
		return
	}
	self, err := os.Executable()
	if err != nil {
		return
	}
	// The guard stops a loop if the new binary still reports an older version.
	env := append(os.Environ(), "HC_CREW_UPDATED=1")
	if err := syscall.Exec(self, os.Args, env); err != nil {
		fmt.Fprintf(os.Stderr, "hc-crew: updated, but could not restart (%v); carrying on with %s\n", err, version)
	}
}
