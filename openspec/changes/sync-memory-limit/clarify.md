# Clarify

The ask is the `goal` of `.openspec.yaml`, in the requester's words.

## Questions

### Q1: How does the speed gate for the collector target run?

The regression mode of `tools/bench/runner` refuses to compare a Mac with the committed baseline, which comes from `ubuntu-latest`. Two runs of the same commit on `ubuntu-latest` differ by about 21 % (`tools/bench/BASELINE.md`), and the gate allows 10 %. The mode measures a full index of 120,000 small files and no sync.

**Answer:** The Mac decides, and Linux is reported. On a quiet Mac, the regression mode first records a private baseline of the base commit, and then compares the branch with it under the normal limit of 10 %. The `ubuntu-latest` job also runs one time on the branch, and its speed and memory go into the pull request as information only.

### Q2: What happens if the gate fails?

The handoff said that the target goes out. `explore.md` (C2, A5, R1) says that the work stops with a report.

**Answer:** The target goes out, and the work goes on. The implementation removes the collector target and its requirement from the change, records the numbers in the pull request, and goes on with the rule for large syncs. This answer replaces the words "the work stops with a report" in `explore.md`.

### Q3: Where does the line that a sync became a full index appear?

The text is `sync: 3000 of 4761 files to reparse, so a full index ran`.

**Answer:** It appears on stderr of `codegraph sync` and of the startup sync of `serve`, and in the log of the daemon and of the watcher. `codegraph sync --quiet` does not print it, because `--quiet` hides the summary too. The line appears after a run that succeeded.

### Q4: Does the collector target stay, when the Mac is never quiet enough for the gate?

The Mac of the operator has a load of about 9 in normal use, and the gate of Q1 needs a load below 2. The collector target is a second saving of memory and no part of the fix for a large sync. In the prototype, the rule alone took the sync of 4,369 files from 2,009 MB to 698 MB, and the target took it to 442 MB.

**Answer:** The target goes out of the change, on 2027-01-02. The gate does not run. The change keeps the rule for large syncs and the line about the full index. This answer replaces Q1 and Q2, the two sentences of the goal about the collector target, and the rows K4, A5, C2, R1 and R2 of `explore.md`. A sync below the limits keeps the memory of today.
