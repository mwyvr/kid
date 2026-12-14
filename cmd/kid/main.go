// A utility to generate or inspect kid.IDs.
package main

import (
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
		fmt.Fprintf(os.Stderr, "With no parameters and no data on stdin, kid generates %s random ID encoded as Base32.\n", fcount.DefValue)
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

	// Decide between generating and inspecting by whether there is input to
	// inspect, not by whether stdin is a terminal: positional args first, then
	// piped or redirected stdin. A terminal, /dev/null, or an empty stream
	// carries no data, so kid generates - which keeps `kid -c N` working in
	// scripts and cron where stdin is non-interactive but empty.
	var vals []string
	switch {
	case len(args) > 0:
		vals = args
	case !isTerminal(os.Stdin):
		data, err := io.ReadAll(os.Stdin)
		if err != nil {
			fmt.Fprintf(os.Stderr, "kid: reading stdin: %v\n", err)
			os.Exit(1)
		}
		vals = strings.Fields(string(data))
	}

	if count > 1 && len(vals) > 0 {
		fmt.Fprintf(os.Stderr, "kid: Error, cannot generate ID(s) and inspect at the same time.\n")
		flag.Usage()
		os.Exit(1)
	}

	if len(vals) == 0 {
		// no input to inspect: generate one or -c N ids
		for c := 1; c <= count; c++ {
			fmt.Fprintf(os.Stdout, "%s\n", kid.New())
		}
		return
	}

	os.Exit(decodeIDs(vals))
}

// decodeIDs decodes and prints each value, returning 1 if any fails, so
// pipelines can detect bad input.
func decodeIDs(vals []string) int {
	failed := false
	for _, arg := range vals {
		id, err := kid.Parse(arg)
		if err != nil {
			fmt.Fprintf(os.Stderr, "[%s] %s\n", arg, err)
			failed = true
			continue
		}

		fmt.Printf("%s ts:%d seq:%4d rnd:%7d %s ID{%s}\n", arg,
			id.Timestamp(), id.Sequence(), id.Random(), id.Time(), asHex(id.Bytes()))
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
