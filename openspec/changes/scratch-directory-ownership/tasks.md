# Tasks

## 1. Ownership by place (#385)

- [x] 1.1 Give `scratchdir.Sweep` the argument `Parent` (`SharedParent` is the zero value). In a `PrivateParent` it removes the leftovers of stopped processes. In a `SharedParent` it removes nothing and returns an error that names each directory with the exact name shape that no process holds. Tests: `TestSweepInAPrivateParent`, `TestSweepInASharedParent`, `TestSweepTreatsTheZeroScopeAsShared`, `TestSweepNamesNothingThatAProcessHolds`.
- [x] 1.2 Add `indexer.scratchParent`, and put its result and the error of `Sweep` in the full index (`Stats.SweepErr`). Tests: `TestScratchParent` (plain, `.codegraph` linked to a directory of the repository, to the root, to a directory of sources, a store link, a store outside, no `.codegraph`), `TestIndexNamesAndKeepsTheDirectoriesBesideALinkedStore`, `TestIndexKeepsADirectoryBesideAStoreThroughAnIndexLink`, `TestIndexRemovesALeftoverInARealIndexDirectory`, `TestIndexReportsALeftoverThatItCannotRemove`.
- [x] 1.3 Make the index filter skip an entry beside the store by the exact name shape, with no file read. Tests: `TestFilterSkipsThePartsOfTheIndex`, `TestDiscoverAllIndexesADirectoryThatOnlyStartsLikeScratch`, `TestOpenSkipsTheIndexBehindAStoreLink`, `TestBatchPathsSkipsTheIndexBehindALink`.
- [x] 1.4 Delete through an `os.Root`, check the identity of the directory and its lock file, and use `rmdir` for the directory. Tests: `TestRemoveRefusesALinkAtThePath`, `TestRemoveRefusesAnotherDirectoryWithTheSameLock`, `TestRemoveRefusesADirectoryWhoseLockIsAnotherFile`, `TestRemoveNamedLeavesALinkThatReplacedTheDirectory`, `TestRemoveReportsADirectoryThatStays`.

## 2. One warning path

- [x] 2.1 Print `SweepErr`, `AfterReplaceErr` and `PriorGenerationErr` from one helper in `index`, `init`, `sync` and the startup sync of `serve`, and log all three in the daemon. Give `wtindex.Build` the fields `SweepErr` and `AfterReplaceErr`, join the removal errors of its seed directory, and print them in `serve`. Print one line for each directory that a joined error names, and print the clean-up error of a full index that failed. Tests: `TestWarnFullIndexPrintsEachProblemWithItsOwnWording` (two directories, two lines), `TestInitWarnsOfWhatAFullIndexLeft`, `TestInitWarnsOfWhatAFailedFullIndexLeft`, `TestServeWatchStartWarnsAfterAPendingWorktreeBuild`, `TestSyncWarnsOfADirectoryItLeavesBesideALinkedStore`, `TestIndexWarnsOfADirectoryItLeavesBesideALinkedStore`, `TestServeReconcileWarnsOfADirectoryItLeavesBesideALinkedStore`, `TestServePrepareIndexWarnsOfAnOldSeedDirectory`, `TestFlushLogsTheWarningsOfASyncThatRanAFullIndex`, `TestFinishKeepsTheWarningsOfItsIndex`, `TestPlaceReportsASeedDirectoryThatStays`.

## 3. Changelog

- [x] 3.1 Add the fragment with `task changie -- new --interactive=false -k Fixes -b "<one sentence>"`.
