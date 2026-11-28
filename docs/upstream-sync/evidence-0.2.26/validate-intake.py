#!/usr/bin/env python3
"""Validate provenance, proposal state, links and exact initial-worktree ownership."""
import collections
import csv
import gzip
import hashlib
import json
import re
import subprocess
import urllib.parse
from pathlib import Path

OUT = Path(__file__).resolve().parent
ROOT = OUT.parents[2]
INITIAL = json.loads((OUT/'initial-facts.json').read_text())
BASE = json.loads((OUT/'baseline.json').read_text())

def git(*args):
    return subprocess.check_output(['rtk','proxy','git',*args],cwd=ROOT).decode().strip()

def digest(path):
    return hashlib.sha256(path.read_bytes()).hexdigest()

assert git('rev-parse','HEAD') == INITIAL['fork_head']
assert git('write-tree') == INITIAL['real_index_tree']
assert digest(ROOT/'.git/index') == INITIAL['index_sha256']
assert git('rev-parse','v1.1.28') == BASE['tag_objects']['v1.1.28']
for name, expected in BASE['refs'].items():
    assert git('rev-parse',name+'^{commit}') == expected, name

protected = json.loads(gzip.decompress((OUT/'protected-initial-hashes.json.gz').read_bytes()))
allowed_changes = {'AGENTS.md','docs/upstream-sync/README.md'}
changed = []
for name, expected in protected.items():
    path = ROOT/name
    actual = digest(path) if path.is_file() else None
    if actual != expected:
        assert name in allowed_changes, name
        changed.append(name)
assert set(changed)==allowed_changes, changed

candidates = list(csv.DictReader((OUT/'candidates.tsv').open(),delimiter='\t'))
files = list(csv.DictReader((OUT/'files.tsv').open(),delimiter='\t'))
assert len(candidates)==59 and len({row['candidate'] for row in candidates})==59
assert sum(row['kind']=='PR' for row in candidates)==57
covered=set()
for row in candidates:
    members=set(git('rev-list','--no-merges',row['parent1']+'..'+row['sha']).splitlines())
    assert not members & covered, row['candidate']
    covered |= members
    patch=OUT/'patches'/(row['candidate']+'.patch')
    assert digest(patch)==row['patch_sha256'], row['candidate']
    expected=subprocess.check_output(['rtk','proxy','git','diff','--binary','--no-ext-diff',row['parent1'],row['sha']],cwd=ROOT)
    assert patch.read_bytes()==expected, row['candidate']
assert covered==set(git('rev-list','--no-merges','v0.2.25..v0.2.26').splitlines())
assert len(covered)==78
assert len(files)==257
assert dict(collections.Counter(row['state'] for row in files))=={'ALREADY':2,'CLEAN':158,'CONFLICT':85,'NOBASE':12}
assert all(row['candidate']=='9494105c7' for row in files if row['state']=='ALREADY')
assert not git('diff','v0.2.25','v0.2.26','--','backend/internal/service/update_service.go','backend/internal/service/update_service_test.go')

decisions=json.loads((OUT/'classification.json').read_text())
review=json.loads((OUT/'review.json').read_text())
assert {row['candidate'] for row in decisions}=={row['candidate'] for row in candidates}
assert dict(collections.Counter(row['tier'] for row in decisions))=={1:17,2:17,3:17,4:8}
assert len(review)==25 and len({item['id'] for item in review})==25
assert len({pr for item in review for pr in item['prs']})==34

old_changes=json.loads((OUT/'older-active-changes.json').read_text())
assert len(old_changes)==19 and sum(row['done'] for row in old_changes)==494
for row in old_changes:
    text=(ROOT/'openspec/changes'/row['change']/'tasks.md').read_text()
    assert len(re.findall(r'^\s*- \[[xX]\]',text,re.M))==row['done']
    assert not re.search(r'^\s*- \[ \]',text,re.M)

source_freeze={str(path.relative_to(ROOT)):digest(path) for path in (OUT/'patches').glob('*.patch')}
task_counts={}
empty_slots={}
documents=[ROOT/'AGENTS.md',ROOT/'docs/upstream-sync/README.md',ROOT/'docs/upstream-sync/PORTING-0.2.26.md']
for tier, count in ((1,41),(2,44)):
    directory=ROOT/f'openspec/changes/port-upstream-0.2.26-tier{tier}'
    for name in ['README.md','proposal.md','source-baseline.md','source-feature-map.md','design.md','tasks.md','verification.md']:
        assert (directory/name).is_file(), directory/name
    tasks=(directory/'tasks.md').read_text()
    assert len(re.findall(r'^\s*- \[ \]',tasks,re.M))==count
    assert not re.search(r'^\s*- \[[xX]\]',tasks,re.M)
    task_counts[f'tier{tier}']=count
    verification=(directory/'verification.md').read_text()
    slots=[]
    for line in verification.splitlines():
        if not line.startswith('|'):
            continue
        cells=[cell.strip() for cell in line.strip('|').split('|')]
        if len(cells)!=2 or cells[0] in {'字段','簇','---'}:
            continue
        assert cells[1]=='', line
        slots.append(cells[0])
    assert len(slots)==10+sum(item['tier']==tier for item in review)
    empty_slots[f'tier{tier}']=len(slots)
    specs=list((directory/'specs').glob('*/spec.md'))
    assert specs
    requirements=sum(path.read_text().count('### Requirement: ') for path in specs)
    scenarios=sum(path.read_text().count('#### Scenario: ') for path in specs)
    assert requirements==sum(item['tier']==tier for item in review) and scenarios==2*requirements
    assert json.loads((OUT/f'openspec-tier{tier}.json').read_text())['exit_code']==0
    for name in ['source-baseline.md','source-feature-map.md']:
        source_freeze[str((directory/name).relative_to(ROOT))]=digest(directory/name)
    documents.extend(directory.rglob('*.md'))

checks={name:json.loads((OUT/(name+'.json')).read_text()) for name in ['baseline-consumers','fixture-controls','behaviour-probes-final','aistudio-probes','baseline-frontend','frontend-probes','queue-cost-baseline','queue-cost-candidate']}
for name in ['baseline-consumers','fixture-controls','baseline-frontend','queue-cost-baseline','queue-cost-candidate']:
    assert checks[name]['exit_code']==0,name
for name in ['behaviour-probes-final','aistudio-probes','frontend-probes']:
    assert checks[name]['exit_code']==1,name
for name in ['behaviour-probes-final','aistudio-probes']:
    log=(OUT/(name+'.log')).read_text()
    assert '[build failed]' not in log and 'panic:' not in log,name
assert all(not (ROOT/name).exists() for name in checks['frontend-probes']['temporary_files'])

documents.extend(OUT.glob('*.md'))
broken=[]
link_count=0
for path in documents:
    text=path.read_text()
    # Historical entry documents carry pre-existing links; only validate our new entry.
    if path.name=='AGENTS.md':
        text=text.split('**User-selected historical followup tiers implemented',1)[0]
    elif path==ROOT/'docs/upstream-sync/README.md':
        text=text.split('**2026-11-26 用户选择',1)[0]
    for target in re.findall(r'(?<!!)\[[^\]]+\]\(([^)]+)\)',text):
        if '://' in target or target.startswith('#'):
            continue
        target=urllib.parse.unquote(target.split('#',1)[0].strip('<>'))
        if not target:
            continue
        link_count+=1
        if not (path.parent/target).exists():
            broken.append({'from':str(path.relative_to(ROOT)),'target':target})
# These two outputs are about to be written; all other references must already exist.
broken=[item for item in broken if Path(item['target']).name not in {'document-validation.json','source-freeze.json','artifacts.json'}]
assert not broken,broken

untracked=git('ls-files','--others','--exclude-standard','-z').split('\0')
new=[name for name in untracked if name and name not in INITIAL['initial_untracked_hashes']]
allowed_prefixes=('docs/upstream-sync/evidence-0.2.26/','openspec/changes/port-upstream-0.2.26-tier1/','openspec/changes/port-upstream-0.2.26-tier2/')
assert all(name=='docs/upstream-sync/PORTING-0.2.26.md' or name.startswith(allowed_prefixes) for name in new),new
diff=subprocess.run(['rtk','proxy','git','diff','--check','--','AGENTS.md','docs/upstream-sync/README.md'],cwd=ROOT,capture_output=True,text=True)
assert diff.returncode==0,diff.stdout+diff.stderr
latest=json.loads((OUT/'latest-recheck.json').read_text())
assert latest['latest_tag']=='v0.2.26' and latest['release_identity_unchanged'] and latest['main_unchanged']
previous=json.loads((OUT/'previous-implementation-hash-check.json').read_text())
assert len(previous)==21 and all(row['match'] for row in previous)

(OUT/'source-freeze.json').write_text(json.dumps(source_freeze,ensure_ascii=False,indent=2)+'\n')
summary={
    'valid':True,'fork_head':INITIAL['fork_head'],'real_index_unchanged':True,
    'initial_file_hashes':len(protected),'intentional_entry_doc_changes':changed,
    'all_initial_product_history_and_user_edits_unchanged':True,
    'complete_nonmerge_coverage':78,'unique_candidates':59,'candidate_file_states':dict(collections.Counter(row['state'] for row in files)),
    'new_proposal_unchecked_tasks':task_counts,'empty_implementation_slots':empty_slots,
    'openspec_strict':{'tier1':0,'tier2':0},'old_active_changes':19,'old_completed_tasks':494,
    'previous_followup_hashes_matched':21,'local_links_checked':link_count,'broken_links':broken,
    'new_untracked_files_checked':len(new),'temporary_frontend_tests_removed':True,
    'latest_recheck_at_utc':latest['checked_at_utc'],'new_product_implementation':False,
}
(OUT/'document-validation.json').write_text(json.dumps(summary,ensure_ascii=False,indent=2)+'\n')
artifacts={str(path.relative_to(OUT)):digest(path) for path in OUT.rglob('*') if path.is_file() and path.name!='artifacts.json'}
(OUT/'artifacts.json').write_text(json.dumps(artifacts,ensure_ascii=False,indent=2)+'\n')
print(json.dumps(summary,ensure_ascii=False,indent=2))
