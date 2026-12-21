"""Blind inference: no evaluation keys. The agency/approvals are not inferred from text."""
from engine import *
from prepare import cases
def infer(tag,m):
 start=time.perf_counter()
 xx=read(tag);texts=[x['txt']for x in xx]
 jobs=[x['job']for x in xx];joblist=list(cases.values())
 X=vectors(texts);v=time.perf_counter()
 f=grade_only(texts,X);fend=time.perf_counter()
 if tag in ('val300','post300'):
  prev=load(build/f'{tag}-pred.json')
  assert [x['grade'] for x in f]==[r['grade']['grade'] for r in prev],tag
 res=dict(inferred=m.results(texts,X));first=time.perf_counter()
 if tag.startswith('new'):
  res['given']=m.results(texts,X,jobs)
  res['wrong']=m.results(texts,X,[joblist[(joblist.index(x)+1)%6]for x in jobs])
 requests=[request(x['arm']['D'][0],origin='inferred')for x in res['inferred']]
 trial=rust(requests)
 assert len(trial)==len(texts) and all(v['confirmed_grade']==v['proposal']==None and v['status']=='NO_CONFIRMED_REFERENCE' for v in trial)
 dest=out/(tag+'-pred.json')
 write(dest,dict(frozen=f,sets=res,trial=trial))
 meta=dict(n=len(xx),sha=sha(dest),s_cpu_wall=dict(embedding=v-start,frozen=fend-v,research_all_arms=first-fend,total=time.perf_counter()-start))
 print(tag,meta)
 return meta
if __name__=='__main__':
 m=Engine();m.restore()
 index={x:sha(home/x)for x in ('PLAN.md','inputs.json','graph.json','catalog.py','prepare.py','engine.py','predict.py','src/main.rs')}
 index.update(weights=sha(out/'linear.npz'),binary=sha(exe),graph=sha(out/'context.json'))
 d={tag:infer(tag,m) for tag in ['post300','val300','new_b','new_c']}
 write(home/'run-lock.json',dict(files=index,batches=d))