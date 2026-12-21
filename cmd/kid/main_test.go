package main

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

// validID is a known-good encoded kid.ID (see kid_test.go test vectors).
const validID = "06bprg666xzm7hpg"

// buildKid builds the cmd/kid binary once per test run and returns its path.
func buildKid(t *testing.T) string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "kid")
	if runtime.GOOS == "windows" {
		bin += ".exe"
	}
	if out, err := exec.Command("go", "build", "-o", bin, ".").CombinedOutput(); err != nil {
		t.Fatalf("build: %v\n%s", err, out)
	}
	return bin
}

// run executes the built binary with the given stdin and args, returning
// stdout, stderr, and the exit code.
func run(t *testing.T, bin, stdin string, args ...string) (string, string, int) {
	t.Helper()
	cmd := exec.Command(bin, args...)
	cmd.Stdin = strings.NewReader(stdin)
	var stdout, stderr strings.Builder
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	code := 0
	if err != nil {
		ee, ok := err.(*exec.ExitError)
		if !ok {
			t.Fatalf("run %v: %v", args, err)
		}
		code = ee.ExitCode()
	}
	return stdout.String(), stderr.String(), code
}

// TestGenerateOnEmptyStdin covers the behavior fixed in v2.1.3: a
// non-interactive but empty stdin (empty pipe, empty file, cron's /dev/null)
// must generate, not error or silently do nothing.
func TestGenerateOnEmptyStdin(t *testing.T) {
	bin := buildKid(t)
	for _, tc := range []struct {
		name  string
		stdin string
		args  []string
		want  int // IDs expected on stdout
	}{
		{"empty stdin, default count", "", nil, 1},
		{"empty stdin, -c 3", "", []string{"-c", "3"}, 3},
		{"whitespace-only stdin", "  \n\t\n", nil, 1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			out, errOut, code := run(t, bin, tc.stdin, tc.args...)
			if code != 0 {
				t.Fatalf("exit %d, stderr=%q", code, errOut)
			}
			if got := len(strings.Fields(out)); got != tc.want {
				t.Errorf("generated %d IDs, want %d (out=%q)", got, tc.want, out)
			}
		})
	}
}

// TestGenerateOnDevNull covers cron-style stdin: per os/exec, a nil Stdin
// gives the process the null device, a character stream carrying no data
// that must not block generation. The bare-kid subtest also executes the
// isTerminal(os.Stdin) true branch on Unix (os.DevNull has ModeCharDevice);
// a true terminal assertion would require a pty dependency, which we avoid.
func TestGenerateOnDevNull(t *testing.T) {
	bin := buildKid(t)
	for _, tc := range []struct {
		name string
		args []string
		want int
	}{
		{"bare", nil, 1},
		{"-c 3", []string{"-c", "3"}, 3},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cmd := exec.Command(bin, tc.args...)
			cmd.Stdin = nil // os/exec: the process reads from os.DevNull
			var stdout strings.Builder
			cmd.Stdout = &stdout
			if err := cmd.Run(); err != nil {
				t.Fatalf("run %v: %v", tc.args, err)
			}
			if got := len(strings.Fields(stdout.String())); got != tc.want {
				t.Errorf("generated %d IDs, want %d (out=%q)", got, tc.want, stdout.String())
			}
		})
	}
}

// TestDecode covers inspecting IDs from args and from piped data.
func TestDecode(t *testing.T) {
	bin := buildKid(t)

	out, _, code := run(t, bin, "", validID)
	if code != 0 || !strings.Contains(out, "ts:") {
		t.Errorf("decode arg: exit %d, out=%q", code, out)
	}

	out, _, code = run(t, bin, validID+"\n")
	if code != 0 || !strings.Contains(out, "ts:") {
		t.Errorf("decode piped: exit %d, out=%q", code, out)
	}

	_, _, code = run(t, bin, "notanid\n")
	if code != 1 {
		t.Errorf("piped bad value: exit %d, want 1", code)
	}
}

// TestConflictAndCount covers the ambiguity guard and the -c bounds check.
func TestConflictAndCount(t *testing.T) {
	bin := buildKid(t)

	// -c with positional args is an error for any count, 1 included.
	for _, n := range []string{"1", "2"} {
		_, errOut, code := run(t, bin, "", "-c", n, validID)
		if code != 1 || !strings.Contains(errOut, "cannot generate") {
			t.Errorf("-c %s with arg: exit %d, stderr=%q", n, code, errOut)
		}
	}
	// -c generates and never reads stdin, so piped data is ignored.
	out, errOut, code := run(t, bin, validID+"\n", "-c", "2")
	if code != 0 || len(strings.Fields(out)) != 2 || strings.Contains(out, validID) {
		t.Errorf("-c 2 with piped data: exit %d, out=%q, stderr=%q; want 2 new IDs", code, out, errOut)
	}

	// -c below 1 is rejected regardless of stdin.
	_, errOut, code = run(t, bin, "", "-c", "0")
	if code != 1 || !strings.Contains(errOut, "at least 1") {
		t.Errorf("-c 0: exit %d, stderr=%q", code, errOut)
	}
}

// TestCountIgnoresHeldOpenStdin covers stdin a parent holds open and never
// writes (a CI runner or supervisor that leaves its pipe attached): -c must
// generate without reading stdin, so it returns promptly instead of blocking.
func TestCountIgnoresHeldOpenStdin(t *testing.T) {
	bin := buildKid(t)
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	defer r.Close()
	defer w.Close() // held open, never written, until the test returns

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, bin, "-c", "2")
	cmd.Stdin = r
	out, err := cmd.Output()
	if ctx.Err() != nil {
		t.Fatalf("kid -c 2 blocked on a held-open stdin (killed after 5s)")
	}
	if err != nil {
		t.Fatalf("run: %v", err)
	}
	if got := len(strings.Fields(string(out))); got != 2 {
		t.Errorf("generated %d IDs, want 2 (out=%q)", got, out)
	}
}

// TestRoundTrip covers `kid -c N | kid`: generated IDs piped into bare kid
// are decoded, not regenerated.
func TestRoundTrip(t *testing.T) {
	bin := buildKid(t)
	gen, _, code := run(t, bin, "", "-c", "3")
	if code != 0 {
		t.Fatalf("generate: exit %d", code)
	}
	out, _, code := run(t, bin, gen)
	if code != 0 || strings.Count(out, "ts:") != 3 {
		t.Errorf("decode generated: exit %d, out=%q", code, out)
	}
}
