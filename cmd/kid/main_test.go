package main

import (
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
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
// that must not block generation.
func TestGenerateOnDevNull(t *testing.T) {
	bin := buildKid(t)
	cmd := exec.Command(bin, "-c", "3")
	cmd.Stdin = nil // os/exec: the process reads from os.DevNull
	var stdout strings.Builder
	cmd.Stdout = &stdout
	if err := cmd.Run(); err != nil {
		t.Fatalf("run: %v", err)
	}
	if got := len(strings.Fields(stdout.String())); got != 3 {
		t.Errorf("generated %d IDs, want 3 (out=%q)", got, stdout.String())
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

	// generate + inspect at once is an error, via args or via piped data.
	_, errOut, code := run(t, bin, "", "-c", "2", validID)
	if code != 1 || !strings.Contains(errOut, "cannot generate") {
		t.Errorf("-c with arg: exit %d, stderr=%q", code, errOut)
	}
	_, errOut, code = run(t, bin, validID+"\n", "-c", "2")
	if code != 1 || !strings.Contains(errOut, "cannot generate") {
		t.Errorf("-c with piped data: exit %d, stderr=%q", code, errOut)
	}

	// -c below 1 is rejected regardless of stdin.
	_, errOut, code = run(t, bin, "", "-c", "0")
	if code != 1 || !strings.Contains(errOut, "at least 1") {
		t.Errorf("-c 0: exit %d, stderr=%q", code, errOut)
	}
}
