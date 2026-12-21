"""Single blind-input path for all policies. Labels are opened after prediction."""
from common6 import *
from collections import Counter
exe=poc/'target/release/factorial-trial.exe'
masks=[''.join(x for i,x in enumerate('RHXN') if j & 2**i) or 'base' for j in range(16)]+['union']
def invoke(rows):
 q=''.join(json.dumps(i,ensure_ascii=False)+'\n' for i in rows).encode()
 t=time.perf_counter()
 cp=ref.subprocess.run([str(exe)],input=q,capture_output=True,timeout=100,creationflags=getattr(ref.subprocess,'CREATE_NO_WINDOW',0))
 assert cp.returncode==0,cp.stderr.decode(errors='replace')[:220]
 r=[json.loads(s) for s in cp.stdout.splitlines()]
 assert len(r)==len(rows)
 return r,round(time.perf_counter()-t,4)
def inputs(tag):
 A=load(work/('views-'+tag+'.json'));B=load(work/('relations-'+tag+'.json'))
 assert len(A)==len(B)==(1020 if tag=='main' else 72)
 qs=[]
 for i,(a,b) in enumerate(zip(A,B)):
  assert a['idx']==b['idx']==i and a['rule']==b['rule']
  qs.append(dict(org=a['org'],text=a['text'],raw=a['raw'],level=a['level'],rule=a['rule'],local=a['span']['heads'] if a['span'] else None,full=b['full'],alternate=b['alternate']))
 return qs
def predict(tag):
 qs=inputs(tag);r,t=invoke(qs)
 rerun,_=invoke(qs)
 assert all(u['variants']==v['variants'] and u['hits']==v['hits'] for u,v in zip(r,rerun))
 # Mechanism controls, applied identically to the two heads. No grade labels.
 off,_=invoke([dict(x,full='NNN',alternate=None) for x in qs])
 nohead,_=invoke([dict(x,raw=['O','O'],local=None) for x in qs])
 no_regrade,_=invoke([dict(x,level=x['raw'][0] if x['raw'][0]!='O' else x['level']) for x in qs])
 no_regrade_h,_=invoke([dict(x,level=x['raw'][1] if x['raw'][1]!='O' else x['level']) for x in qs])
 if tag=='main':
  _,v=ref.read(ref.out/'main','strict')
  diff=[i for i,s in enumerate(r) if s['variants'][0][0]!=v[i]['variants']['strict']]
  assert not diff,('baseline mismatches',len(diff),diff[:4])
 outputs=[]
 for j,x in enumerate(qs):
  k=r[j];z={m:k['variants'][i][0] for i,m in enumerate(masks)}
  z.update(raw0=x['raw'][0],raw1=x['raw'][1],noNLI=off[j]['variants'][0][0],noNLI_H=off[j]['variants'][2][0],noHead=nohead[j]['variants'][0][0],noRewrite=no_regrade[j]['variants'][0][0],noRewrite_H=no_regrade_h[j]['variants'][2][0])
  outputs.append(dict(id=j,grades=z,role=k['variants'][15][1],rule=x['rule'],rule_grade=x['level'],full=x['full'],alt=x['alternate'],hits=k['hits'],local=x['local']))
 dump(work/(tag+'-pred.json'),outputs)
 print('predict',tag,t,flush=True)
 return dict(repeat=len(r),trial_seconds=t,avg_extra_rule_us=round(statistics.mean(u['us'] for u in r),2),outputs=sha(work/(tag+'-pred.json')))
def stats(ys,rows):
 ref0=[p['grades']['base'] for p in rows];s={}
 for k in rows[0]['grades']:
  grades=[p['grades'][k] for p in rows]
  g=ref.count(ys,grades)
  g.update(gained=sum(a!=y and b==y for y,a,b in zip(ys,ref0,grades)),lost=sum(a==y and b!=y for y,a,b in zip(ys,ref0,grades)),new_unsafe=sum(y!='O' and a!='O' and b=='O' for y,a,b in zip(ys,ref0,grades)),avoided=sum(y!='O' and a=='O' and b!='O' for y,a,b in zip(ys,ref0,grades)),O_protected=sum(y=='O' and x in ('C','S') for y,x in zip(ys,grades)))
  s[k]=g
 return s
def compare(ys,rows,a,b):
 t=[(y,p['grades'][a],p['grades'][b]) for y,p in zip(ys,rows)]
 return dict(changed=sum(i!=j for y,i,j in t),gained=sum(i!=y and j==y for y,i,j in t),lost=sum(i==y and j!=y for y,i,j in t),from_unsafe=sum(y!='O' and i=='O' and j!='O' for y,i,j in t),to_unsafe=sum(y!='O' and j=='O' and i!='O' for y,i,j in t))
def score(tag):
 pred=load(work/(tag+'-pred.json'))
 if tag=='main':ys,ids=ref.labels();source=['regression']*len(ys)
 else:
  q=load(work/'independent-gold.json');ys=[p['gold'] for p in q];ids=[p['id'] if p['gold']!='O' else '' for p in q];source=[p['source'] for p in q]
 assert len(ys)==len(pred)
 results=stats(ys,pred);dump(tag+'-scores.json',results)
 detail=[];metrics=[]
 for j,p in enumerate(pred):
  detail.append(dict(id=j,source=source[j],gold=ys[j],applicable=ids[j],rule=p['rule'],level=p['rule_grade'],matched_rule=int(ids[j]==p['rule']) if ids[j] else None,signals='|'.join(x[0] for x in p['hits']),context=''.join(p['local'] or []),full=p['full'],alt=p['alt'],reason=p['role'],**p['grades']))
 csvfile(tag+'-cases.csv',detail)
 for key in results:
  z=results[key]
  metrics.append(dict(arm=key,**{a:z[a] for a in ('n','correct','pct','review','review_pct','unsafe','C_O','S_O','C_S','O_ok','O_protected','gained','lost','new_unsafe','avoided')}))
 csvfile(tag+'-metrics.csv',metrics)
 pairs=[('noRewrite','base'),('noRewrite_H','H'),('noNLI','base'),('noNLI_H','H'),('RHXN','union'),('H','RHXN'),('base','RHXN')]
 changes={i+'->'+j:compare(ys,pred,i,j) for i,j in pairs}
 roles=Counter(k[0] for p in pred for k in p['hits'])
 effects={}
 for i,c in enumerate('RHXN'):
  cells=[compare(ys,pred,masks[j],masks[j+2**i]) for j in range(16) if not j&2**i]
  effects[c]=dict(net=[a['gained']-a['lost'] for a in cells],risk=[a['to_unsafe']-a['from_unsafe'] for a in cells])
 meta=dict(edges=changes,signals=roles,effects=effects,rule_hit=sum(q['matched_rule'] or 0 for q in detail),by_source={})
 for k in sorted(set(source)):
  a=stats([g for g,t in zip(ys,source) if t==k],[p for p,t in zip(pred,source) if t==k])
  meta['by_source'][k]={m:[a[m]['correct'],a[m]['review'],a[m]['unsafe']] for m in ['base','RHXN','union','H','R','X','N']}
 dump(tag+'-structure.json',meta)
 print(tag,[(k,z['correct'],z['review'],z['unsafe'],z['gained'],z['lost']) for k,z in results.items() if k in ('base','R','H','X','N','RHXN','union','noNLI','noRewrite','noHead')])
if __name__=='__main__':
 assert sha(work/'training.json')==load('fit-manifest.json')['training_sha']
 assert sha(work/'inputs.json')==load('evaluation-lock.json')['eval_sha']
 lock=dict(exe=sha(exe),code={str(f):sha(f) for f in [*Path('src').glob('*.rs'),*Path('.').glob('*.py'),Path('PLAN.md'),Path('alternate.json')]})
 for tag in ['main','new']:lock[tag]=predict(tag)
 dump('experiment-lock.json',lock)
 for tag in ['main','new']:score(tag)