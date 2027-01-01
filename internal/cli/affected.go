package cli

import (
	"bufio"
	"errors"
	"fmt"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"github.com/seanb4t/codegraph-go/internal/cli/present"
	"github.com/seanb4t/codegraph-go/internal/query"
)

// newAffectedCmd builds `codegraph affected [files...]` (QRY-06's
// affected sibling, D-07): the test symbols reachable from the given
// changed files via the D-04 reverse-adjacency map, filtered to
// isTestSymbol matches (query-time derivation, not a persisted
// test-coverage edge — see D-07's documented divergence). --json emits
// this plan's own AffectedResult shape (query.MarshalAffectedJSON) — no
// golden oracle exists for this command (D-07a).
//
// SURF-04/08-05 (CONTEXT D-05): also wires the scripting surface —
// --stdin (union'd with positional args), -d/--depth, -f/--filter
// <glob>, -q/--quiet, -j/--json — so `git diff --name-only | codegraph
// affected --stdin --quiet` works as a clean git-hook/CI pipeline stage.
// Args is relaxed from MinimumNArgs(1) to ArbitraryArgs so a
// zero-positional --stdin invocation isn't rejected by cobra before
// RunE ever runs.
func newAffectedCmd() *cobra.Command {
	var path string
	var jsonOut bool
	var stdinFlag bool
	var depth int
	var filter string
	var quiet bool

	cmd := &cobra.Command{
		Use:   "affected [files...]",
		Short: "List test symbols impacted by changes to the given files",
		Long: "List the symbols of test files that reach a symbol of the given files\n" +
			"through a chain of calls that the index stores. A symbol of a given file\n" +
			"is not listed.\n\n" +
			"The path of a file shows whether it is a test file, by the convention of\n" +
			"its language: a_test.go, ATest.java, test_a.py or a.test.ts. A chain ends\n" +
			"at a Go test file, so a test behind a helper in that file is not listed.\n" +
			"In the other languages it goes on. The names of each language are in\n" +
			"https://github.com/seanb4t/codegraph-go/blob/main/docs/LANGUAGE-CAPABILITY-MATRIX.md\n\n" +
			"In every language but Go, a note in the output names a limit of the\n" +
			"language that can hide a test. When the index skipped a test file or a\n" +
			"given file, for its size or because its extraction failed, a note gives\n" +
			"the number of such files, and codegraph status --skipped lists them.\n" +
			"--quiet prints only paths, so it prints no note.\n" +
			"--json has the notes.\n\n" +
			"The text in brackets after a Go test is the build constraint of its file.\n" +
			"A plain go test does not run a test with a tag of your own, such as\n" +
			"[integration]: the tag must be in the -tags flag. A test with [linux] runs\n" +
			"only on that system, and one with [cgo] runs when cgo is on. A constraint\n" +
			"can be an expression, so do not copy it into a command.\n" +
			"--json has the constraint in the field build, and --quiet leaves it out.\n\n" +
			"A test of Go, TypeScript or JavaScript can be a callback, such as that of\n" +
			"it() or of a Ginkgo suite. The list then has one row of the kind file for\n" +
			"its test file, and the row does not name the test.\n\n" +
			"A given file that the index does not hold gives no test, and a chain\n" +
			"longer than --depth gives none.\n\n" +
			"A call through a value of an interface type is no call of a type that\n" +
			"implements the interface. So a test that reaches a changed file only\n" +
			"through an interface value is not listed.",
		Args: cobra.ArbitraryArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			files, err := collectAffectedFiles(cmd, args, stdinFlag)
			if err != nil {
				return err
			}

			if len(files) == 0 {
				// SURF-04: zero input (no positional args, no/empty stdin) is
				// an advisory, not an error — a git hook piping `git diff
				// --name-only` on a no-op diff must exit 0 cleanly. Handled
				// before query.OpenAt so this path never requires an index.
				if !quiet {
					fmt.Fprintln(cmd.OutOrStdout(), "no files provided (pass files as positional args or use --stdin)")
				}
				return nil
			}

			start, err := resolveStartPath(path)
			if err != nil {
				return err
			}

			eng, closer, err := query.OpenAt(start)
			if err != nil {
				return err
			}
			defer closer.Close()

			// SURF-04/08-04/08-05: engine's Affected takes a depth-bounded
			// BFS parameter; 0 uses defaultAffectedDepth (5), negative is
			// rejected by the engine's own validateDepth.
			result, err := eng.Affected(files, depth)
			if err != nil {
				return err
			}

			if filter != "" {
				filtered := make([]query.Location, 0, len(result.AffectedTests))
				for _, l := range result.AffectedTests {
					ok, err := filepath.Match(filter, l.FilePath)
					if err != nil {
						return fmt.Errorf("affected: invalid --filter glob %q: %w", filter, err)
					}
					if ok {
						filtered = append(filtered, l)
					}
				}
				result.AffectedTests = filtered
			}

			if jsonOut {
				data, err := query.MarshalAffectedJSON(result)
				if err != nil {
					return err
				}
				return writeJSONLine(cmd, data)
			}

			out := cmd.OutOrStdout()

			if quiet {
				// SURF-04/T-08-05-01/T-08-05-04: plain, unstyled, one path
				// per line — no present.RenderFiles, no WorktreeNotice. Safe
				// to pipe straight into another command.
				//
				// WR-03: a FilePath containing an embedded \n or \r is
				// skipped rather than emitted verbatim — POSIX filesystems
				// permit any byte except NUL and '/' in a filename,
				// including a literal newline, and this output's whole
				// contract is one-path-per-line machine-readable text safe
				// to pipe into another command
				// (`for line in $(codegraph affected --quiet); do ...`). A
				// path with an embedded newline would otherwise inject an
				// attacker-controlled extra "line" into that stream.
				seen := make(map[string]bool, len(result.AffectedTests))
				for _, l := range result.AffectedTests {
					if seen[l.FilePath] {
						continue
					}
					seen[l.FilePath] = true
					if strings.ContainsAny(l.FilePath, "\n\r") {
						continue
					}
					fmt.Fprintf(out, "%s\n", l.FilePath)
				}
				return nil
			}

			// Styled branch (D-08/D-09/D-10, CLI-01): lives strictly after
			// the --json and --quiet early returns above (the quiet branch
			// is never styled) and before the frozen plain path below.
			// present.RenderNotice + RenderAffected strip back byte-for-byte
			// to that plain path's output.
			mode := resolveColor(cmd)
			if mode.Styled {
				w := mode.Writer(out)
				pal := present.NewPalette(mode.Dark)
				if err := present.RenderNotice(query.WorktreeNotice(eng.WorktreeMismatch(cmd.Context())), pal, w); err != nil {
					return err
				}
				return present.RenderAffected(result, pal, w)
			}

			// Compact worktree notice (WORK-02, D-12): lives strictly inside
			// the human-output branch, AFTER the --json and --quiet early
			// returns above — see explore.go's call site for the full
			// rationale. WR-04: this command was previously omitted (all 7
			// other read commands had it) with no documented reason — an
			// oversight, now closed.
			fmt.Fprint(out, query.WorktreeNotice(eng.WorktreeMismatch(cmd.Context())))
			if len(result.AffectedTests) == 0 {
				fmt.Fprintln(out, result.NoTestsText())
			} else {
				fmt.Fprintf(out, "%d affected test(s):\n", len(result.AffectedTests))
			}
			for _, l := range result.AffectedTests {
				fmt.Fprintf(out, "  %s\n", locationRow(l)+query.BuildSuffix(l))
			}
			for _, note := range result.Notes {
				fmt.Fprintf(out, "note: %s\n", note)
			}
			return nil
		},
	}

	cmd.Flags().StringVarP(&path, "path", "p", "", "repo path (default: cwd)")
	cmd.Flags().BoolVarP(&jsonOut, "json", "j", false, "emit JSON output")
	cmd.Flags().BoolVar(&stdinFlag, "stdin", false, "read changed file paths from stdin, one per line (union'd with positional args)")
	cmd.Flags().IntVarP(&depth, "depth", "d", 0, "BFS depth (default 5, max 50)")
	cmd.Flags().StringVarP(&filter, "filter", "f", "", "glob to narrow affected test paths (filepath.Match syntax)")
	cmd.Flags().BoolVarP(&quiet, "quiet", "q", false, "emit only affected test file paths, one per line (no summary, no note, no worktree notice)")

	return cmd
}

// affectedStdinMaxLineBytes is the longest --stdin line accepted, in bytes
// (WR-06): a file path legitimately never needs to exceed this — 4096 is
// the common PATH_MAX — so a single pathological/malicious "line" far
// longer than any real path is treated as malformed input (an explicit
// error).
//
// This deliberately *lowers* the ceiling: bufio.Scanner's default is
// bufio.MaxScanTokenSize (64KB), 16x larger than any real path needs.
// Without an explicit cap, an oversized line would trip that far-off
// default and silently truncate every line after it.
const affectedStdinMaxLineBytes = 4096

// collectAffectedFiles assembles the file list from positional args plus,
// when stdinFlag is set, newline-delimited paths read from cmd.InOrStdin()
// via bufio.NewScanner — never hangs on a piped/closed/empty stream since
// Scan() returns false on EOF (T-08-05-03). Each stdin line is
// whitespace-trimmed (also strips a trailing \r from CRLF input) and blank
// lines are skipped. Positional args and stdin paths are unioned,
// deduplicated, and order-preserved; stdin lines are used purely as
// index-lookup keys (T-08-05-01) — never shell-exec'd or path-joined here.
//
// CR-01: the combined file count is capped at query.MaxAffectedFiles —
// checked as each stdin line is added — so a hostile or merely oversized
// input source (`yes | codegraph affected --stdin`, a compromised git
// hook, an attacker-influenced CI diff) cannot grow the seen/files sets
// (and, downstream, Engine.Affected's fileSet) without limit before the
// engine's own bounded BFS ever runs. This rejects outright with a clear
// error, matching validateMaxFiles/validateLimit's "reject absurd input,
// don't silently truncate" convention elsewhere in this package.
//
// WR-06: scanner.Buffer *lowers* the per-line token ceiling from
// bufio.Scanner's 64KB default to affectedStdinMaxLineBytes (well above
// any real path, well below unbounded), so an oversized line is reported
// rather than silently truncating the rest of the stream. A genuine
// bufio.ErrTooLong (which, unlike ordinary EOF, indicates malformed
// input) is surfaced as an explicit error instead of silently stopping
// the scan and dropping every line after it.
func collectAffectedFiles(cmd *cobra.Command, args []string, stdinFlag bool) ([]string, error) {
	seen := make(map[string]bool, len(args))
	files := make([]string, 0, len(args))

	add := func(f string) error {
		if f == "" || seen[f] {
			return nil
		}
		if err := query.ValidateAffectedFiles(len(files) + 1); err != nil {
			return fmt.Errorf("affected: %w", err)
		}
		seen[f] = true
		files = append(files, f)
		return nil
	}

	for _, a := range args {
		if err := add(a); err != nil {
			return nil, err
		}
	}

	if stdinFlag {
		scanner := bufio.NewScanner(cmd.InOrStdin())
		// Both arguments must agree: bufio.Scanner.Buffer's effective
		// ceiling is max(maxArg, cap(buf)), so a larger initial capacity
		// (e.g. the old 64*1024) silently defeats the intended cap — the
		// guard reads as present while never firing (CR-01).
		//
		// The ceiling is affectedStdinMaxLineBytes+1, not the constant
		// itself, because bufio.ScanLines must buffer the trailing \n to
		// find the line break even though it strips it from the returned
		// token. Budgeting only affectedStdinMaxLineBytes would reject a
		// line of exactly that length, making the limit off by one
		// against both this constant's name and the error message below.
		const stdinScanBufBytes = affectedStdinMaxLineBytes + 1
		scanner.Buffer(make([]byte, 0, stdinScanBufBytes), stdinScanBufBytes)
		for scanner.Scan() {
			if err := add(strings.TrimSpace(scanner.Text())); err != nil {
				return nil, err
			}
		}
		if err := scanner.Err(); err != nil {
			// WR-06: bufio.ErrTooLong specifically indicates a malformed
			// (pathologically long) line — surface it rather than
			// swallowing it. Other scanner errors (rare: genuine I/O
			// errors on the underlying reader, not "no more input") are
			// still deliberately swallowed — a git-hook pipeline should
			// degrade to "no files from stdin" rather than fail the
			// whole command; the empty-input path above still resolves
			// the same "no files provided" advisory.
			if errors.Is(err, bufio.ErrTooLong) {
				return nil, fmt.Errorf("affected: --stdin line exceeds maximum %d bytes: %w", affectedStdinMaxLineBytes, err)
			}
		}
	}

	return files, nil
}
