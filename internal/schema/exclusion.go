package schema

import "strings"

// IsDirectoryExclusion reports whether r represents a directory-level
// exclusion record (D-02) — a pruned subtree represented by ONE record,
// never phantom per-file rows — as opposed to a file-level exclusion
// (unsupported extension, build tag, size limit, an ignored file or name). This is the ONE
// definition of "directory-level record" that both the indexer (writing
// records) and the query engine (computing the discovered-count
// denominator, D-01/research Pitfall 1) import, so the two can never
// disagree on which reasons count as directory-level.
func IsDirectoryExclusion(r ExclusionReason) bool {
	switch r {
	case ExclusionReason_EXCLUSION_REASON_DIR_VENDOR, ExclusionReason_EXCLUSION_REASON_DIR_DOTPREFIX,
		ExclusionReason_EXCLUSION_REASON_DIR_GITIGNORED:
		return true
	default:
		return false
	}
}

// IsSourceExclusion reports whether r stands for a file of a supported
// language that no ignore rule excludes. The walk records the
// name and the size only for a file with the extension of a language, after
// the ignore rules, so these reasons always do. Only a store of an older codegraph holds the build tag.
func IsSourceExclusion(r ExclusionReason) bool {
	switch r {
	case ExclusionReason_EXCLUSION_REASON_BUILD_TAG,
		ExclusionReason_EXCLUSION_REASON_SIZE_LIMIT,
		ExclusionReason_EXCLUSION_REASON_IGNORED_NAME:
		return true
	case ExclusionReason_EXCLUSION_REASON_UNSPECIFIED,
		ExclusionReason_EXCLUSION_REASON_DIR_VENDOR,
		ExclusionReason_EXCLUSION_REASON_DIR_DOTPREFIX,
		ExclusionReason_EXCLUSION_REASON_DIR_GITIGNORED,
		ExclusionReason_EXCLUSION_REASON_UNSUPPORTED_EXTENSION,
		ExclusionReason_EXCLUSION_REASON_GITIGNORED:
		return false
	default: // a reason that only a newer codegraph records
		return false
	}
}

// ExclusionName gives the name of r in the output of a command, such as
// build-tag.
func ExclusionName(r ExclusionReason) string {
	name := strings.TrimPrefix(r.String(), "EXCLUSION_REASON_")
	return strings.ReplaceAll(strings.ToLower(name), "_", "-")
}
