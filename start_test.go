package main

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// TestLoginShell runs a tool that is only on the caller's PATH, the way
// ~/.local/bin is when only ~/.zshrc adds it.
func TestLoginShell(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "my tools")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	tool := "#!/bin/sh\nfor a in \"$@\"; do echo \"[$a]\"; done\n"
	if err := os.WriteFile(filepath.Join(dir, "crewtool"), []byte(tool), 0o755); err != nil {
		t.Fatal(err)
	}
	const base = "/usr/bin:/bin"
	run := func(sh, callerPath string, argv ...string) (string, error) {
		t.Setenv("SHELL", sh)
		t.Setenv("PATH", callerPath)
		args := append(loginShell(), argv...)
		cmd := exec.Command(args[0], args[1:]...)
		cmd.Env = []string{"PATH=" + base, "HOME=" + t.TempDir()} // as the hc server would start it
		out, err := cmd.Output()
		return string(out), err
	}
	tested := 0
	for _, sh := range []string{"/bin/zsh", "/usr/bin/zsh", "/bin/bash", "/bin/sh", "/bin/dash"} {
		if _, err := os.Stat(sh); err != nil {
			continue
		}
		tested++
		out, err := run(sh, base+":"+dir, "env", "X=1", "crewtool", "two words", "-n", "", `$HOME "q"`)
		if want := "[two words]\n[-n]\n[]\n[$HOME \"q\"]\n"; err != nil || out != want {
			t.Errorf("%s: got %q, %v; want %q", sh, out, err, want)
		}
		if _, err := run(sh, base, "env", "crewtool"); err == nil {
			t.Errorf("%s: crewtool found without the caller's PATH", sh)
		}
		// An empty caller PATH must not add an empty entry (the current folder).
		out, err = run(sh, "", "sh", "-c", `echo "$PATH"`)
		if p := strings.TrimSpace(out); err != nil || p == "" || strings.HasSuffix(p, ":") {
			t.Errorf("%s: PATH %q, %v", sh, p, err)
		}
	}
	if tested == 0 {
		t.Skip("no shell to test with")
	}
}

// fakeHC puts an hc on PATH that answers every command with script.
func fakeHC(t *testing.T, script string) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "hc"), []byte("#!/bin/sh\n"+script+"\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+":/usr/bin:/bin")
	return dir
}

func TestWaitUp(t *testing.T) {
	const limit = 700_000_000 // 0.7s
	fakeHC(t, `[ "$1" = read ] && { echo "env: claude: No such file"; exit; }; echo '{"address":"t1","state":"finished","exit_code":127}'`)
	if err := waitUp("x", limit); err == nil || !strings.Contains(err.Error(), "No such file") {
		t.Errorf("finished terminal: %v", err)
	}
	fakeHC(t, `echo '{"address":"t1","state":"live","status":{"app":"claude-code","state":"idle"}}'`)
	if err := waitUp("x", limit); err != nil {
		t.Errorf("running Claude: %v", err)
	}
	fakeHC(t, `exit 3`)
	if err := waitUp("x", limit); err != nil {
		t.Errorf("a failed hc get is not a dead terminal: %v", err)
	}
}

func TestCheckTools(t *testing.T) {
	t.Setenv("SHELL", "/bin/sh")
	t.Setenv("HC_CREW_CLAUDE", "no-such-claude")
	dir := fakeHC(t, "exit 0")
	if err := checkTools(); err == nil || !strings.Contains(err.Error(), "no-such-claude") {
		t.Errorf("missing claude: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "no-such-claude"), []byte("#!/bin/sh\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := checkTools(); err != nil {
		t.Errorf("claude on PATH: %v", err)
	}
	t.Setenv("PATH", t.TempDir())
	if err := checkTools(); err == nil || !strings.Contains(err.Error(), "hc is not") {
		t.Errorf("missing hc: %v", err)
	}
}
