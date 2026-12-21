"""Blind-input replay. No names of test conditions, answer keys or labels passed to either pick function."""
from lab61 import *
import subprocess, onnxruntime as ort
from collections import Counter
exe=poc/'target/release/separate-trial.exe'
tags=['main','new','fresh']
def engine():
 assert load('heads.json')['model_hash']==sha(work/'heads.onnx')
 o=ort.SessionOptions();o.intra_op_num_threads=1;o.inter_op_num_threads=1
 return ort.InferenceSession(str(work/'heads.onnx'),sess_options=o,providers=['CPUExecutionProvider'])
def invoke(tasks):
 p=subprocess.run([str(exe)],input=''.join(json.dumps(q,ensure_ascii=False)+'\n' for q in tasks).encode(),capture_output=True,timeout=40,creationflags=getattr(subprocess,'CREATE_NO_WINDOW',0))
 assert p.returncode==0,p.stderr[:286]
 a=[json.loads(z) for z in p.stdout.splitlines()];assert len(a)==len(tasks)
 return a
def predict(t,net):
 start=time.perf_counter()
 v,x=get(t)
 h=load('heads.json')['strict_threshold']
 scores=np.vstack([net.run(None,{'x':a[None,:]})[0] for a in x])
 w=np.load(work/'heads.npz');assert np.allclose(x@w['W'].T+w['b'],scores,atol=1e-4)
 tasks=[dict(text=r['text'],old=r['raw'][0],rule=r['level'],nli=r['full'],protection=float(p),tier=float(c),open=float(o)-h) for r,(p,c,o) in zip(v,scores)]
 r=invoke(tasks)
 assert r==list(reversed(invoke(tasks[::-1])))
 d=[]
 for i,(a,b) in enumerate(zip(tasks,r)):
  d.append(dict(idx=i,org=v[i]['org'],top=v[i]['rule'],**{k:q for k,q in a.items() if k!='text'},**b))
 if t!='fresh':
  old=load(prior/(t+'-pred.json'))
  bad=[i for i,j in enumerate(d) if j['variants']['base']['grade']!=old[i]['grades']['base']]
  assert not bad,('baseline parity',t,len(bad),bad[:4])
 dump(work/(t+'-pred.json'),d)
 print('parity/reverse OK',t,len(d),round(time.perf_counter()-start,2))
 return dict(output=sha(work/(t+'-pred.json')),rows=len(d),rank=stamp(json.dumps([r['top'] for r in d])))
def key(t):
 if t=='main':return ref.labels()
 if t=='new':
  y=load(prior/'independent-gold.json');return [i['gold'] for i in y],[i['id'] if i['gold']!='O' else '' for i in y]
 y=load(work/'sites-gold.json');return [x['g'] for x in y],[x['rule'] or '' for x in y]
def analyze(y,row):
 output={};keys=list(row[0]['variants'])
 g={k:[a['variants'][k]['grade'] for a in row] for k in keys}
 for k in keys:
  yhat=g[k];s=ref.count(y,yhat);p=[a['variants'][k]['proposal'] for a in row]
  s['precorrect']=ref.count(y,p)['correct']
  s['over']=sum(a=='O' and b in ('C','S') for a,b in zip(y,yhat))
  s['gained']=sum(a!=c and b==c for a,b,c in zip(g['base'],yhat,y))
  s['lost']=sum(a==c and b!=c for a,b,c in zip(g['base'],yhat,y))
  s['new_risk']=sum(a!='O' and b=='O' and c!='O' for a,b,c in zip(g['base'],yhat,y))
  s['avoided']=sum(a=='O' and b!='O' and c!='O' for a,b,c in zip(g['base'],yhat,y))
  s['guard_changed']=sum(a!=b for a,b in zip(p,yhat))
  s['guard_rescues']=sum(a=='O' and b!='O' and c!='O' for a,b,c in zip(p,yhat,y))
  s['relation_basis']=sum(a['variants'][k]['basis']=='RuleSupported' for a in row)
  s['tier_correct']=sum(a==b and a in ('C','S') for a,b in zip(yhat,y))
  output[k]=s
 return output
def matched(y,row):
 p=[(t,x['variants']['codex']['grade'],x['variants']['fable']['grade']) for t,x in zip(y,row)]
 return dict(same=sum(a==b for _,a,b in p),both_correct=sum(g==a==b for g,a,b in p),both_miss=sum(a!=g and b!=g for g,a,b in p),only_codex=sum(a==g and b!=g for g,a,b in p),only_fable=sum(b==g and a!=g for g,a,b in p))
def score(tag):
 y,ids=key(tag);row=load(work/(tag+'-pred.json'))
 assert len(y)==len(row)
 s=analyze(y,row)
 detail=[];cases=[]
 for i,(g,x) in enumerate(zip(y,row)):
  d=dict(id=i,gold=g,applicable=ids[i],**{k:v for k,v in x.items() if k not in ('variants','idx')})
  for k,v in x['variants'].items():
   d[k]=v['grade']
   if k in ('codex','fable'):d[k+'_basis']=v['basis'];d[k+'_pre']=v['proposal']
  detail.append(d)
  if d['codex']!=d['fable']:cases.append(d)
 csvfile(tag+'-trace.csv',detail)
 if cases:csvfile(tag+'-diff.csv',cases)
 csvfile(tag+'-metrics.csv',[dict(arm=k,**{a:b for a,b in m.items() if not isinstance(b,dict)}) for k,m in s.items()])
 print(tag,[(k,s[k]['correct'],s[k]['unsafe'],s[k]['O_ok'],s[k]['review']) for k in ['base','protect','open','both','independent','document','safe','codex','fable']])
 print(matched(y,row))
 diag=dict(paired=matched(y,row),by_grade=Counter(y),rank_correct=sum(x['top']==k for x,k in zip(row,ids) if k),summary=s,subgroups={})
 if tag=='fresh':
  v=json.loads(load('review/labels.json')['result'].strip().replace('```json','').replace('```',''))
  assert [j[0] for j in v]==list(range(72))
  assert all(a['text'] in load('review/labels.json')['prompt'] for a in load(work/'sites-input.json'))
  targets={f'site-{i}':[j for j,z in enumerate(load(work/'sites-gold.json')) if z['org']==i] for i in range(3)}
  targets['agreement']=[i for i,x in enumerate(v) if x[1]==y[i]]
  diag['disagreed']=[i for i,x in enumerate(v) if x[1]!=y[i]]
  print('audit',len(targets['agreement']))
 else:
  targets={'wrong_top_on_protected':[i for i,a in enumerate(row) if y[i]!='O' and ids[i]!=a['top']]}
 for name,I in targets.items():
  if I:diag['subgroups'][name]=analyze([y[i] for i in I],[row[i] for i in I])
 dump(tag+'-scores.json',diag)
def run():
 assert all(sha(f)==x for f,x in load('locked.json').items())
 assert Path('src/fable.rs').read_text(encoding='utf8')==load('review/function.json')['result'].strip().removeprefix('```rust').removesuffix('```').strip()
 net=engine()
 out={t:predict(t,net) for t in tags}
 dump('run-lock.json',dict(trial=sha(exe),head=sha(work/'heads.onnx'),scripts={str(f):sha(f) for f in Path('.').glob('*.py')},predictions=out))
 for t in tags:score(t)
if __name__=='__main__':run()