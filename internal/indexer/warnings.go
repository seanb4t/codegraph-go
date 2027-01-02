package indexer

import (
	"errors"
	"fmt"
	"strings"
)

// WarningLines returns the text of the warnings of a full index that met
// problems and went on, one line for each directory or error that its
// errors join. storeDir names the store of the run. The lines are raw: a
// caller that prints them to a terminal sanitizes them, and a caller that
// logs them quotes them.
//
// When failed is true, the run did not put an index in place, so only the
// clean-up errors of its scratch directories are reported. The other errors
// describe an index that is in place.
func (s Stats) WarningLines(storeDir string, failed bool) []string {
	var lines []string
	if !failed {
		for _, e := range Leaves(s.PriorGenerationErr) {
			// A store that is corrupt or cannot be read: the run could not
			// read its prior coverage generation, so it started again from
			// 0. `--force` is the sanctioned way to repair exactly this case.
			lines = append(lines, fmt.Sprintf("could not read prior coverage generation from %s (%s); rebuilding with floor 0", storeDir, e))
		}
	}
	for _, e := range Leaves(s.SweepErr) {
		lines = append(lines, e.Error())
	}
	if !failed {
		for _, e := range Leaves(s.AfterReplaceErr) {
			lines = append(lines, fmt.Sprintf("the new index is in place at %s, but a later step failed: %s", storeDir, e))
		}
	}
	return lines
}

// FullIndexLine returns the line which says that a sync ran a full index
// because it had to reparse too many files, and the empty string for each
// other run. It is no warning, so WarningLines does not hold it.
func (s Stats) FullIndexLine() string {
	if s.TooLargeForSync == nil {
		return ""
	}
	return fmt.Sprintf("sync: %d of %d files to reparse, so a full index ran", s.TooLargeForSync.Reparse, s.TooLargeForSync.Total)
}

// JoinWarnings returns s with the warning errors of o joined to its own.
// The counts of s stay. A caller that collects the warnings of several
// steps, such as the index of a worktree, keeps them in one Stats, so that
// WarningLines prints every warning field.
func (s Stats) JoinWarnings(o Stats) Stats {
	s.PriorGenerationErr = errors.Join(s.PriorGenerationErr, o.PriorGenerationErr)
	s.SweepErr = errors.Join(s.SweepErr, o.SweepErr)
	s.AfterReplaceErr = errors.Join(s.AfterReplaceErr, o.AfterReplaceErr)
	return s
}

// Leaves returns the errors that err joins with errors.Join, flattened, or
// err itself when it joins nothing. It returns nothing for a nil error. A
// printer uses it to give each error a line of its own, because the display
// sanitizer escapes the newline that a joined error holds.
func Leaves(err error) []error {
	if err == nil {
		return nil
	}
	wrapper, ok := err.(interface{ Unwrap() []error })
	if !ok || !isJoin(err, wrapper.Unwrap()) {
		return []error{err}
	}
	var out []error
	for _, e := range wrapper.Unwrap() {
		out = append(out, Leaves(e)...)
	}
	return out
}

// isJoin reports whether err, which wraps children, is an errors.Join: its
// text is the texts of the children, one on each line. An error that wraps
// several errors with fmt.Errorf prints them in one sentence and is not a
// join. The test never splits a text at a newline, so a newline inside an
// error text cannot make a line of its own.
func isJoin(err error, children []error) bool {
	texts := make([]string, len(children))
	for i, c := range children {
		if c == nil {
			return false
		}
		texts[i] = c.Error()
	}
	return err.Error() == strings.Join(texts, "\n")
}
