from pathlib import Path
import sys,os,json,time,numpy as np,collections
here=Path(__file__).resolve().parent
sys.path.insert(0,str(here.parent/'study060'))
from common6 import load,dump,ref,sha,work as prior,asset,tokenizer,session,stamp,norm,csvfile,poc
import common6 as util
work=prior.parent/'p4-061'/'sealed'
work.mkdir(exist_ok=True)
def embed(xs,tag): 
 old=util.work
 try: 
  util.work=work
  return util.embeddings(xs,tag,3)
 finally:util.work=old
def generated(f):
 s=load(here/'sealed'/'generated'/f)['txt'];return json.loads(s[s.index('['):s.rindex(']')+1])
def scorehead(V):
 h=load(asset('sr').with_name('head.json'))['grade_head']
 return np.asarray(h['labels'])[(V@np.array(h['coef'],dtype='f').T+np.array(h['intercept'],dtype='f')).argmax(1)]
def code(p):
 return ''.join('ENX'[int(np.argmax(a))] for a in p)
def make():
 from concurrent.futures import ThreadPoolExecutor
 import threading
 sites=load('sealed/sites.json');claims=load('sealed/claims.json')
 records=[];bank=[]
 for i,k in enumerate('abc'):
  src=generated(k+'-test-'+'0'+'.json')
  name=sites[i][0];assert len(src)==6 and sorted(int(r[0]) for r in src)==list(range(6))
  for j,kinds in enumerate(sites[i][1:]):
   lvl="C" if j<3 else "S";kid=f'T{i}-{j}'
   bank.append(dict(org=name,id=kid,text=kinds,grade=lvl,h=claims[i][j]))
  for row in src:
   assert len(row)==5
   j=int(row[0])
   for n,t in enumerate(row[1:]):
    assert type(t)==str and len(norm(t))>=10
    g=('C' if j<3 else 'S') if n<2 else 'O'
    records.append((dict(text=t,site=name),dict(g=g,org=i,rule=f'T{i}-{j}' if n<2 else None)))
 records.sort(key=lambda z:stamp('P061'+z[0]['text']))
 assert len(set(norm(x['text']) for x,_ in records))==72
 assert not set(norm(x['text']) for x,_ in records)&set(norm(x['text']) for x in load(prior/'inputs.json'))
 dump(work/'sites-gold.json',[g for _,g in records]);dump(work/'sites-input.json',[t for t,_ in records])
 dump('sealed/new-rulebook.json',bank)
 xs=[t['text'] for t,_ in records]
 V=embed(xs+[v['text'] for v in bank],'new-site')
 raw=scorehead(V[:72]);Q=V/np.linalg.norm(V,axis=1,keepdims=True)
 net=session('nli');tls=threading.local()
 def infer(i):
  d=records[i][0];x=Q[i]
  if not hasattr(tls,'tok'):tls.tok=tokenizer('nlitok')
  elig=[j for j,z in enumerate(bank) if z['org']==d['site']]
  # Float32 dot product and deterministic ties. Scope is supplied, not inferred from labels.
  best=max(elig,key=lambda j:float(x@Q[72+j]));r=bank[best]
  sc=[]
  for h in r['h']:
   a=np.array([tls.tok.encode(d['text'],h).ids],dtype=np.int64)
   assert 4<=a.shape[1]<=510
   y=net.run(['logits'],dict(input_ids=a,attention_mask=np.ones_like(a)))[0][0]
   v=np.exp(y-y.max());sc.append((v/v.sum()).tolist())
  return dict(idx=i,org=d['site'],text=d['text'],raw=[str(raw[i])],rule=r['id'],level=r['grade'],cos=float(x@Q[72+best]),full=code(sc),scores=sc)
 with ThreadPoolExecutor(max_workers=3) as pool:views=list(pool.map(infer,range(72)))
 dump(work/'new-views.json',views)
 print('frozen',len(views),len(bank),sha(work/'sites-input.json')[:12])
def get(tag):
 if tag=='fresh':
  r=load(work/'new-views.json');x=np.load(work/'new-site.npy')[:72]
 else:
  r=load(prior/('views-'+tag+'.json'));a=load(prior/('relations-'+tag+'.json'));m=prior/f'views{len(r)}.npy'
  assert sha(m)==load(m.with_name(m.stem+'-index.json'))['sha']
  x=np.load(m)[:len(r)]
  for j,b in zip(r,a,strict=True):
   assert j['idx']==b['idx'] and j['rule']==b['rule'] and b['full']==code(b['base_scores'])
   j['full']=b['full']
 assert [z['raw'][0] for z in r]==scorehead(x).tolist()
 return r,x
if __name__=='__main__':make()