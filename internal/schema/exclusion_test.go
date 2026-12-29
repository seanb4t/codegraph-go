package schema

import "testing"

// TestIsDirectoryExclusionCoversTheClosedEnum iterates every value of the
// ExclusionReason descriptor (asserting the closed set's size, so a future
// added value forces this test to be revisited rather than silently
// passing with an incomplete switch) and expects IsDirectoryExclusion true
// for exactly {DIR_VENDOR, DIR_DOTPREFIX, DIR_GITIGNORED} and false for every other
// defined value, including UNSPECIFIED.
func TestIsDirectoryExclusionCoversTheClosedEnum(t *testing.T) {
	desc := ExclusionReason(0).Descriptor().Values()
	if got := desc.Len(); got != 9 {
		t.Fatalf("ExclusionReason has %d values, want 9 — this test's exhaustive switch must be revisited if the enum grows", got)
	}

	wantDirectory := map[ExclusionReason]bool{
		ExclusionReason_EXCLUSION_REASON_UNSPECIFIED:           false,
		ExclusionReason_EXCLUSION_REASON_DIR_VENDOR:            true,
		ExclusionReason_EXCLUSION_REASON_DIR_DOTPREFIX:         true,
		ExclusionReason_EXCLUSION_REASON_UNSUPPORTED_EXTENSION: false,
		ExclusionReason_EXCLUSION_REASON_BUILD_TAG:             false,
		ExclusionReason_EXCLUSION_REASON_SIZE_LIMIT:            false,
		ExclusionReason_EXCLUSION_REASON_DIR_GITIGNORED:        true,
		ExclusionReason_EXCLUSION_REASON_GITIGNORED:            false,
		ExclusionReason_EXCLUSION_REASON_IGNORED_NAME:          false,
	}
	if len(wantDirectory) != 9 {
		t.Fatalf("test fixture wantDirectory has %d entries, want 9 — this guard would be vacuous over the missing values", len(wantDirectory))
	}

	inspected := 0
	for i := 0; i < desc.Len(); i++ {
		num := ExclusionReason(desc.Get(i).Number())
		want, ok := wantDirectory[num]
		if !ok {
			t.Fatalf("ExclusionReason value %v (%d) is not covered by this test's fixture", desc.Get(i).Name(), num)
		}
		if got := IsDirectoryExclusion(num); got != want {
			t.Errorf("IsDirectoryExclusion(%v) = %v, want %v", desc.Get(i).Name(), got, want)
		}
		inspected++
	}
	if inspected != 9 {
		t.Fatalf("inspected %d enum values, want 9 — this guard is vacuous otherwise", inspected)
	}
}

// TestExclusionReasonsAreClassified gives the class and the name of each
// value of the enum. A new value fails here until someone adds it to the
// table, and so decides whether it stands for a source file.
func TestExclusionReasonsAreClassified(t *testing.T) {
	type class struct {
		name   string
		source bool
	}
	want := map[ExclusionReason]class{
		ExclusionReason_EXCLUSION_REASON_UNSPECIFIED:           {"unspecified", false},
		ExclusionReason_EXCLUSION_REASON_DIR_VENDOR:            {"dir-vendor", false},
		ExclusionReason_EXCLUSION_REASON_DIR_DOTPREFIX:         {"dir-dotprefix", false},
		ExclusionReason_EXCLUSION_REASON_UNSUPPORTED_EXTENSION: {"unsupported-extension", false},
		ExclusionReason_EXCLUSION_REASON_BUILD_TAG:             {"build-tag", true},
		ExclusionReason_EXCLUSION_REASON_SIZE_LIMIT:            {"size-limit", true},
		ExclusionReason_EXCLUSION_REASON_DIR_GITIGNORED:        {"dir-gitignored", false},
		ExclusionReason_EXCLUSION_REASON_GITIGNORED:            {"gitignored", false},
		ExclusionReason_EXCLUSION_REASON_IGNORED_NAME:          {"ignored-name", true},
	}
	values := ExclusionReason(0).Descriptor().Values()
	if values.Len() != len(want) {
		t.Errorf("the enum has %d values and the table %d", values.Len(), len(want))
	}
	for i := range values.Len() {
		r := ExclusionReason(values.Get(i).Number())
		c, ok := want[r]
		if !ok {
			t.Errorf("%v is not in the table: decide whether it stands for a source file", r)
			continue
		}
		if got := (class{ExclusionName(r), IsSourceExclusion(r)}); got != c {
			t.Errorf("%v is %+v, want %+v", r, got, c)
		}
	}
	if newer := ExclusionReason(values.Len()); IsSourceExclusion(newer) {
		t.Errorf("the unknown reason %v stands for a source file", newer)
	}
}
