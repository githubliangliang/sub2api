from pathlib import Path
import json,collections,gzip
OUT=Path(__file__).resolve().parent
names=['unit-accepted','integration-serial','race','race-final','ws-relay-final','network-pricing-final','sqlite-initial','single-p-accepted','intake-probes-final','record-usage-and-max','post-review-race']
result={}
for n in names:
 p=OUT/(n+'.jsonl')
 content=p.read_text() if p.exists() else gzip.decompress((OUT/(n+'.jsonl.gz')).read_bytes()).decode()
 rows=[]
 for line in content.splitlines():
  try: rows.append(json.loads(line))
  except ValueError: pass
 tests=[r for r in rows if r.get('Test') and r['Action'] in ['pass','fail','skip']]
 result[n]={'packages_passed':sum(r['Action']=='pass' and not r.get('Test') for r in rows),'top_level':dict(collections.Counter(r['Action'] for r in tests if '/' not in r['Test'])),'including_subtests':dict(collections.Counter(r['Action'] for r in tests)),'failures':[{'package':r.get('Package'),'test':r.get('Test')} for r in rows if r['Action']=='fail']}
(OUT/'backend-summary.json').write_text(json.dumps(result,indent=2))
for n,v in result.items(): print(n, v)
