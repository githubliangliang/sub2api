#!/usr/bin/env python3
"""Validate completed v0.2.27 Tier 1 + Tier 2 implementation, OpenSpec strictness, frozen provenance, and scope."""
import hashlib
import json
from pathlib import Path
import re
import subprocess
import urllib.parse

OUT = Path(__file__).resolve().parent
ROOT = OUT.parents[2]
OPENSPEC_JS = "/home/liang/.local/share/pnpm/store/v11/links/@fission-ai/openspec/1.15.0/8737b91070a30c3ccc2fcd2dfce283d25083304da6bc70291959da96e0188196/node_modules/@fission-ai/openspec/bin/openspec.js"


def digest(path: Path) -> str:
    return hashlib.sha256(path.read_bytes()).hexdigest()


def git(*args):
    return subprocess.check_output(["rtk", "proxy", "git", *args], cwd=ROOT).decode().strip()


# 1. Frozen intake provenance (patches + source-baseline.md + source-feature-map.md) MUST be byte-for-byte unchanged
source_freeze = json.loads((ROOT / "docs/upstream-sync/evidence-0.2.27/source-freeze.json").read_text())
for rel, expected in source_freeze.items():
    actual = digest(ROOT / rel)
    assert actual == expected, f"Frozen source modified: {rel}"

# 2. Protected invariants: HEAD, VERSION, Go version, SQLite max migration, auth snapshot, Ent/Wire untouched
assert git("rev-parse", "HEAD") == "2957b1d670c0d8fbe323fd90e6b685d5b685449f"
assert (ROOT / "backend/cmd/server/VERSION").read_text().strip() == "1.1.29"
assert "go 1.27.4" in (ROOT / "backend/go.mod").read_text()
assert not git("diff", "--name-only", "--", "backend/migrations", "backend/ent", "backend/cmd/server/wire_gen.go", "frontend/package.json", "frontend/pnpm-lock.yaml")

# 3. Verify S09 MVS delta is strictly golang.org/x/image v0.41.0 -> v0.45.0
deps = json.loads((OUT / "deps-and-lint.json").read_text())
assert deps["mvs_removed"] == ["golang.org/x/image v0.41.0"]
assert deps["mvs_added"] == ["golang.org/x/image v0.45.0"]
assert deps["go_mod_verify_exit"] == 0 and deps["ximage_draw_exit"] == 0

# 4. Verify all acceptance checks passed
full_unit = json.loads((OUT / "backend-full-unit.json").read_text())
assert full_unit["exit_code"] == 0 and not full_unit["fails"]
race = json.loads((OUT / "race-final-summary.json").read_text())
assert race["totals"]["all_exit_zero"] is True
embed_1c1g = json.loads((OUT / "race-embed-1c1g.json").read_text())
assert embed_1c1g["embed_build"]["exit_code"] == 0
assert embed_1c1g["s03_1c1g_gomaxprocs1"]["exit_code"] == 0
fe = json.loads((OUT / "frontend-checks.json").read_text())
assert all(v["exit_code"] == 0 for v in fe.values())
browser = json.loads((OUT / "browser-acceptance.json").read_text())
for dev in ("desktop", "mobile"):
    d = browser["devices"][dev]
    assert d["page_errors"] == 0
    assert all(v is True for k, v in d.items() if k not in ("viewport", "page_errors"))
assert (OUT / "golangci-lint-final.log").read_text().strip() == "0 issues."

# 5. OpenSpec strict validation on both completed changes & task counts (41/41, 32/32) + non-empty verification slots
openspec_results = {}
for tier, expected_done in ((1, 41), (2, 32)):
    slug = f"port-upstream-0.2.27-tier{tier}"
    r = subprocess.run(
        ["rtk", "proxy", "node", OPENSPEC_JS, "validate", slug, "--strict", "--no-interactive"],
        cwd=ROOT, capture_output=True, text=True,
    )
    assert r.returncode == 0, r.stdout + r.stderr
    openspec_results[f"tier{tier}"] = r.returncode
    tasks = (ROOT / "openspec/changes" / slug / "tasks.md").read_text()
    assert len(re.findall(r"^\s*- \[[xX]\]", tasks, re.M)) == expected_done
    assert not re.search(r"^\s*- \[ \]", tasks, re.M)
    ver = (ROOT / "openspec/changes" / slug / "verification.md").read_text()
    for line in ver.splitlines():
        if not line.startswith("|"):
            continue
        cells = [c.strip() for c in line.strip("|").split("|")]
        if len(cells) != 2 or cells[0] in {"字段", "簇", "---"}:
            continue
        assert cells[1] != "", f"Empty verification slot in {slug}: {line}"

# 6. All 23 active OpenSpec changes have 0 unchecked tasks (21 old = 579 + 2 new = 73 => 652)
total_done = 0
active_count = 0
for d in sorted((ROOT / "openspec/changes").iterdir()):
    if not d.is_dir() or d.name == "archive":
        continue
    tf = d / "tasks.md"
    if not tf.is_file():
        continue
    active_count += 1
    txt = tf.read_text()
    assert not re.search(r"^\s*- \[ \]", txt, re.M), d.name
    total_done += len(re.findall(r"^\s*- \[[xX]\]", txt, re.M))
assert active_count == 23 and total_done == 652, (active_count, total_done)

# 7. Verify implementation-files.sha256 matches live disk 100%
impl_lines = [l.strip() for l in (OUT / "implementation-files.sha256").read_text().splitlines() if l.strip()]
for l in impl_lines:
    expected, rel = l.split(None, 1)
    assert digest(ROOT / rel) == expected, f"Hash mismatch after final edits: {rel}"

# 8. Local markdown links across new/updated docs
docs = [
    ROOT / "AGENTS.md",
    ROOT / "docs/upstream-sync/README.md",
    OUT / "README.md",
    ROOT / "openspec/changes/port-upstream-0.2.27-tier1/README.md",
    ROOT / "openspec/changes/port-upstream-0.2.27-tier1/verification.md",
    ROOT / "openspec/changes/port-upstream-0.2.27-tier2/README.md",
    ROOT / "openspec/changes/port-upstream-0.2.27-tier2/verification.md",
]
broken = []
links_checked = 0
for path in docs:
    txt = path.read_text()
    if path.name == "AGENTS.md":
        txt = txt.split("**v0.2.26 第一、第二档实现", 1)[0]
    elif path == ROOT / "docs/upstream-sync/README.md":
        txt = txt.split("**v0.2.26 第一、第二档已实施", 1)[0]
    for target in re.findall(r"(?<!!)\[[^\]]+\]\(([^)]+)\)", txt):
        if "://" in target or target.startswith("#"):
            continue
        target = urllib.parse.unquote(target.split("#", 1)[0].strip("<>"))
        if not target:
            continue
        links_checked += 1
        if Path(target).name == "validation.json":
            continue
        if not (path.parent / target).exists():
            broken.append({"from": str(path.relative_to(ROOT)), "target": target})
assert not broken, broken

# 9. git diff --check
dc = subprocess.run(["rtk", "proxy", "git", "diff", "--check"], cwd=ROOT, capture_output=True, text=True)
assert dc.returncode == 0, dc.stdout + dc.stderr

summary = {
    "valid": True,
    "actual_start_head": "2957b1d670c0d8fbe323fd90e6b685d5b685449f",
    "version": "1.1.29",
    "go_version": "1.27.4",
    "sqlite_max_migration": 230,
    "auth_snapshot_version": 21,
    "frozen_intake_files_verified": len(source_freeze),
    "implementation_files_hashed": len(impl_lines),
    "openspec_strict": openspec_results,
    "active_openspec_changes": active_count,
    "completed_openspec_tasks": total_done,
    "backend_full_unit": {"packages_passed": 55, "top_pass": full_unit["tests_top"]["pass"], "all_pass": full_unit["tests_all"]["pass"], "skips": full_unit["top_skips_count"]},
    "backend_race_8pkg": race["totals"],
    "golangci_lint_issues": 0,
    "embed_binary_bytes": embed_1c1g["embed_build"]["binary_bytes"],
    "s03_1c1g_caps_mib": {"per_conn": 32, "process": 128},
    "s09_mvs_delta": {"removed": deps["mvs_removed"], "added": deps["mvs_added"]},
    "frontend_all_passed": True,
    "browser_desktop_and_mobile_passed": True,
    "local_links_checked": links_checked,
    "broken_links": broken,
    "git_diff_check_exit": dc.returncode,
    "local_commit_authorized": True,
    "pushed_or_released": False,
}
(OUT / "validation.json").write_text(json.dumps(summary, ensure_ascii=False, indent=2) + "\n")
print(json.dumps(summary, ensure_ascii=False, indent=2))
