#!/usr/bin/env python3
"""Read-only v0.2.30..v0.2.31 release inventory and reverse-before-forward checks on a frozen index."""
import collections
import csv
import datetime
import gzip
import hashlib
import json
import os
from pathlib import Path
import re
import subprocess
import tempfile

OUT = Path(__file__).resolve().parent
ROOT = OUT.parents[2]
OLD, MID, NEW = "v0.2.29", "v0.2.30", "v0.2.31"


def git(*args, env=None):
    return subprocess.check_output(["git", *args], cwd=ROOT, env=env)


def write_tsv(name, fields, rows):
    with (OUT / name).open("w", newline="") as stream:
        writer = csv.DictWriter(stream, fieldnames=fields, delimiter="\t")
        writer.writeheader()
        writer.writerows(rows)


def digest(data: bytes) -> str:
    return hashlib.sha256(data).hexdigest()


# 1. Freeze initial fork facts and protected hashes
fork_head = git("rev-parse", "HEAD").decode().strip()
head_tree = git("rev-parse", "HEAD^{tree}").decode().strip()
real_index_tree = git("write-tree").decode().strip()
index_sha256 = digest((ROOT / ".git/index").read_bytes())
version_txt = (ROOT / "backend/cmd/server/VERSION").read_text().strip()
go_mod_line = next(
    line.strip() for line in (ROOT / "backend/go.mod").read_text().splitlines()
    if line.startswith("go ")
)
status_out = git("status", "--short", "--untracked-files=no").decode()

mig_nums = []
for p in (ROOT / "backend/migrations").glob("[0-9]*.sql"):
    m = re.match(r"^(\d+)_", p.name)
    if m:
        mig_nums.append(int(m.group(1)))
max_mig = max(mig_nums)

auth_ver_match = None
for p in (ROOT / "backend/internal/service").glob("*.go"):
    txt = p.read_text(errors="replace")
    m = re.search(r"apiKeyAuthSnapshotVersion\s*=\s*(\d+)", txt)
    if m:
        auth_ver_match = int(m.group(1))
        break
assert auth_ver_match is not None

tracked_files = [
    f for f in git("ls-files", "-z").decode().split("\0") if f
]
protected_hashes = {}
for name in tracked_files:
    p = ROOT / name
    if p.is_file():
        protected_hashes[name] = digest(p.read_bytes())
(OUT / "protected-initial-hashes.json.gz").write_bytes(
    gzip.compress(json.dumps(protected_hashes, sort_keys=True).encode())
)

tag_objects = {}
for t in ("v1.1.32", OLD, MID, NEW):
    tag_objects[t] = git("rev-parse", t).decode().strip()
    tag_objects[t + "^{commit}"] = git("rev-parse", t + "^{commit}").decode().strip()

refs = {
    name: git("rev-parse", name + "^{commit}").decode().strip()
    for name in (OLD, MID, NEW, "upstream/main")
}

initial = {
    "fork_head": fork_head,
    "head_tree": head_tree,
    "real_index_tree": real_index_tree,
    "snapshot_tree": real_index_tree,
    "index_sha256": index_sha256,
    "version": version_txt,
    "go_version": go_mod_line.split()[1],
    "sqlite_max_migration": max_mig,
    "auth_snapshot_version": auth_ver_match,
    "tracked_file_count": len(protected_hashes),
    "initial_dirty": bool(status_out.strip()),
    "status": status_out,
    "initial_untracked_hashes": {},
    "tag_objects": tag_objects,
}
(OUT / "initial-facts.json").write_text(json.dumps(initial, ensure_ascii=False, indent=2) + "\n")
(OUT / "initial-status.txt").write_text(initial["status"])

# 2. Cross-check ls-remote and API
ls_remote_raw = git(
    "ls-remote", "upstream",
    "refs/heads/main",
    f"refs/tags/{OLD}", f"refs/tags/{OLD}^{{}}",
    f"refs/tags/{MID}", f"refs/tags/{MID}^{{}}",
    f"refs/tags/{NEW}", f"refs/tags/{NEW}^{{}}",
).decode()
ls_remote = {}
for line in ls_remote_raw.splitlines():
    if line.strip():
        sha, ref = line.split("\t", 1)
        ls_remote[ref] = sha
api_main = json.loads((OUT / "main.json").read_text())
api_latest = json.loads((OUT / "latest-release.json").read_text())
git_checks = {
    "checked_at_utc": datetime.datetime.now(datetime.timezone.utc).isoformat(),
    "ls_remote": ls_remote,
    "api_main_sha": api_main["object"]["sha"],
    "git_main_sha": refs["upstream/main"],
    "main_matches": api_main["object"]["sha"] == refs["upstream/main"] == ls_remote.get("refs/heads/main"),
    "api_latest_tag": api_latest["tag_name"],
    "api_latest_published_at": api_latest["published_at"],
    "tag_v0230_object_matches": tag_objects[MID] == ls_remote.get(f"refs/tags/{MID}"),
    "tag_v0230_commit_matches": tag_objects[MID + "^{commit}"] == ls_remote.get(f"refs/tags/{MID}^{{}}"),
    "tag_v0231_object_matches": tag_objects[NEW] == ls_remote.get(f"refs/tags/{NEW}"),
    "tag_v0231_commit_matches": tag_objects[NEW + "^{commit}"] == ls_remote.get(f"refs/tags/{NEW}^{{}}"),
    "ssh_note": "Fetched and cross-checked directly over configured SSH remote upstream without modifying .git/config.",
}
(OUT / "git-checks.json").write_text(json.dumps(git_checks, ensure_ascii=False, indent=2) + "\n")

release_fields = (
    "id", "tag_name", "name", "created_at", "published_at", "draft",
    "prerelease", "target_commitish", "html_url", "body"
)
releases = json.loads((OUT / "releases.json").read_text())
(OUT / "selected-releases.json").write_text(json.dumps([
    {k: r.get(k) for k in release_fields} for r in releases
    if r["tag_name"] in (OLD, MID, NEW)
], ensure_ascii=False, indent=2) + "\n")

# 3. Post-release commits and dependency/migration diff
post_release = git("log", "--format=%H%x09%P%x09%aI%x09%s", NEW + "..upstream/main").decode()
(OUT / "post-release-commits.txt").write_text(post_release)

dep_mig_diff = git(
    "diff", "--stat", OLD, NEW, "--",
    "backend/go.mod", "backend/go.sum",
    "frontend/package.json", "frontend/pnpm-lock.yaml", "frontend/pnpm-workspace.yaml",
    "backend/migrations", "backend/ent/schema"
).decode()
(OUT / "dependency-and-migration-diff.txt").write_text(dep_mig_diff)

# 4. Commits and whole-PR / direct candidates
commits = []
for row in git("log", "--reverse", "--no-merges", "--format=%H%x09%P%x09%aI%x09%s",
               OLD + ".." + NEW).decode().splitlines():
    sha, parents, date, subject = row.split("\t", 3)
    commits.append(dict(sha=sha, parents=parents, author_date=date, subject=subject))
write_tsv("commits.tsv", ["sha", "parents", "author_date", "subject"], commits)
nonmerge_set = {c["sha"] for c in commits}

v0230_first_parent = set(
    git("rev-list", "--first-parent", OLD + ".." + MID).decode().splitlines()
)

candidates, patches, covered = [], {}, set()
(OUT / "patches").mkdir(exist_ok=True)
for row in git("log", "--first-parent", "--reverse", "--format=%H%x09%P%x09%s",
               OLD + ".." + NEW).decode().splitlines():
    sha, parents, subject = row.split("\t", 2)
    parent = parents.split()[0]
    match = re.search(r"^Merge pull request #(\d+)", subject)
    name = "PR" + match.group(1) if match else sha[:9]
    members = set(git("rev-list", "--no-merges", parent + ".." + sha).decode().splitlines())
    assert not (members - nonmerge_set), (name, members - nonmerge_set)
    assert not (members & covered), (name, members & covered)
    covered |= members
    patch = git("diff", "--binary", "--no-ext-diff", parent, sha)
    patches[name] = patch
    (OUT / "patches" / (name + ".patch")).write_bytes(patch)
    candidates.append(dict(
        candidate=name,
        release_tag=MID if sha in v0230_first_parent else NEW,
        kind="PR" if match else "direct",
        sha=sha,
        parent1=parent,
        nonmerge_count=len(members),
        subject=subject,
        shortstat=git("diff", "--shortstat", parent, sha).decode().strip(),
        patch_sha256=digest(patch),
    ))
assert covered == nonmerge_set, (covered ^ nonmerge_set)
write_tsv("candidates.tsv", list(candidates[0]), candidates)

# 5. Reverse-before-forward on private frozen index
files = []
with tempfile.TemporaryDirectory(prefix="sub2api-intake-031-index-") as temporary:
    env = dict(os.environ, GIT_INDEX_FILE=str(Path(temporary) / "index"))
    git("read-tree", initial["snapshot_tree"], env=env)
    assert initial["snapshot_tree"] == git("write-tree", env=env).decode().strip()
    for candidate in candidates:
        names = git("diff", "--name-only", "-z", candidate["parent1"], candidate["sha"]).decode().split("\0")
        for name in filter(None, names):
            patch = git("diff", "--binary", "--no-ext-diff", candidate["parent1"], candidate["sha"], "--", name)
            exists = bool(git("ls-files", "--", name, env=env))
            status = git("diff", "--name-status", candidate["parent1"], candidate["sha"], "--", name).decode().split("\t")[0]
            files.append(dict(
                candidate=candidate["candidate"], path=name, change=status,
                base_exists=exists, patch=patch
            ))
    for reverse in (True, False):
        prefix = "reverse" if reverse else "forward"
        for item in files:
            args = ["git", "apply", "--cached", "--check", "--whitespace=nowarn"]
            if reverse:
                args.append("--reverse")
            result = subprocess.run(
                args, input=item["patch"], env=env, cwd=ROOT,
                stdout=subprocess.PIPE, stderr=subprocess.PIPE
            )
            item[prefix + "_exit"] = result.returncode
            item[prefix + "_error"] = result.stderr.decode(errors="replace").strip().replace("\n", " | ")

for item in files:
    item["state"] = (
        "ALREADY" if item["reverse_exit"] == 0 else
        "CLEAN" if item["forward_exit"] == 0 else
        "CONFLICT" if item["base_exists"] else "NOBASE"
    )
    del item["patch"]
write_tsv("files.tsv", [
    "candidate", "path", "change", "base_exists", "state",
    "reverse_exit", "forward_exit", "reverse_error", "forward_error"
], files)

stats = []
for candidate in candidates:
    counts = collections.Counter(f["state"] for f in files if f["candidate"] == candidate["candidate"])
    stats.append(dict(
        candidate=candidate["candidate"],
        release_tag=candidate["release_tag"],
        **{k: counts[k] for k in ("ALREADY", "CLEAN", "CONFLICT", "NOBASE")}
    ))
write_tsv("candidate-stats.tsv", list(stats[0]), stats)

# 6. Local base declarations, added-call scan, hunks, source tests
decl_pattern = re.compile(r"^\s*func\s+(?:\([^)]*\)\s*)?(\w+)\s*(?:\[[^]]*\])?\(", re.M)
local_decls = collections.defaultdict(list)
tracked_go = git("ls-files", "-z", "backend").decode().split("\0")
for name in tracked_go:
    path = ROOT / name
    if name.endswith(".go") and path.is_file():
        content = path.read_text(errors="replace")
        for match in decl_pattern.finditer(content):
            line = content.count("\n", 0, match.start()) + 1
            local_decls[match.group(1)].append(f"{name}:{line}")

with (OUT / "local-base-symbols.txt").open("w") as f:
    for sym in sorted(local_decls):
        f.write(f"{sym}\t{' | '.join(local_decls[sym][:8])}\n")

calls, tests, hunks = [], [], []
for candidate in candidates:
    patch = patches[candidate["candidate"]].decode(errors="replace")
    added_text = "\n".join(
        line[1:] for line in patch.splitlines()
        if line.startswith("+") and not line.startswith("+++")
    )
    added_decls = set(decl_pattern.findall(added_text))
    path, context = "", ""
    seen = set()
    for line in patch.splitlines():
        if line.startswith("+++ b/"):
            path = line[6:]
        elif line.startswith("@@"):
            context = line
            hunks.append(dict(candidate=candidate["candidate"], path=path, hunk=context))
        elif line.startswith("+") and not line.startswith("+++") and path.endswith(".go"):
            for symbol in re.findall(r"\b([A-Za-z_]\w*)\s*\(", line[1:]):
                key = (path, symbol)
                if key in seen or symbol in {"if", "for", "switch", "func"}:
                    continue
                seen.add(key)
                calls.append(dict(
                    candidate=candidate["candidate"], path=path, symbol=symbol,
                    local_declarations=" | ".join(local_decls[symbol][:4]),
                    added_by_candidate=symbol in added_decls, added_line=line[1:].strip()
                ))
    for item in files:
        name = item["path"]
        if item["candidate"] != candidate["candidate"] or not (
            name.endswith("_test.go") or name.endswith(".spec.ts")
        ):
            continue
        try:
            source = git("show", candidate["sha"] + ":" + name).decode(errors="replace")
        except subprocess.CalledProcessError:
            continue
        local = (ROOT / name).read_text(errors="replace") if (ROOT / name).is_file() else ""
        names = re.findall(r"^func (Test\w+)\(", source, re.M) if name.endswith(".go") else []
        tests.append(dict(
            candidate=candidate["candidate"], path=name,
            source_first_line=source.splitlines()[0] if source else "",
            local_exists=bool(local),
            local_first_line=local.splitlines()[0] if local else "",
            source_tests=" | ".join(names),
            local_tests=" | ".join(re.findall(r"^func (Test\w+)\(", local, re.M)),
        ))

write_tsv("added-call-inventory.tsv", [
    "candidate", "path", "symbol", "local_declarations", "added_by_candidate", "added_line"
], calls)
write_tsv("hunks.tsv", ["candidate", "path", "hunk"], hunks)
write_tsv("source-test-inventory.tsv", [
    "candidate", "path", "source_first_line", "local_exists",
    "local_first_line", "source_tests", "local_tests"
], tests)

# 7. Integration test build tags inventory
integ_files = []
for name in sorted(tracked_go):
    if name.endswith("_integration_test.go"):
        first = (ROOT / name).read_text(errors="replace").splitlines()[0]
        integ_files.append({
            "path": name,
            "first_line": first,
            "postgres_constrained": "postgres" in first,
        })
(OUT / "integration-build-tags.json").write_text(json.dumps({
    "total": len(integ_files),
    "postgres_constrained": sum(x["postgres_constrained"] for x in integ_files),
    "files": integ_files,
}, ensure_ascii=False, indent=2) + "\n")

# 8. Older active OpenSpec changes inventory
old_changes = []
for d in sorted((ROOT / "openspec/changes").iterdir()):
    if not d.is_dir() or d.name == "archive":
        continue
    tasks_file = d / "tasks.md"
    if not tasks_file.is_file():
        continue
    text = tasks_file.read_text()
    done = len(re.findall(r"^\s*- \[[xX]\]", text, re.M))
    todo = len(re.findall(r"^\s*- \[ \]", text, re.M))
    old_changes.append({"change": d.name, "done": done, "unchecked": todo})
(OUT / "older-active-changes.json").write_text(json.dumps(old_changes, ensure_ascii=False, indent=2) + "\n")

# 9. Check previous v0.2.29 implementation hashes
prev_sha_file = ROOT / "docs/upstream-sync/implementation-0.2.29/implementation-files.json"
prev_hash_results = []
if prev_sha_file.is_file():
    previous = json.loads(prev_sha_file.read_text())
    for rel, expected in previous.items():
        p = ROOT / rel
        actual = digest(p.read_bytes()) if p.is_file() else None
        prev_hash_results.append({"path": rel, "expected": expected, "actual": actual, "match": actual == expected})
(OUT / "previous-implementation-hash-check.json").write_text(json.dumps({
    "source": str(prev_sha_file.relative_to(ROOT)),
    "total": len(prev_hash_results),
    "matched": sum(1 for r in prev_hash_results if r["match"]),
    "mismatched": [r for r in prev_hash_results if not r["match"]],
    "files": prev_hash_results,
}, ensure_ascii=False, indent=2) + "\n")

initial["refs"] = refs
initial["frozen_at_utc"] = datetime.datetime.now(datetime.timezone.utc).isoformat()
initial["release_api_url"] = "https://api.github.com/repos/Wei-Shaw/sub2api/releases?per_page=10"
initial["counts"] = dict(
    nonmerge=len(commits),
    candidates=len(candidates),
    prs=sum(c["kind"] == "PR" for c in candidates),
    direct=sum(c["kind"] == "direct" for c in candidates),
    v0230_candidates=sum(c["release_tag"] == MID for c in candidates),
    v0231_candidates=sum(c["release_tag"] == NEW for c in candidates),
    files=len(files),
    states=dict(collections.Counter(f["state"] for f in files)),
    net_shortstat=git("diff", "--shortstat", OLD, NEW).decode().strip(),
    calls=len(calls),
    source_test_files=len(tests),
    old_active_changes=len(old_changes),
    old_completed_tasks=sum(x["done"] for x in old_changes),
    old_unchecked_tasks=sum(x["unchecked"] for x in old_changes),
)
(OUT / "baseline.json").write_text(json.dumps(initial, ensure_ascii=False, indent=2) + "\n")
print(json.dumps({
    "refs": refs,
    "git_checks": git_checks,
    "counts": initial["counts"],
    "prev_impl_hashes": {"total": len(prev_hash_results), "matched": sum(1 for r in prev_hash_results if r["match"])},
    "dep_mig_diff": dep_mig_diff,
}, ensure_ascii=False, indent=2))
