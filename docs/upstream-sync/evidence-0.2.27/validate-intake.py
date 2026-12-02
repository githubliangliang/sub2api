#!/usr/bin/env python3
"""Validate provenance, proposal state, links, and exact initial-worktree protection for v0.2.27 intake."""
import collections
import csv
import gzip
import hashlib
import json
from pathlib import Path
import re
import subprocess
import urllib.parse

OUT = Path(__file__).resolve().parent
ROOT = OUT.parents[2]
INITIAL = json.loads((OUT / "initial-facts.json").read_text())
BASE = json.loads((OUT / "baseline.json").read_text())


def git(*args):
    return subprocess.check_output(["rtk", "proxy", "git", *args], cwd=ROOT).decode().strip()


def digest(path: Path) -> str:
    return hashlib.sha256(path.read_bytes()).hexdigest()


# 1. HEAD, real index, tags, refs unchanged
assert git("rev-parse", "HEAD") == INITIAL["fork_head"]
assert git("write-tree") == INITIAL["real_index_tree"]
assert digest(ROOT / ".git/index") == INITIAL["index_sha256"]
assert git("rev-parse", "v1.1.29") == BASE["tag_objects"]["v1.1.29"]
for name, expected in BASE["refs"].items():
    assert git("rev-parse", name + "^{commit}") == expected, name

# 2. All initial tracked files unchanged except AGENTS.md and docs/upstream-sync/README.md
protected = json.loads(gzip.decompress((OUT / "protected-initial-hashes.json.gz").read_bytes()))
allowed_changes = {"AGENTS.md", "docs/upstream-sync/README.md"}
changed = []
for name, expected in protected.items():
    path = ROOT / name
    actual = digest(path) if path.is_file() else None
    if actual != expected:
        assert name in allowed_changes, f"Unexpectedly modified tracked file: {name}"
        changed.append(name)
assert set(changed) == allowed_changes, changed

# 3. Complete non-merge & candidate coverage + exact patch SHA256
candidates = list(csv.DictReader((OUT / "candidates.tsv").open(), delimiter="\t"))
files = list(csv.DictReader((OUT / "files.tsv").open(), delimiter="\t"))
assert len(candidates) == 34 and len({r["candidate"] for r in candidates}) == 34
assert sum(r["kind"] == "PR" for r in candidates) == 31
assert sum(r["kind"] == "direct" for r in candidates) == 3

covered = set()
for row in candidates:
    members = set(git("rev-list", "--no-merges", row["parent1"] + ".." + row["sha"]).splitlines())
    assert not (members & covered), row["candidate"]
    covered |= members
    patch = OUT / "patches" / (row["candidate"] + ".patch")
    assert digest(patch) == row["patch_sha256"], row["candidate"]
    expected = subprocess.check_output(
        ["rtk", "proxy", "git", "diff", "--binary", "--no-ext-diff", row["parent1"], row["sha"]],
        cwd=ROOT,
    )
    assert patch.read_bytes() == expected, row["candidate"]
assert covered == set(git("rev-list", "--no-merges", "v0.2.26..v0.2.27").splitlines())
assert len(covered) == 46
assert len(files) == 204
assert dict(collections.Counter(r["state"] for r in files)) == {
    "ALREADY": 1, "CLEAN": 111, "CONFLICT": 67, "NOBASE": 25
}
assert all(
    r["candidate"] == "ce7940a90" and r["change"] == "D"
    for r in files if r["state"] == "ALREADY"
)

# 4. Decisions and review completeness
decisions = json.loads((OUT / "classification.json").read_text())
review = json.loads((OUT / "review.json").read_text())
assert {r["candidate"] for r in decisions} == {r["candidate"] for r in candidates}
assert dict(collections.Counter(r["tier"] for r in decisions)) == {1: 14, 2: 9, 3: 6, 4: 5}
assert len(review) == 21 and len({item["id"] for item in review}) == 21
assert len({pr for item in review for pr in item["prs"]}) == 23

# 5. Old active OpenSpec changes intact
old_changes = json.loads((OUT / "older-active-changes.json").read_text())
assert len(old_changes) == 21 and sum(r["done"] for r in old_changes) == 579
for row in old_changes:
    text = (ROOT / "openspec/changes" / row["change"] / "tasks.md").read_text()
    assert len(re.findall(r"^\s*- \[[xX]\]", text, re.M)) == row["done"]
    assert not re.search(r"^\s*- \[ \]", text, re.M)

# 6. New OpenSpec proposals: strict valid, all tasks unchecked, all verification slots empty
source_freeze = {
    str(path.relative_to(ROOT)): digest(path)
    for path in sorted((OUT / "patches").glob("*.patch"))
}
task_counts = {}
empty_slots = {}
documents = [
    ROOT / "AGENTS.md",
    ROOT / "docs/upstream-sync/README.md",
    ROOT / "docs/upstream-sync/PORTING-0.2.27.md",
]
for tier, expected_tasks in ((1, 41), (2, 32)):
    directory = ROOT / f"openspec/changes/port-upstream-0.2.27-tier{tier}"
    for name in (
        "README.md", "proposal.md", "source-baseline.md",
        "source-feature-map.md", "design.md", "tasks.md", "verification.md",
    ):
        assert (directory / name).is_file(), directory / name
    tasks = (directory / "tasks.md").read_text()
    unchecked = len(re.findall(r"^\s*- \[ \]", tasks, re.M))
    assert unchecked == expected_tasks, (tier, unchecked, expected_tasks)
    assert not re.search(r"^\s*- \[[xX]\]", tasks, re.M)
    task_counts[f"tier{tier}"] = unchecked

    verification = (directory / "verification.md").read_text()
    slots = []
    for line in verification.splitlines():
        if not line.startswith("|"):
            continue
        cells = [cell.strip() for cell in line.strip("|").split("|")]
        if len(cells) != 2 or cells[0] in {"字段", "簇", "---"}:
            continue
        assert cells[1] == "", f"Non-empty verification slot: {line}"
        slots.append(cells[0])
    tier_clusters = sum(item["tier"] == tier for item in review)
    assert len(slots) == 10 + tier_clusters, (tier, len(slots), 10 + tier_clusters)
    empty_slots[f"tier{tier}"] = len(slots)

    specs = list((directory / "specs").glob("*/spec.md"))
    assert specs
    requirements = sum(path.read_text().count("### Requirement: ") for path in specs)
    scenarios = sum(path.read_text().count("#### Scenario: ") for path in specs)
    assert requirements == tier_clusters and scenarios == 2 * requirements
    assert json.loads((OUT / f"openspec-tier{tier}.json").read_text())["exit_code"] == 0

    for name in ("source-baseline.md", "source-feature-map.md"):
        source_freeze[str((directory / name).relative_to(ROOT))] = digest(directory / name)
    documents.extend(sorted(directory.rglob("*.md")))

# 7. Check results and clean temporary frontend probe files
for name in ("baseline-consumers", "baseline-consumers-core", "baseline-frontend"):
    assert json.loads((OUT / (name + ".json")).read_text())["exit_code"] == 0, name
for name in ("behaviour-probes-final", "frontend-probes"):
    assert json.loads((OUT / (name + ".json")).read_text())["exit_code"] == 1, name
bp_log = (OUT / "behaviour-probes-final.log").read_text()
assert "[build failed]" not in bp_log and "panic:" not in bp_log
fp_meta = json.loads((OUT / "frontend-probes.json").read_text())
assert all(not (ROOT / p).exists() for p in fp_meta["temporary_files"])
xi = json.loads((OUT / "ximage-feasibility.json").read_text())
assert xi["service_avatar_test_exit_code"] == 0 and xi["ximage_draw_test_exit_code"] == 0

# 8. Local markdown links check (new sections + new docs)
documents.extend(sorted(OUT.glob("*.md")))
broken = []
link_count = 0
for path in documents:
    text = path.read_text()
    if path.name == "AGENTS.md":
        text = text.split("**v0.2.26 第一、第二档实现", 1)[0]
    elif path == ROOT / "docs/upstream-sync/README.md":
        text = text.split("**v0.2.26 第一、第二档已实施", 1)[0]
    for target in re.findall(r"(?<!!)\[[^\]]+\]\(([^)]+)\)", text):
        if "://" in target or target.startswith("#"):
            continue
        target = urllib.parse.unquote(target.split("#", 1)[0].strip("<>"))
        if not target:
            continue
        link_count += 1
        if not (path.parent / target).exists():
            broken.append({"from": str(path.relative_to(ROOT)), "target": target})
broken = [
    item for item in broken
    if Path(item["target"]).name not in {"document-validation.json", "source-freeze.json", "artifacts.json"}
]
assert not broken, broken

# 9. Only allowed untracked files exist
untracked = git("ls-files", "--others", "--exclude-standard", "-z").split("\0")
new_files = [n for n in untracked if n]
allowed_prefixes = (
    "docs/upstream-sync/evidence-0.2.27/",
    "openspec/changes/port-upstream-0.2.27-tier1/",
    "openspec/changes/port-upstream-0.2.27-tier2/",
)
assert all(
    n == "docs/upstream-sync/PORTING-0.2.27.md" or n.startswith(allowed_prefixes)
    for n in new_files
), new_files

diff = subprocess.run(
    ["rtk", "proxy", "git", "diff", "--check", "--", "AGENTS.md", "docs/upstream-sync/README.md"],
    cwd=ROOT, capture_output=True, text=True,
)
assert diff.returncode == 0, diff.stdout + diff.stderr

latest = json.loads((OUT / "latest-recheck.json").read_text())
assert latest["latest_tag"] == "v0.2.27" and latest["release_identity_unchanged"] and latest["main_unchanged"]

prev = json.loads((OUT / "previous-implementation-hash-check.json").read_text())
assert prev["total"] == 109 and prev["matched"] == 109

(OUT / "source-freeze.json").write_text(json.dumps(source_freeze, ensure_ascii=False, indent=2) + "\n")
summary = {
    "valid": True,
    "fork_head": INITIAL["fork_head"],
    "real_index_unchanged": True,
    "initial_file_hashes": len(protected),
    "intentional_entry_doc_changes": sorted(changed),
    "all_initial_product_and_history_files_unchanged": True,
    "complete_nonmerge_coverage": 46,
    "unique_candidates": 34,
    "candidate_file_states": {"ALREADY": 1, "CLEAN": 111, "CONFLICT": 67, "NOBASE": 25},
    "new_proposal_unchecked_tasks": task_counts,
    "empty_implementation_slots": empty_slots,
    "openspec_strict": {"tier1": 0, "tier2": 0},
    "old_active_changes": 21,
    "old_completed_tasks": 579,
    "previous_v0226_hashes_matched": 109,
    "local_links_checked": link_count,
    "broken_links": broken,
    "new_untracked_files_checked": len(new_files),
    "temporary_frontend_tests_removed": True,
    "latest_recheck_at_utc": latest["checked_at_utc"],
    "new_product_implementation": False,
}
(OUT / "document-validation.json").write_text(json.dumps(summary, ensure_ascii=False, indent=2) + "\n")
artifacts = {
    str(path.relative_to(OUT)): digest(path)
    for path in sorted(OUT.rglob("*"))
    if path.is_file() and path.name != "artifacts.json"
}
(OUT / "artifacts.json").write_text(json.dumps(artifacts, ensure_ascii=False, indent=2) + "\n")
print(json.dumps(summary, ensure_ascii=False, indent=2))
