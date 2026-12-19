"""Unit suite for scripts/tracking_audit.py.

Every case feeds literal issues, board items, plans and change folders to the
audit's functions. Nothing here calls gh or GitHub; how those behave is not ours
to test.

`task check:ci-scripts` runs this file and asserts that unittest's executed
count equals the number of `def test_` methods defined here, so a skipped or
undiscovered case cannot pass (rule 84d1gfpywd).
"""

from __future__ import annotations

import tempfile
import unittest
from pathlib import Path

import tracking_audit as audit
from tracking_audit import Change, Issue, Item, Plan

PARKED = Item("Parked", "Low")
ACTIVE = Item("In progress", "High")


def issue(n, *labels, is_open=True, milestone=None):
    return Issue(n, is_open, frozenset(labels or ("bug",)), milestone)


def page(*nodes):
    return {"pageInfo": {"hasNextPage": False}, "nodes": list(nodes)}


def plans_answer():
    blocked = {"number": 1, "blockedBy": page({"state": "OPEN"}, {"state": "CLOSED"})}
    free = {"number": 2, "blockedBy": page({"state": "CLOSED"})}
    plan = {"number": 10, "milestone": {"title": "M1"}, "subIssues": page(blocked, free)}
    return {"data": {"repository": {"issues": page(plan)}}}


class Board(unittest.TestCase):
    def test_an_issue_that_agrees_with_the_board_is_no_gap(self):
        issues = [issue(1), issue(2, is_open=False)]
        self.assertEqual(audit.board_gaps(issues, {1: PARKED, 2: Item("Done")}), [])

    def test_only_an_open_issue_must_be_on_the_board(self):
        issues = [issue(1), issue(2, is_open=False)]
        self.assertEqual(audit.board_gaps(issues, {}), ["not-on-board #1"])

    def test_a_status_that_disagrees_with_the_issue_state(self):
        issues = [issue(1), issue(2, is_open=False), issue(3)]
        board = {1: Item("Done"), 2: PARKED, 3: Item()}
        self.assertEqual(
            audit.board_gaps(issues, board),
            ["open-but-done #1", "closed-not-done #2 (Parked)", "no-status #3"],
        )


class Triage(unittest.TestCase):
    def test_the_triage_label_is_no_type_label(self):
        gaps = audit.triage_gaps([issue(1, "needs-triage", "area:ci")], {1: Item("Parked")})
        self.assertEqual(gaps, ["no-type-label #1"])

    def test_an_untriaged_issue_needs_no_priority_but_must_stay_parked(self):
        issues = [issue(1, "bug", "needs-triage"), issue(2, "bug", "needs-triage")]
        board = {1: Item("Parked"), 2: Item("Next")}
        self.assertEqual(audit.triage_gaps(issues, board), ["untriaged-scheduled #2 (Next)"])

    def test_a_triaged_issue_needs_a_priority(self):
        issues = [issue(1), issue(2, "kind:plan"), issue(3, is_open=False)]
        board = {1: Item("Parked"), 2: Item("Parked"), 3: Item("Done")}
        self.assertEqual(audit.triage_gaps(issues, board), ["no-priority #1"])


class Plans(unittest.TestCase):
    def test_a_milestone_whose_issues_are_all_in_its_plan_is_no_gap(self):
        issues = [issue(1, milestone="M"), issue(9, "kind:plan", milestone="M")]
        self.assertEqual(audit.plan_gaps(issues, {1: ACTIVE}, [Plan(9, "M", {1: False})]), [])

    def test_an_open_issue_of_the_milestone_outside_the_plan(self):
        issues = [issue(1, milestone="M"), issue(2, milestone="M", is_open=False)]
        self.assertEqual(
            audit.plan_gaps(issues, {}, [Plan(9, "M", {})]), ["not-in-plan M: #1 (plan #9)"]
        )

    def test_a_milestone_has_exactly_one_plan(self):
        issues = [issue(1, milestone="A"), issue(2, milestone="B")]
        plans = [Plan(8, "B", {2: False}), Plan(9, "B", {2: False}), Plan(10, None)]
        self.assertEqual(
            audit.plan_gaps(issues, {}, plans),
            ["plan-no-milestone #10", "milestone-no-plan A: #1", "duplicate-plan B: #8 #9"],
        )

    def test_only_blocked_work_that_started_is_a_gap(self):
        plan = Plan(9, "M", {1: True, 2: True, 3: False})
        self.assertEqual(
            audit.plan_gaps([], {1: ACTIVE, 2: PARKED, 3: ACTIVE}, [plan]),
            ["blocked-in-progress #1 (In progress, an open issue blocks it)"],
        )


class Changes(unittest.TestCase):
    def test_a_merged_proposal_can_wait_while_its_issue_is_parked(self):
        self.assertEqual(
            audit.change_gaps([Change("c", False, issues=(1,))], [issue(1)], {1: PARKED}), []
        )

    def test_a_started_change_needs_an_active_issue(self):
        change = Change("c", False, issues=(1, 2), started=True)
        issues = [issue(1), issue(2)]
        self.assertEqual(
            audit.change_gaps([change], issues, {1: PARKED, 2: PARKED}),
            ["change-started-not-active c #1 #2"],
        )
        self.assertEqual(audit.change_gaps([change], issues, {1: PARKED, 2: ACTIVE}), [])

    def test_the_issue_state_must_fit_the_folder(self):
        issues = [issue(1, is_open=False), issue(2)]
        changes = [Change("a", False, issues=(1,)), Change("b", True, issues=(1, 2))]
        self.assertEqual(
            audit.change_gaps(changes, issues, {}),
            ["change-issue-closed a #1", "archived-issue-open b #2"],
        )

    def test_a_change_that_names_no_known_issue(self):
        changes = [
            Change("a", False, has_proposal=False),
            Change("b", True),
            Change("c", True, issues=(7,)),
        ]
        self.assertEqual(
            audit.change_gaps(changes, [issue(1)], {}),
            ["change-no-proposal a", "change-no-issue b", "change-unknown-issue c #7"],
        )

    def test_an_active_change_with_only_unknown_issues_is_one_gap(self):
        changes = [Change("a", False, issues=(7,)), Change("b", False, issues=(1, 7))]
        self.assertEqual(
            audit.change_gaps(changes, [issue(1, is_open=False)], {}),
            ["change-unknown-issue a #7", "change-unknown-issue b #7"],
        )


class Reading(unittest.TestCase):
    def test_every_issue_of_the_issue_line_and_no_other(self):
        text = "# Proposal\n\nIssue: #221, #75, #235\n\n## Why\n\nSee #9.\n"
        self.assertEqual(audit.issue_numbers(text), (221, 75, 235))
        self.assertEqual(audit.issue_numbers("# Proposal\n\nSee #9.\n"), ())

    def test_the_change_folders_of_a_tree(self):
        with tempfile.TemporaryDirectory() as tmp:
            changes = Path(tmp) / "openspec" / "changes"
            for name, files in {
                "waiting": {"proposal.md": "# P\nIssue: #1\n", "tasks.md": "- [ ] 1.1 a\n"},
                "started": {"proposal.md": "# P\nIssue: #2\n", "tasks.md": "- [x] 1.1 a\n"},
                "archive/old": {"proposal.md": "# P\nIssue: #3\n"},
            }.items():
                (changes / name).mkdir(parents=True)
                for file, text in files.items():
                    (changes / name / file).write_text(text, encoding="utf-8")
            self.assertEqual(
                audit.read_changes(Path(tmp)),
                [
                    Change("started", False, issues=(2,), started=True),
                    Change("waiting", False, issues=(1,)),
                    Change("old", True, issues=(3,)),
                ],
            )

    def test_an_empty_or_cut_answer_is_an_error(self):
        for rows in ([], [{}] * audit.LIMIT):
            with self.subTest(len(rows)), self.assertRaises(audit.AuditError):
                audit.complete("issues", rows)

    def test_the_dependency_dashboard_is_no_issue_of_the_audit(self):
        def row(n, *labels):
            return {"number": n, "state": "OPEN", "milestone": None,
                    "labels": [{"name": name} for name in labels]}

        rows = [row(1, "bug"), row(2, "dependency-dashboard", "needs-triage")]
        self.assertEqual(audit.parse_issues(rows), [issue(1)])

    def test_the_plans_of_a_whole_answer(self):
        self.assertEqual(
            audit.parse_plans(plans_answer()),
            [Plan(10, "M1", {1: True, 2: False})],
        )

    def test_a_failed_or_cut_plans_answer_is_an_error(self):
        failed = {"data": None, "errors": [{"message": "rate limited"}]}
        cut_plans = plans_answer()
        cut_plans["data"]["repository"]["issues"]["pageInfo"]["hasNextPage"] = True
        cut_subs = plans_answer()
        cut_subs["data"]["repository"]["issues"]["nodes"][0]["subIssues"]["pageInfo"][
            "hasNextPage"
        ] = True
        for name, data in {"failed": failed, "plans": cut_plans, "subs": cut_subs}.items():
            with self.subTest(name), self.assertRaises(audit.AuditError):
                audit.parse_plans(data)

    def test_the_board_holds_only_issues_of_this_repository(self):
        rows = [
            {"content": {"type": "Issue", "number": 1, "repository": audit.REPO}, "status": "Next"},
            {"content": {"type": "PullRequest", "number": 2, "repository": audit.REPO}},
            {"content": {"type": "Issue", "number": 3, "repository": "o/other"}},
        ]
        self.assertEqual(audit.parse_board(rows), {1: Item("Next", None)})


if __name__ == "__main__":
    unittest.main()
