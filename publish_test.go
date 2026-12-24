package main

// Tests for scripts/publish.sh. Each test gets its own HOME with a
// publish.env, a garden folder, a bare git repo as REPO_URL, the real
// clarior binary, a spy around git that records pushes and a fake
// hermes-notify that records notifications. Nothing touches the network.

import (
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"
)

var (
	buildOnce sync.Once
	builtBin  string
	buildErr  error
)

// clariorBinary builds the binary once per test run.
func clariorBinary(t *testing.T) string {
	t.Helper()
	buildOnce.Do(func() {
		dir, err := os.MkdirTemp("", "clarior-bin-")
		if err != nil {
			buildErr = err
			return
		}
		builtBin = filepath.Join(dir, "clarior")
		out, err := exec.Command("go", "build", "-o", builtBin, ".").CombinedOutput()
		if err != nil {
			buildErr = &buildError{err, string(out)}
		}
	})
	if buildErr != nil {
		t.Fatalf("go build: %v", buildErr)
	}
	return builtBin
}

type buildError struct {
	err error
	out string
}

func (e *buildError) Error() string { return e.err.Error() + ": " + e.out }

type pubEnv struct {
	t                    *testing.T
	home, garden, remote string
}

func newPubEnv(t *testing.T) *pubEnv {
	t.Helper()
	for _, tool := range []string{"bash", "git", "flock", "sha256sum"} {
		if _, err := exec.LookPath(tool); err != nil {
			t.Skipf("%s not available", tool)
		}
	}
	realGit, _ := exec.LookPath("git")
	home := t.TempDir()
	e := &pubEnv{t: t, home: home, garden: filepath.Join(home, "garden"), remote: filepath.Join(home, "remote.git")}
	e.mkdir(e.garden)
	e.mkdir(filepath.Join(home, "bin"))
	if out, err := exec.Command(realGit, "init", "-q", "--bare", e.remote).CombinedOutput(); err != nil {
		t.Fatalf("git init --bare: %v %s", err, out)
	}
	e.write(".local/share/clarior/clarior", "#!/bin/sh\nexec '"+clariorBinary(t)+"' \"$@\"\n", 0o755)
	e.write("bin/git", "#!/bin/sh\nfor a in \"$@\"; do [ \"$a\" = push ] && echo push >> \"$HOME/push.log\"; done\nexec '"+realGit+"' \"$@\"\n", 0o755)
	e.write("bin/hermes-notify", "#!/bin/sh\nprintf '%s\\n---\\n' \"$*\" >> \"$HOME/notify.log\"\n", 0o755)
	e.config(e.garden, 0)
	return e
}

func (e *pubEnv) mkdir(path string) {
	if err := os.MkdirAll(path, 0o755); err != nil {
		e.t.Fatal(err)
	}
}

// write creates home/rel.
func (e *pubEnv) write(rel, content string, mode os.FileMode) {
	e.t.Helper()
	path := filepath.Join(e.home, filepath.FromSlash(rel))
	e.mkdir(filepath.Dir(path))
	if err := os.WriteFile(path, []byte(content), mode); err != nil {
		e.t.Fatal(err)
	}
}

func (e *pubEnv) note(name, content string) {
	e.write("garden/"+name, content, 0o644)
}

func (e *pubEnv) config(gardenDir string, quietSecs int) {
	e.write(".config/clarior/publish.env", strings.Join([]string{
		"GARDEN_DIR='" + gardenDir + "'",
		"BASE_URL=https://example.org",
		"REPO_URL='" + e.remote + "'",
		"QUIET_SECS=" + strconv.Itoa(quietSecs),
		"",
	}, "\n"), 0o644)
}

// run executes scripts/publish.sh in the test HOME and expects exit 0.
func (e *pubEnv) run(extraEnv ...string) string {
	e.t.Helper()
	out, code := e.exec(extraEnv...)
	if code != 0 {
		e.t.Fatalf("publish.sh exit %d, want 0:\n%s", code, out)
	}
	return out
}

// runFailing executes scripts/publish.sh and expects a non-zero exit.
func (e *pubEnv) runFailing(extraEnv ...string) string {
	e.t.Helper()
	out, code := e.exec(extraEnv...)
	if code == 0 {
		e.t.Fatalf("publish.sh exit 0, want a failure:\n%s", out)
	}
	return out
}

func (e *pubEnv) exec(extraEnv ...string) (string, int) {
	e.t.Helper()
	cmd := exec.Command("bash", "scripts/publish.sh")
	cmd.Env = append([]string{
		"HOME=" + e.home,
		"PATH=" + filepath.Join(e.home, "bin") + ":" + os.Getenv("PATH"),
	}, extraEnv...)
	out, err := cmd.CombinedOutput()
	if ee, ok := err.(*exec.ExitError); ok {
		return string(out), ee.ExitCode()
	}
	if err != nil {
		e.t.Fatalf("publish.sh: %v", err)
	}
	return string(out), 0
}

// count returns the number of entries in a spy log (push.log, notify.log).
func (e *pubEnv) count(log, sep string) int {
	data, err := os.ReadFile(filepath.Join(e.home, log))
	if os.IsNotExist(err) {
		return 0
	}
	if err != nil {
		e.t.Fatal(err)
	}
	return strings.Count(string(data), sep)
}

func (e *pubEnv) pushes() int        { return e.count("push.log", "push\n") }
func (e *pubEnv) notifications() int { return e.count("notify.log", "\n---\n") }

// ghPages returns a file from the gh-pages branch of the fake remote.
func (e *pubEnv) ghPages(rel string) (string, bool) {
	out, err := exec.Command("git", "--git-dir", e.remote, "show", "gh-pages:"+rel).Output()
	return string(out), err == nil
}

func TestPublishDeploysExportToGhPages(t *testing.T) {
	e := newPubEnv(t)
	e.note("test-publish.md", "Just one sentence.\n")
	e.run()
	if got := e.pushes(); got != 1 {
		t.Fatalf("pushes = %d, want 1", got)
	}
	page, ok := e.ghPages("test-publish/index.html")
	if !ok || !strings.Contains(page, "<title>test-publish") {
		t.Errorf("note page missing on gh-pages (ok=%v):\n%s", ok, page)
	}
	if cname, _ := e.ghPages("CNAME"); cname != "example.org\n" {
		t.Errorf("CNAME on gh-pages = %q, want %q", cname, "example.org\n")
	}
}

func (e *pubEnv) logLines() int { return e.count(".local/state/clarior/publish.log", "\n") }

func TestPublishSkipsUnchangedFolder(t *testing.T) {
	e := newPubEnv(t)
	e.note("a.md", "One.\n")
	e.run()
	lines := e.logLines()
	e.run()
	if got := e.pushes(); got != 1 {
		t.Errorf("pushes = %d, want 1 (folder unchanged)", got)
	}
	if lines == 0 || e.logLines() != lines {
		t.Errorf("publish.log lines %d -> %d, want >0 and unchanged by an idle run", lines, e.logLines())
	}
}

// A same-size edit of a file with spaces in its name must still count as a
// change (the mtime is part of the fingerprint).
func TestPublishRedeploysSameSizeEditOfSpacedName(t *testing.T) {
	e := newPubEnv(t)
	e.note("my note.md", "aaa\n")
	e.run()
	e.note("my note.md", "bbb\n")
	earlier := time.Now().Add(-time.Hour)
	if err := os.Chtimes(filepath.Join(e.garden, "my note.md"), earlier, earlier); err != nil {
		t.Fatal(err)
	}
	e.run()
	if got := e.pushes(); got != 2 {
		t.Errorf("pushes = %d, want 2", got)
	}
}

// Installing new code (a different binary) republishes an unchanged folder.
func TestPublishRedeploysWhenBinaryChanges(t *testing.T) {
	e := newPubEnv(t)
	e.note("a.md", "One.\n")
	e.run()
	e.write(".local/share/clarior/clarior", "#!/bin/sh\n# v2\nexec '"+clariorBinary(t)+"' \"$@\"\n", 0o755)
	e.run()
	if got := e.pushes(); got != 2 {
		t.Errorf("pushes = %d, want 2", got)
	}
}

// While Syncthing is still writing (a file changed less than QUIET_SECS
// ago), nothing is deployed; a later tick picks it up.
func TestPublishWaitsForQuietPeriod(t *testing.T) {
	e := newPubEnv(t)
	e.config(e.garden, 3600)
	e.note("a.md", "Just synced.\n")
	e.run()
	if got := e.pushes(); got != 0 {
		t.Errorf("pushes = %d, want 0 inside the quiet period", got)
	}
}

// Syncthing keeps the source device's (old) mtime; the quiet period must
// still hold for a file that only just arrived.
func TestPublishQuietPeriodIgnoresOldMtimeOfFreshFile(t *testing.T) {
	e := newPubEnv(t)
	e.config(e.garden, 3600)
	e.note("a.md", "Written yesterday on the laptop, synced just now.\n")
	old := time.Now().Add(-24 * time.Hour)
	if err := os.Chtimes(filepath.Join(e.garden, "a.md"), old, old); err != nil {
		t.Fatal(err)
	}
	e.run()
	if got := e.pushes(); got != 0 {
		t.Errorf("pushes = %d, want 0 (file arrived just now)", got)
	}
}

func (e *pubEnv) notifyText() string {
	data, _ := os.ReadFile(filepath.Join(e.home, "notify.log"))
	return string(data)
}

// The acceptance check from the spec: GARDEN_DIR pointing at an empty
// folder must not wipe the site, and repeated ticks notify only once.
func TestPublishRefusesEmptyFolderAndNotifiesOnce(t *testing.T) {
	e := newPubEnv(t)
	empty := filepath.Join(e.home, "empty")
	e.mkdir(empty)
	e.config(empty, 0)
	e.runFailing()
	e.runFailing()
	if got := e.pushes(); got != 0 {
		t.Errorf("pushes = %d, want 0", got)
	}
	if got := e.notifications(); got != 1 {
		t.Errorf("notifications = %d, want exactly 1:\n%s", got, e.notifyText())
	}
	if !strings.Contains(e.notifyText(), "Blog-Publish fehlgeschlagen") {
		t.Errorf("notification lacks the title:\n%s", e.notifyText())
	}
}

// Losing more than half the notes at once looks like a half-synced folder:
// refuse until FORCE=1.
func TestPublishRefusesLosingHalfTheNotesUnlessForced(t *testing.T) {
	e := newPubEnv(t)
	for _, n := range []string{"a", "b", "c", "d", "e"} {
		e.note(n+".md", "Note "+n+".\n")
	}
	e.run()
	for _, n := range []string{"b", "c", "d"} {
		if err := os.Remove(filepath.Join(e.garden, n+".md")); err != nil {
			t.Fatal(err)
		}
	}
	e.runFailing() // 2 of 5 left
	if got := e.pushes(); got != 1 {
		t.Fatalf("pushes = %d, want 1 (shrink refused)", got)
	}
	if got := e.notifications(); got != 1 {
		t.Errorf("notifications = %d, want 1", got)
	}
	e.run("FORCE=1")
	if got := e.pushes(); got != 2 {
		t.Errorf("pushes = %d, want 2 after FORCE=1", got)
	}
}

// After a successful deploy the error memory is reset, so the next failure
// notifies again even if it is the same failure as before.
func TestPublishNotifiesAgainAfterRecovery(t *testing.T) {
	e := newPubEnv(t)
	empty := filepath.Join(e.home, "empty")
	e.mkdir(empty)
	e.note("a.md", "One.\n")
	e.config(empty, 0)
	e.runFailing()
	e.config(e.garden, 0)
	e.run()
	e.config(empty, 0)
	e.runFailing()
	if got := e.notifications(); got != 2 {
		t.Errorf("notifications = %d, want 2", got)
	}
}

// Back in sync with the last deploy (the folder or config was restored,
// nothing to deploy) also resets the error memory.
func TestPublishNotifiesAgainAfterReturningToTheDeployedState(t *testing.T) {
	e := newPubEnv(t)
	empty := filepath.Join(e.home, "empty")
	e.mkdir(empty)
	e.note("a.md", "One.\n")
	e.run()
	e.config(empty, 0)
	e.runFailing()
	e.config(e.garden, 0)
	e.run() // unchanged since the last deploy: no push
	e.config(empty, 0)
	e.runFailing()
	if got := e.pushes(); got != 1 {
		t.Errorf("pushes = %d, want 1", got)
	}
	if got := e.notifications(); got != 2 {
		t.Errorf("notifications = %d, want 2", got)
	}
}

// A failed push leaves no fingerprint behind: the next tick retries.
func TestPublishRetriesAfterFailedPush(t *testing.T) {
	e := newPubEnv(t)
	e.note("a.md", "One.\n")
	good := e.remote
	e.remote = filepath.Join(e.home, "missing.git")
	e.config(e.garden, 0)
	e.runFailing()
	if got := e.notifications(); got != 1 {
		t.Errorf("notifications = %d, want 1 for the failed push", got)
	}
	e.remote = good
	e.config(e.garden, 0)
	e.run()
	if _, ok := e.ghPages("a/index.html"); !ok {
		t.Errorf("not deployed after the remote came back")
	}
}

// The binary's own error message reaches the HUD notification, once: the
// timestamp and the random temp dir must not make each tick look new.
func TestPublishReportsExportError(t *testing.T) {
	e := newPubEnv(t)
	e.note("a.md", "One.\n")
	e.write(".local/share/clarior/clarior", "#!/bin/sh\necho \"$(date '+%Y/%m/%d %H:%M:%S') write $2: boom\" >&2\nexit 1\n", 0o755)
	e.runFailing()
	e.runFailing()
	if !strings.Contains(e.notifyText(), "boom") {
		log, _ := os.ReadFile(filepath.Join(e.home, ".local/state/clarior/publish.log"))
		t.Errorf("notification lacks the export error:\n%s\npublish.log:\n%s", e.notifyText(), log)
	}
	if got := e.notifications(); got != 1 {
		t.Errorf("notifications = %d, want 1:\n%s", got, e.notifyText())
	}
}

// P2.3: the publisher keeps first-seen and edit dates in the garden
// (GARDEN_DIR/.garden/state.json), and that file never triggers a deploy.
func TestPublishKeepsStateInTheGarden(t *testing.T) {
	e := newPubEnv(t)
	e.note("a.md", "One.\n")
	e.run()
	data, err := os.ReadFile(filepath.Join(e.garden, ".garden", "state.json"))
	if err != nil || !strings.Contains(string(data), `"a"`) {
		t.Fatalf("state.json: %v\n%s", err, data)
	}
	e.run()
	if got := e.pushes(); got != 1 {
		t.Errorf("pushes = %d, want 1 (writing the state is no change)", got)
	}
	if _, ok := e.ghPages("media/.garden/state.json"); ok {
		t.Error("state.json published under /media/")
	}
}

// Saving a draft under _wip/ (never published) must not trigger a deploy.
func TestPublishIgnoresUnderscoreDrafts(t *testing.T) {
	e := newPubEnv(t)
	e.note("a.md", "One.\n")
	e.run()
	e.note("_wip/draft.md", "Not yet.\n")
	e.note("_test-publish.md", "Not yet either.\n")
	e.run()
	if got := e.pushes(); got != 1 {
		t.Errorf("pushes = %d, want 1 (only drafts changed)", got)
	}
}

// A run that overlaps a still-running one (slow push) exits at once.
func TestPublishExitsWhenAnotherRunHoldsTheLock(t *testing.T) {
	e := newPubEnv(t)
	e.note("a.md", "One.\n")
	e.mkdir(filepath.Join(e.home, ".local/state/clarior"))
	f, err := os.Create(filepath.Join(e.home, ".local/state/clarior/publish.lock"))
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		t.Fatal(err)
	}
	e.run()
	if got := e.pushes(); got != 0 {
		t.Errorf("pushes = %d, want 0 while locked", got)
	}
}
