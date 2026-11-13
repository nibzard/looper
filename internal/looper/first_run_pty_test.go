//go:build linux

package looper

import (
	"os"
	"path/filepath"
	"strings"
	"sync"
	"syscall"
	"testing"
	"time"

	"golang.org/x/sys/unix"

	"github.com/nibzard/looper/internal/ui"
)

// swapStdioWithStderr replaces all three standard streams with terminals.
// huh renders its forms on the standard error stream, so a form test must
// capture that stream too.
func swapStdioWithStderr(t *testing.T, in, out *os.File) {
	t.Helper()
	oldIn, oldOut, oldErr := os.Stdin, os.Stdout, os.Stderr
	os.Stdin, os.Stdout, os.Stderr = in, out, out
	t.Cleanup(func() { os.Stdin, os.Stdout, os.Stderr = oldIn, oldOut, oldErr })
}

// quietIntrChars stops the input terminal from raising SIGINT for Ctrl-C, so
// the byte always reaches the form. Bubble Tea owns raw mode only while the
// form is live; a stray signal outside that window would kill the test.
func quietIntrChars(t *testing.T, slave *os.File) {
	t.Helper()
	termios, err := unix.IoctlGetTermios(int(slave.Fd()), unix.TCGETS)
	if err != nil {
		t.Skipf("cannot read the terminal state: %v", err)
	}
	termios.Lflag &^= unix.ISIG
	if err = unix.IoctlSetTermios(int(slave.Fd()), unix.TCSETS, termios); err != nil {
		t.Skipf("cannot clear ISIG: %v", err)
	}
}

// recordScreen reads everything a terminal master emits into one string.
func recordScreen(master *os.File) func() string {
	var mu sync.Mutex
	var screen strings.Builder
	go func() {
		buf := make([]byte, 4096)
		for {
			n, err := master.Read(buf)
			if n > 0 {
				mu.Lock()
				screen.Write(buf[:n])
				mu.Unlock()
			}
			if err != nil {
				return
			}
		}
	}()
	return func() string {
		mu.Lock()
		defer mu.Unlock()
		return screen.String()
	}
}

// waitFormScreen polls the recorded terminal until want appears.
func waitFormScreen(t *testing.T, screen func() string, want string) {
	t.Helper()
	deadline := time.Now().Add(testBudget(10 * time.Second))
	for time.Now().Before(deadline) {
		if strings.Contains(screen(), want) {
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
	t.Fatalf("the terminal never showed %q: %q", want, screen())
}

// openFormTerminal prepares the terminal pair every form test needs: real
// streams for detection, a usable TERM, and byte-wise Ctrl-C delivery.
func openFormTerminal(t *testing.T) (*os.File, func() string) {
	t.Helper()
	masterIn, in := openPTY(t)
	masterOut, out := openPTY(t)
	swapStdioWithStderr(t, in, out)
	quietIntrChars(t, in)
	t.Setenv("TERM", "xterm-256color")
	return masterIn, recordScreen(masterOut)
}

// Cancelling the first-run form has no side effects: no profile is saved, no
// controller starts, and the repository lock stays free.
func TestFirstRunFormCancelLeavesNoProfile(t *testing.T) {
	c := repoConfig(t) // the run command, no flags, no profile
	masterIn, screen := openFormTerminal(t)

	type outcome struct {
		start bool
		err   error
	}
	done := make(chan outcome, 1)
	go func() {
		_, start, err := maybeFirstRun(nil, c, os.Stdin, os.Stdout, &strings.Builder{})
		done <- outcome{start, err}
	}()
	waitFormScreen(t, screen, "Coding agent")
	if _, err := os.Stat(c.ProfilePath); !os.IsNotExist(err) {
		t.Fatal("the open form must not have saved a profile yet")
	}
	masterIn.WriteString("\x03")
	select {
	case got := <-done:
		if got.err != nil || got.start {
			t.Fatalf("cancellation must return without starting: %+v", got)
		}
	case <-time.After(testBudget(10 * time.Second)):
		t.Fatal("the cancelled form never returned")
	}
	if _, err := os.Stat(c.ProfilePath); !os.IsNotExist(err) {
		t.Fatal("cancellation must not save a profile")
	}
	common, err := gitText(c.Root, "rev-parse", "--git-common-dir")
	if err != nil {
		t.Fatal(err)
	}
	if !filepath.IsAbs(common) {
		common = filepath.Join(c.Root, common)
	}
	lock, err := lockRepository(common)
	if err != nil {
		t.Fatalf("cancellation must leave the repository lock free: %v", err)
	}
	lock.Close()
}

// The reopened contract itself: an unattached tui start asks the first-run
// form on the terminal, and cancelling it exits without saving answers or
// starting any controller.
func TestTUIAsksFirstRunFormAndCancelStartsNothing(t *testing.T) {
	c := preparedRepo(t, "tui")
	masterIn, screen := openFormTerminal(t)
	_, dir := projectPaths(c)

	var stderr strings.Builder
	done := make(chan int, 1)
	go func() { done <- runTUI([]string{"tui"}, c, os.Stdout, &stderr) }()
	waitFormScreen(t, screen, "Coding agent")
	masterIn.WriteString("\x03")
	select {
	case code := <-done:
		if code != 0 {
			t.Fatalf("a cancelled first-run form must exit 0, got %d: %s", code, stderr.String())
		}
	case <-time.After(testBudget(10 * time.Second)):
		t.Fatal("the cancelled tui start never returned")
	}
	if _, err := os.Stat(c.ProfilePath); !os.IsNotExist(err) {
		t.Fatal("cancellation must not save a profile")
	}
	if _, err := os.Stat(controllerPath(dir)); !os.IsNotExist(err) {
		t.Fatal("cancellation must not start a controller")
	}
	if LoadView(dir) != nil {
		t.Fatal("cancellation must not publish a dashboard view")
	}
	if strings.Contains(stderr.String(), "Error") {
		t.Fatalf("unclean cancel: %s", stderr.String())
	}
}

// Completing the first-run form on the unattached tui path saves the answers
// as the profile, re-resolves the configuration from it, and starts the
// dashboard controller; the answers never leak one-run values.
func TestTUIFirstRunFormSavesProfileAndStartsController(t *testing.T) {
	t.Setenv("CODEX_BIN", "/bin/false")
	t.Setenv("CLAUDE_BIN", "/bin/false")
	c := preparedRepo(t, "tui")
	masterIn, screen := openFormTerminal(t)
	_, dir := projectPaths(c)

	var stderr strings.Builder
	done := make(chan int, 1)
	go func() { done <- runTUI([]string{"tui"}, c, os.Stdout, &stderr) }()
	waitFormScreen(t, screen, "Coding agent")
	// Enter accepts the highlighted choice of each question and submits the
	// form after the last one. The pump stops as soon as the profile exists,
	// so no keystroke reaches the dashboard that follows.
	deadline := time.Now().Add(testBudget(15 * time.Second))
	for time.Now().Before(deadline) {
		if _, err := os.Stat(c.ProfilePath); err == nil {
			break
		}
		masterIn.WriteString("\r")
		time.Sleep(150 * time.Millisecond)
	}
	if _, err := os.Stat(c.ProfilePath); err != nil {
		t.Fatalf("the completed form never saved a profile: %s", screen())
	}
	waitFormScreen(t, screen, "Saved settings to")
	profile, err := LoadProfile(c.ProfilePath)
	if err != nil {
		t.Fatal(err)
	}
	if profile.Agent != defaultAgent || profile.Jobs != 0 || profile.ReviewEvery == nil || *profile.ReviewEvery != 5 {
		t.Fatalf("the saved answers must carry the accepted defaults: %+v", profile)
	}
	// The dashboard controller is up; drain it through the same signal path
	// as any tui controller.
	for LoadView(dir) == nil && time.Now().Before(deadline) {
		time.Sleep(50 * time.Millisecond)
	}
	if LoadView(dir) == nil {
		t.Fatalf("the tui controller never published its first view: %s", screen())
	}
	syscall.Kill(os.Getpid(), syscall.SIGTERM)
	select {
	case code := <-done:
		if code != 0 {
			t.Fatalf("a drained tui controller must exit 0, got %d: %s", code, stderr.String())
		}
	case <-time.After(testBudget(20 * time.Second)):
		t.Fatalf("the tui controller never drained: %s", stderr.String())
	}
	waitFormScreen(t, screen, "Drain complete")
}

// `looper tui --plain` on a fully interactive terminal falls back to the CLI
// controller and still never asks the first-run form: the parsed flags reach
// the fallback instead of a re-parsed bare command line.
func TestTUIPlainFallbackSuppressesFirstRunForm(t *testing.T) {
	c := preparedRepo(t, "tui", "--plain", "--once")
	_, screen := openFormTerminal(t)

	var stderr strings.Builder
	done := make(chan int, 1)
	go func() { done <- runTUI([]string{"tui", "--plain", "--once"}, c, os.Stdout, &stderr) }()
	select {
	case code := <-done:
		if code != 0 {
			t.Fatalf("the plain CLI fallback must finish cleanly, got %d: %s", code, stderr.String())
		}
	case <-time.After(testBudget(20 * time.Second)):
		t.Fatalf("the plain CLI fallback never finished: %s", screen())
	}
	if strings.Contains(screen(), "Coding agent") {
		t.Fatalf("--plain must suppress the first-run form: %s", screen())
	}
	if _, err := os.Stat(c.ProfilePath); !os.IsNotExist(err) {
		t.Fatal("the suppressed form must not save a profile")
	}
	if !strings.Contains(stderr.String(), "running with CLI output") {
		t.Fatalf("expected the CLI fallback notice: %s", stderr.String())
	}
}

// The full editor exposes the complete saved-profile field set: both agents,
// any positive session count, both model fields, effort, the review
// frequency, and the verify and setup commands. Accepting every prefilled
// field leaves the settings unchanged.
func TestEditorFormFieldSet(t *testing.T) {
	before := settingsFromProfile(nil)
	s := before
	masterIn, screen := openFormTerminal(t)

	done := make(chan error, 1)
	go func() { done <- ui.RunEditorForm(&s) }()
	waitFormScreen(t, screen, "Coding agent")
	deadline := time.Now().Add(testBudget(20 * time.Second))
	for time.Now().Before(deadline) {
		select {
		case err := <-done:
			if err != nil {
				t.Fatalf("the editor form failed: %v", err)
			}
			for _, want := range []string{
				"Coding agent", "Review agent", "Parallel sessions",
				"Codex model", "Claude model", "reasoning effort", "Review frequency",
				"Verify command", "Setup command",
			} {
				if !strings.Contains(screen(), want) {
					t.Fatalf("the editor is missing the %q field: %s", want, screen())
				}
			}
			if s != before {
				t.Fatalf("accepting every prefilled field must keep the settings: %+v", s)
			}
			return
		default:
			masterIn.WriteString("\r")
			time.Sleep(150 * time.Millisecond)
		}
	}
	t.Fatalf("the editor form never completed: %s", screen())
}
