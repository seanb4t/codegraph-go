#!/usr/bin/env -S uv run --script
# /// script
# requires-python = ">=3.12"
# dependencies = []
# ///
"""Read-only audit of the backlog of codegraph-go.

It compares the GitHub Project board, the issues, the milestone plans and the
OpenSpec change folders, and prints one line for each gap. It changes nothing.
CONTRIBUTING.md ("The backlog board") states the rules, and the tracking-audit
skill states the repair for each gap. A gap names an issue by its number only:
anyone can write an issue title, and an agent acts on this output.

An issue with the dependency-dashboard label is no work item, so the audit
skips it. Renovate puts that label on its Dependency Dashboard issue.

Exit status: 0 no gaps, 1 at least one gap, 2 the audit could not read its
input. An empty or truncated answer from GitHub is status 2, never "no gaps".
"""

from __future__ import annotations

import json
import re
import subprocess
import sys
from collections import defaultdict
from dataclasses import dataclass, field
from pathlib import Path

OWNER = "seanb4t"
PROJECT = "4"
REPO = "seanb4t/codegraph-go"
LIMIT = 1000

ACTIVE = {"In progress", "In review"}
PLAN = "kind:plan"
TRIAGE = "needs-triage"
DASHBOARD = "dependency-dashboard"
TYPE_LABELS = {"bug", "feature", "enhancement", "chore", "documentation", PLAN}

ISSUE_LINE = re.compile(r"^Issue:(.*)$", re.MULTILINE)
ISSUE_REF = re.compile(r"#(\d+)")
TASK_DONE = re.compile(r"^\s*- \[[xX]\]", re.MULTILINE)

PLANS = """
query($owner: String!, $name: String!) {
  repository(owner: $owner, name: $name) {
    issues(first: 50, states: OPEN, labels: ["kind:plan"]) {
      pageInfo { hasNextPage }
      nodes {
        number
        milestone { title }
        subIssues(first: 100) {
          pageInfo { hasNextPage }
          nodes {
            number
            blockedBy(first: 50) { pageInfo { hasNextPage } nodes { state } }
          }
        }
      }
    }
  }
}
"""


class AuditError(Exception):
    """The audit could not read complete input."""


@dataclass(frozen=True)
class Issue:
    number: int
    is_open: bool
    labels: frozenset[str] = frozenset()
    milestone: str | None = None


@dataclass(frozen=True)
class Item:
    """The board fields of one issue."""

    status: str | None = None
    priority: str | None = None


@dataclass(frozen=True)
class Plan:
    number: int
    milestone: str | None
    # Each sub-issue number, with whether an open issue blocks it.
    subs: dict[int, bool] = field(default_factory=dict)


@dataclass(frozen=True)
class Change:
    """One folder of openspec/changes/. `issues` is empty with no `Issue:` line."""

    name: str
    archived: bool
    has_proposal: bool = True
    issues: tuple[int, ...] = ()
    started: bool = False


def refs(numbers) -> str:
    return " ".join(f"#{n}" for n in sorted(numbers))


def board_gaps(issues: list[Issue], board: dict[int, Item]) -> list[str]:
    gaps = []
    for issue in issues:
        item, name = board.get(issue.number), f"#{issue.number}"
        if item is None:
            if issue.is_open:
                gaps.append(f"not-on-board {name}")
        elif item.status is None:
            gaps.append(f"no-status {name}")
        elif not issue.is_open and item.status != "Done":
            gaps.append(f"closed-not-done {name} ({item.status})")
        elif issue.is_open and item.status == "Done":
            gaps.append(f"open-but-done {name}")
    return gaps


def triage_gaps(issues: list[Issue], board: dict[int, Item]) -> list[str]:
    gaps = []
    for issue in issues:
        if not issue.is_open:
            continue
        item, name = board.get(issue.number, Item()), f"#{issue.number}"
        if not issue.labels & TYPE_LABELS:
            gaps.append(f"no-type-label {name}")
        if TRIAGE in issue.labels:
            if item.status in ACTIVE | {"Next"}:
                gaps.append(f"untriaged-scheduled {name} ({item.status})")
        elif PLAN not in issue.labels and issue.number in board and item.priority is None:
            gaps.append(f"no-priority {name}")
    return gaps


def plan_gaps(issues: list[Issue], board: dict[int, Item], plans: list[Plan]) -> list[str]:
    gaps = []
    by_milestone: dict[str, list[Plan]] = defaultdict(list)
    for plan in plans:
        if plan.milestone is None:
            gaps.append(f"plan-no-milestone #{plan.number}")
        else:
            by_milestone[plan.milestone].append(plan)
        for number, blocked in plan.subs.items():
            status = board.get(number, Item()).status
            if blocked and status in ACTIVE:
                gaps.append(f"blocked-in-progress #{number} ({status}, an open issue blocks it)")

    members: dict[str, list[int]] = defaultdict(list)
    for issue in issues:
        if issue.is_open and issue.milestone and PLAN not in issue.labels:
            members[issue.milestone].append(issue.number)

    for milestone in sorted(by_milestone.keys() | members.keys()):
        found = by_milestone.get(milestone, [])
        if len(found) > 1:
            gaps.append(f"duplicate-plan {milestone}: {refs(p.number for p in found)}")
        elif not found:
            gaps.append(f"milestone-no-plan {milestone}: {refs(members[milestone])}")
        elif missing := [n for n in members[milestone] if n not in found[0].subs]:
            gaps.append(f"not-in-plan {milestone}: {refs(missing)} (plan #{found[0].number})")
    return gaps


def change_gaps(changes: list[Change], issues: list[Issue], board: dict[int, Item]) -> list[str]:
    gaps = []
    is_open = {issue.number: issue.is_open for issue in issues}
    for change in changes:
        if not change.has_proposal:
            gaps.append(f"change-no-proposal {change.name}")
            continue
        if not change.issues:
            gaps.append(f"change-no-issue {change.name}")
            continue
        if unknown := [n for n in change.issues if n not in is_open]:
            gaps.append(f"change-unknown-issue {change.name} {refs(unknown)}")
        still_open = [n for n in change.issues if is_open.get(n)]
        if change.archived:
            if still_open:
                gaps.append(f"archived-issue-open {change.name} {refs(still_open)}")
        elif not still_open:
            if not unknown:
                gaps.append(f"change-issue-closed {change.name} {refs(change.issues)}")
        elif change.started and not any(
            board.get(n, Item()).status in ACTIVE for n in still_open
        ):
            gaps.append(f"change-started-not-active {change.name} {refs(still_open)}")
    return gaps


def issue_numbers(proposal: str) -> tuple[int, ...]:
    """Every issue on the `Issue:` line of a proposal, in order."""
    line = ISSUE_LINE.search(proposal)
    return tuple(int(n) for n in ISSUE_REF.findall(line[1])) if line else ()


def read_change(folder: Path, archived: bool) -> Change:
    proposal, tasks = folder / "proposal.md", folder / "tasks.md"
    if not proposal.is_file():
        return Change(folder.name, archived, has_proposal=False)
    return Change(
        folder.name,
        archived,
        issues=issue_numbers(proposal.read_text(encoding="utf-8")),
        started=tasks.is_file() and bool(TASK_DONE.search(tasks.read_text(encoding="utf-8"))),
    )


def read_changes(root: Path) -> list[Change]:
    changes = root / "openspec" / "changes"
    if not changes.is_dir():
        raise AuditError(f"{changes} is not a directory")
    archive = changes / "archive"
    active = sorted(p for p in changes.iterdir() if p.is_dir() and p != archive)
    archived = sorted(p for p in archive.iterdir() if p.is_dir()) if archive.is_dir() else []
    return [read_change(p, False) for p in active] + [read_change(p, True) for p in archived]


def complete(name: str, rows: list) -> list:
    """The rows, when GitHub returned some and the limit did not cut them."""
    if not rows:
        raise AuditError(f"GitHub returned no {name}")
    if len(rows) >= LIMIT:
        raise AuditError(f"GitHub returned {len(rows)} {name}, the limit, so some can be missing")
    return rows


def parse_issues(rows: list[dict]) -> list[Issue]:
    return [
        Issue(
            row["number"],
            row["state"] == "OPEN",
            frozenset(label["name"] for label in row["labels"]),
            (row["milestone"] or {}).get("title"),
        )
        for row in complete("issues", rows)
        if DASHBOARD not in {label["name"] for label in row["labels"]}
    ]


def parse_board(rows: list[dict]) -> dict[int, Item]:
    return {
        row["content"]["number"]: Item(row.get("status"), row.get("priority"))
        for row in complete("board items", rows)
        if row["content"].get("type") == "Issue" and row["content"].get("repository") == REPO
    }


def whole(name: str, connection: dict) -> list[dict]:
    """The nodes of a GraphQL connection, when it holds no further page."""
    if connection["pageInfo"]["hasNextPage"]:
        raise AuditError(f"GitHub cut the {name} at one page, so some can be missing")
    return connection["nodes"]


def parse_plans(data: dict) -> list[Plan]:
    repository = (data.get("data") or {}).get("repository")
    if data.get("errors") or repository is None:
        raise AuditError(f"GitHub did not answer the plans query: {data.get('errors')}")
    return [
        Plan(
            node["number"],
            (node["milestone"] or {}).get("title"),
            {
                sub["number"]: any(
                    b["state"] == "OPEN" for b in whole("blockers", sub["blockedBy"])
                )
                for sub in whole("sub-issues", node["subIssues"])
            },
        )
        for node in whole("plans", repository["issues"])
    ]


def gh(*args: str):
    out = subprocess.run(["gh", *args], check=True, stdout=subprocess.PIPE, text=True)
    return json.loads(out.stdout)


def main() -> int:
    root = Path(__file__).resolve().parent.parent
    owner, name = REPO.split("/")
    try:
        changes = read_changes(root)
        issues = parse_issues(
            gh("issue", "list", "-R", REPO, "--state", "all", "--limit", str(LIMIT),
               "--json", "number,state,labels,milestone")
        )
        board = parse_board(
            gh("project", "item-list", PROJECT, "--owner", OWNER, "--limit", str(LIMIT),
               "--format", "json")["items"]
        )
        plans = parse_plans(
            gh("api", "graphql", "-f", f"query={PLANS}", "-F", f"owner={owner}", "-F", f"name={name}")
        )
    except (AuditError, OSError, subprocess.CalledProcessError, json.JSONDecodeError,
            KeyError, TypeError) as err:
        print(f"tracking-audit: {err}", file=sys.stderr)
        return 2

    gaps = (
        board_gaps(issues, board)
        + triage_gaps(issues, board)
        + plan_gaps(issues, board, plans)
        + change_gaps(changes, issues, board)
    )
    waiting = [i.number for i in issues if i.is_open and TRIAGE in i.labels]
    print(
        f"read {len(issues)} issues, {len(board)} board items, {len(plans)} plans "
        f"and {len(changes)} changes"
    )
    print(f"{len(waiting)} issues wait for triage" + (f": {refs(waiting)}" if waiting else ""))
    print("\n".join(gaps) if gaps else "no gaps")
    return 1 if gaps else 0


if __name__ == "__main__":
    sys.exit(main())
