"""Replay both exchanged functions, blinded to labels. Structural diagnostics only, no fitting."""
import compare61 as bench, seal61 as se
from compare61 import *
def execute(name,task):
 bench.exe=poc/f'target/release/{name}-trial.exe'
 r=invoke(task)
 assert r==list(reversed(invoke(task[::-1])))
 return [x['variants'] for x in r]
def audit(tag,y,ids,out,views):
 m=analyze(y,out)
 def g(i,k):return out[i]['variants'][k]['grade']
 rank=[i for i,a in enumerate(y) if a!='O' and ids[i]]
 exact=[i for i in rank if str(views[i]['rule'])==str(ids[i])]
 mismatch=sorted(set(rank)-set(exact))
 groups={'correct_rule':exact,'wrong_rule':mismatch}
 groups['unanimous_open']=[i for i,v in enumerate(views) if v['raw'][0]=='O' and out[i]['p']<0]
 groups['conflicting']=[i for i,v in enumerate(views) if (v['raw'][0]!='O')!=(out[i]['p']>=0)]
 groups['both_protect']=[i for i,v in enumerate(views) if v['raw'][0]!='O' and out[i]['p']>=0]
 by={}
 for name,I in groups.items():
  if not I:continue
  by[name]=dict(n=len(I),gold=Counter(y[i] for i in I),correct={})
  for k in ('base','codex','fable','safe'):
   by[name]['correct'][k]=[sum(g(i,k)==y[i] for i in I),sum(g(i,k)=='O' and y[i]!='O' for i in I),sum(g(i,k)=='REVIEW' for i in I)]
 diag={}
 for k in ('codex','fable'):
  P=[i for i in rank if g(i,k) in 'CS']
  diag[k]={'wrong_tier':sum(g(i,k)!=y[i] for i in P),'wrong_tier_wrong_id':sum(g(i,k)!=y[i] and i in mismatch for i in P),'wrong_tier_rule_disagrees':sum(g(i,k)!=y[i] and views[i]['level']!=y[i] for i in P),
   'protected_without_eee':sum(views[i]['full']!='EEE' and g(i,k) in ('C','S') for i in range(len(y))),
   'supported_wrong_rule':sum(out[i]['variants'][k]['basis']=='RuleSupported' and i not in exact for i in range(len(y))),
   'rule_sensitivity':sum(g(i,k)!=g(i,k+'_swap') for i in range(len(y))),
   'grade_changed_no_tier':sum(g(i,k)!=g(i,k+'_flip_tier') for i in range(len(y))),
   'head_disagree_unsafe':sum(g(i,k)=='O' and y[i]!='O' for i in groups['conflicting'])}
 d=dict(summary=m,matched=matched(y,out),groups=by,diagnostics=diag,labels=Counter(y))
 dump(f'joint-{tag}.json',d)
 csvfile(f'joint-{tag}.csv',[dict(arm=k,**{a:b for a,b in v.items() if not isinstance(b,dict)}) for k,v in m.items()])
 print(tag,[(k,m[k]['correct'],m[k]['unsafe'],m[k]['O_ok'],m[k]['review']) for k in ['base','safe','codex','fable','codex_no_nli','fable_no_nli','codex_plain','fable_plain']])
 print(d['matched'],diag['codex']['wrong_tier'],diag['codex']['wrong_tier_wrong_id'])
def run(tag,net):
 sealed=tag=='sealed'
 v,x=se.get('fresh') if sealed else get(tag)
 h=load('heads.json')['strict_threshold']
 scores=np.vstack([net.run(None,{'x':a[None,:]})[0] for a in x])
 tasks=[dict(text=r['text'],old=r['raw'][0],rule=r['level'],nli=r['full'],protection=float(p),tier=float(c),open=float(o)-h) for r,(p,c,o) in zip(v,scores)]
 old=execute('separate',tasks);lean=execute('lean',tasks);joint=execute('joint',tasks)
 # Intervene only on what grade the rank-1 rule carries; do not alter retrieval, text or labels.
 swap=execute('joint',[a|{'rule':'C' if a['rule']=='S' else 'S'} for a in tasks])
 out=[]
 for i,(a,b,c,d) in enumerate(zip(old,lean,joint,swap,strict=True)):
  assert a['safe']==b['safe_full']==c['safe_full']
  variants={k:w for k,w in a.items() if k not in ('codex','fable')}
  for side in ['codex','fable']:
   variants[side+'_v1']=a[side];variants[side+'_lean']=b[side+'_full']
   variants[side]=c[side+'_full'];variants[side+'_swap']=d[side+'_full']
  variants.update({k:w for k,w in c.items() if not k.endswith('_full')})
  out.append(dict(idx=i,p=tasks[i]['protection'],variants=variants))
 if not sealed:
  assert all(r['variants']['base']==s['variants']['base'] for r,s in zip(out,load(work/(tag+'-pred.json')),strict=True))
 dump(work/f'joint-{tag}-pred.json',out)
 if sealed:
  key2=load(se.work/'sites-gold.json');ys=[e['g'] for e in key2];ids=[e['rule'] or '' for e in key2]
 else:ys,ids=key(tag)
 assert len(out)==len(ys)
 audit(tag,ys,ids,out,v)
 csvfile(f'joint-{tag}-trace.csv',[dict(idx=i,gold=ys[i],applicable=ids[i],rank=r['rule'],raw=r['raw'][0],protection=out[i]['p'],rank_grade=r['level'],nli=r['full'],open_logit=tasks[i]['open'],**{k:out[i]['variants'][k]['grade'] for k in ('base','codex_v1','fable_v1','codex_lean','fable_lean','safe','codex','fable')}) for i,r in enumerate(v)])
if __name__=='__main__':
 assert Path('src/joint_fable.rs').read_text(encoding='utf8')==load('review/joint.json')['result'].strip().removeprefix('```rust').removesuffix('```').strip()
 net=engine()
 for t in (sys.argv[1:] or tags+['sealed']):run(t,net)