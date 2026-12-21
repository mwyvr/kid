// A utility to generate or inspect kid.IDs.
package main

import (
	"bufio"
	"flag"
	"fmt"
	"io"
	"os"
	"runtime"
	"runtime/debug"
	"strings"

	"github.com/mwyvr/kid/v2"
)

func main() {
	count := 1
	showVersion := false
	flag.IntVar(&count, "c", count, "Generate N-count IDs")
	flag.BoolVar(&showVersion, "version", showVersion, "Print version and exit")
	flag.Usage = func() {
		fs := flag.CommandLine
		fcount := fs.Lookup("c")

		fmt.Fprintf(os.Stderr, "Usage: kid\n\n")
		fmt.Fprintf(os.Stderr, "Options:\n")
		fmt.Fprintf(os.Stderr, "  kid 06bpk9h5kd17xd7z\t\tDecode the supplied Base32 ID\n")
		fmt.Fprintf(os.Stderr, "  kid -%s N\t\t\t%s default: %s\n", fcount.Name, fcount.Usage, fcount.DefValue)
		fmt.Fprintf(os.Stderr, "  echo 06bpk9h5kd17xd7z | kid\t\tDecode IDs from stdin\n")
		fmt.Fprintf(os.Stderr, "  kid -version\t\t\tPrint version and exit\n\n")
		fmt.Fprintf(os.Stderr, "With no ID arguments and nothing to decode on stdin, kid generates %s random ID encoded as Base32.\n", fcount.DefValue)
		fmt.Fprintf(os.Stderr, "-c always generates and never reads stdin; use it in scripts, cron and CI.\n")
		fmt.Fprintf(os.Stderr, "Generate and inspect 4 random IDs using Linux/Unix command substitution:\n")
		fmt.Fprintf(os.Stderr, "  kid `kid -c 4`\n")
	}
	flag.Parse()
	args := flag.Args()

	if showVersion {
		fmt.Printf("kid %s (%s %s/%s)\n", version(), runtime.Version(), runtime.GOOS, runtime.GOARCH)
		return
	}

	if count < 1 {
		fmt.Fprintf(os.Stderr, "kid: Error, -c must be at least 1, got %d.\n", count)
		os.Exit(1)
	}

	countSet := false
	flag.Visit(func(f *flag.Flag) { countSet = countSet || f.Name == "c" })

	// Positional args always decode and -c always generates; neither reads
	// stdin, so `kid -c N` never blocks on a held-open stdin in scripts, cron
	// or CI. Only bare `kid` consults a non-terminal stdin.
	switch {
	case countSet && len(args) > 0:
		fmt.Fprintf(os.Stderr, "kid: Error, cannot generate ID(s) and inspect at the same time.\n")
		flag.Usage()
		os.Exit(1)
	case len(args) > 0:
		os.Exit(decodeIDs(args))
	case countSet || isTerminal(os.Stdin):
		os.Exit(generate(count))
	}

	// Bare kid on a non-terminal stdin decodes its tokens, reading to EOF like
	// cat, so it waits on a pipe that is held open without being written. An
	// empty stream (empty pipe or file, /dev/null) has nothing to decode, so
	// kid generates. A stdin that cannot be read at all is reported as an
	// error, not treated as an empty stream.
	data, err := io.ReadAll(os.Stdin)
	if err != nil {
		fmt.Fprintf(os.Stderr, "kid: reading stdin: %v\n", err)
		os.Exit(1)
	}
	vals := strings.Fields(string(data))
	if len(vals) == 0 {
		os.Exit(generate(count))
	}
	os.Exit(decodeIDs(vals))
}

// generate writes n new IDs, one per line, through a buffer.
func generate(n int) int {
	w := bufio.NewWriter(os.Stdout)
	for range n {
		fmt.Fprintln(w, kid.New())
	}
	if err := w.Flush(); err != nil {
		fmt.Fprintf(os.Stderr, "kid: writing output: %v\n", err)
		return 1
	}
	return 0
}

// decodeIDs decodes and prints each value, returning 1 if any fails, so
// pipelines can detect bad input.
func decodeIDs(vals []string) int {
	w := bufio.NewWriter(os.Stdout)
	failed := false
	for _, arg := range vals {
		id, err := kid.Parse(arg)
		if err != nil {
			fmt.Fprintf(os.Stderr, "[%s] %s\n", arg, err)
			failed = true
			continue
		}

		fmt.Fprintf(w, "%s ts:%d seq:%4d rnd:%7d %s ID{%s}\n", arg,
			id.Timestamp(), id.Sequence(), id.Random(), id.Time(), asHex(id.Bytes()))
	}
	if err := w.Flush(); err != nil {
		fmt.Fprintf(os.Stderr, "kid: writing output: %v\n", err)
		return 1
	}
	if failed {
		return 1
	}
	return 0
}

// isTerminal reports whether f is a terminal, not piped input.
func isTerminal(f *os.File) bool {
	info, err := f.Stat()
	return err == nil && info.Mode()&os.ModeCharDevice != 0
}

// asHex formats id[:] bytes as 0xab hex strings
func asHex(b []byte) string {
	var s []string
	for _, v := range b {
		s = append(s, fmt.Sprintf("%#02x", v))
	}

	return strings.Join(s, ", ")
}

// version reports the module version from the build info: the module's
// release tag for an installed build, a pseudo-version for a local build
// from a VCS checkout (with "+dirty" appended while the tree has
// uncommitted changes), or "(devel)" for a local build without VCS info.
// "(unknown)" is the fallback when build info is unavailable.
func version() string {
	if bi, ok := debug.ReadBuildInfo(); ok && bi.Main.Version != "" {
		return bi.Main.Version
	}
	return "(unknown)"
}
