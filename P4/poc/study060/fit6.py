"""Offline refit of the existing three-class SR grade head only, never using evaluation labels."""
from common6 import *
import numpy as np
from collections import Counter,defaultdict
def build():
 paths=[ref.work/'p4-043'/f for f in ['base.json','api.json']]
 old=asset('sr').parents[3]/'python/exported_setfit/train_samples.json'
 base=load(old)
 raw=sum((load(p) for p in paths),[])
 original=[dict(text=t,g=k,src='legacy',group='legacy') for t,k in zip(base['texts'],base['grades'])]
 blocked=set(norm(s) for s in audit_texts())
 # Near-duplicate barrier for templated copies sharing any substantial character run with a test document.
 def shingles(s):
  return {s[i:i+24] for i in range(len(s)-23)}
 locked=set().union(*(shingles(v) for v in blocked))
 reasons=Counter();grades=defaultdict(set);seen=set()
 for r in original+raw:grades[norm(r['text'])].add(r['g'])
 tok=tokenizer('srtok');by=defaultdict(list);keepers=[]
 for r in original+raw:
  t=r['text'];k=norm(t)
  if r['g'] not in ('C','S','O'):reasons['review']+=1;continue
  if not k or len(grades[k])!=1:reasons['empty_or_ambiguous']+=1;continue
  if k in seen:reasons['duplicate']+=1;continue
  seen.add(k)
  if k in blocked or not locked.isdisjoint(shingles(k)):reasons['test_overlap']+=1;continue
  n=len(tok.encode(t).ids)
  if not 2<n<=512:reasons['unsupported']+=1;continue
  if r['src']=='legacy':keepers.append(r);continue
  # For this short-text CPU feasibility trial, stratify over label, source and group.
  if n>112:reasons['long_deferred']+=1;continue
  by[(r['g'],r['src'])].append(r)
 sel=[]
 for g in 'COS':
  strata=[]
  for (category,src),rs in sorted(by.items()):
   if g!=category:continue
   buckets=defaultdict(list)
   for r in sorted(rs,key=lambda q:stamp('060'+q['text'])):buckets[r['group']].append(r)
   strata.append([q[i] for i in range(max(map(len,buckets.values()))) for q in buckets.values() if i<len(q)])
  q=[rs[j] for j in range(max(map(len,strata))) for rs in strata if j<len(rs)]
  sel.extend(q[:1200]);reasons['stratum_cap']+=max(0,len(q)-1200)
 records=keepers+sel
 assert len(records)+sum(reasons.values())==len(raw)+len(original)
 assert not {norm(x['text']) for x in records}&blocked
 dump(work/'training.json',records)
 cfg=dict(raw=len(raw),legacy=len(original),legacy_kept=len(keepers),additional=len(sel),total=len(records),exclusions=reasons,by_grade=Counter(r['g'] for r in records),sources=Counter(r['src'] for r in records),training_sha=sha(work/'training.json'),sources_sha=[sha(p) for p in paths+[old]],signature=sha('fit6.py'))
 dump('fit-manifest.json',cfg);print('selection',cfg['total'],cfg['by_grade'],cfg['exclusions'],flush=True)
 X=embeddings([r['text'] for r in records],'training',3)
 from sklearn.linear_model import LogisticRegression
 Y=[r['g'] for r in records]
 clf=LogisticRegression(C=4.0,max_iter=5000).fit(X,Y)
 assert list(clf.classes_)==list('COS') and clf.n_iter_.max()<5000
 coef=clf.coef_.astype('float32');bias=clf.intercept_.astype('float32')
 np.savez(work/'srhead.npz',W=coef,b=bias)
 import onnx
 from onnx import numpy_helper
 m=onnx.load(str(asset('srhead')))
 for z in m.graph.initializer:
  assert z.name in ('w','b')
  z.CopyFrom(numpy_helper.from_array(coef.T.copy() if z.name=='w' else bias,z.name))
 onnx.checker.check_model(m);onnx.save(m,str(work/'srhead.onnx'))
 import onnxruntime as ort
 opts=ort.SessionOptions();opts.intra_op_num_threads=1;opts.inter_op_num_threads=1
 model=ort.InferenceSession(str(work/'srhead.onnx'),opts,providers=['CPUExecutionProvider'])
 assert all(np.allclose(model.run(None,{'x':x[None,:]})[0],x@coef.T+bias,atol=0.0001) for x in X[:30])
 cfg.update(model=sha(work/'srhead.onnx'),nbytes=(work/'srhead.onnx').stat().st_size,converged=int(clf.n_iter_.max()),training_acc=round(clf.score(X,Y),4))
 dump('fit-manifest.json',cfg);print('done',cfg['training_acc'],cfg['nbytes'])
if __name__=='__main__':build()