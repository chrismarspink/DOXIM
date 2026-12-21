"""Unseen synthetic variations and same-role repeat. No labels supplied to adapter."""
from bench import *
from score import models,metric
from collections import Counter
import statistics
original=docs()
data=load(Path('review/blind.json'))
inputs=json.loads(data['result'].strip().removeprefix('```json').removesuffix('```'))
unseen=[dict(text=x[-1],site='challenge') for x in inputs]
assert len(set(v['text'] for v in unseen))==len(unseen)==24
assert not set(x['text'] for x in original)&set(y['text'] for y in unseen)
def run():
 import bench as b
 b.out=out/'v130'
 b.docs=lambda:original[900:]+unseen
 res={}
 for k,key in models.items():
  b.bench(k,96,'independent')
  trial=b.out/'independent'
  records=load(trial/(k+'.json'))
  trace=[json.loads(q) for q in (trial/(k+'-audit.jsonl')).read_text().splitlines()]
  assert len(records)==len(trace)==96 and all(t['coverage']=='COMPLETE' for t in records)
  saved=load(b.out/'live'/(k+'.json'))[900:]
  assert all({r:v[r] for r in v if r!='request_id'}=={r:w[r] for r in w if r!='request_id'} for v,w in zip(records,saved))
  info=load(trial/(k+'-time.json'));times=info['ms'][1:72]
  gold=[x[1] for x in inputs]
  assert Counter(gold)=={'C':8,'S':8,'O':8}
  trace=trace[72:]
  a=[v['initial'] for v in trace];p=[f['level'] if f['initial'] in ['C','S'] and f['direct']!='C' else f['initial'] for f in trace]
  top=sum(int(f['top'])==ref[0] for f,ref in zip(trace,inputs))
  res[key]=dict(initial=metric(gold,a),probe=metric(gold,p),final=metric(gold,[f['grade'] for f in records[72:]]),hit=top,repeated=72,median_ms=round(statistics.median(times),2),p95_ms=round(sorted(times)[int(len(times)*.95)],2),peak_mib=round(info['peak']/2**20,1))
  print(k,top,[res[key][z]['ok'] for z in ['initial','probe','final']],res[key]['median_ms'])
 write(Path('blind-results.json'),res)
if __name__=='__main__':run()