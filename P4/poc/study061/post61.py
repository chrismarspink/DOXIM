from pathlib import Path
import json,csv,collections
import os
d=Path(os.environ['P4_POSTAL_ROOT'])
pkg=next(q for q in d.glob('*Clean_3000*') if q.is_dir())
def f(p): return next(pkg.rglob(p))
def rd(p):return list(csv.DictReader(f(p).open('r',encoding='utf-8-sig',newline='')))
from lab61 import *
from concurrent.futures import ThreadPoolExecutor
from collections import Counter
import re,openpyxl,sqlite3,threading
out=work/'post';out.mkdir(exist_ok=True)
site='우정사업본부'
def make():
 xlsx=next(d.glob('우정*비공개*xlsx'))
 w=openpyxl.load_workbook(xlsx,read_only=True,data_only=True)
 cells=list(w.active.values)[2:]
 den=rd('*정규화*.csv');assert len(den)==len(cells)==235
 conn=sqlite3.connect((prior.parent/'p4-043/DOXIM-P4-043.sqlite').resolve().as_uri()+'?mode=ro',uri=True)
 questions={k:dict(article=a,anchor=f,object=o,action=v,condition=c,exception=e) for k,a,f,o,v,c,e in conn.execute("select id,article_id,anchor,object,action,condition,exception_review from question where id like 'FOI-%'")}
 assert len(questions)==8
 bank=[]
 for n,(x,u) in enumerate(zip(cells,den),1):
  assert int(u['no'])==n and all(norm(str(a))==norm(b) for a,b in zip(x[:5],u.values(),strict=True))
  task=u['unit_task'].strip();sub=u['nonpublic_info'].strip()
  paths=re.findall('제([1-8])호',u['clauses']);assert paths
  bank.append(dict(id=str(n),org=site,department=u['department'],task=task,subject=sub,text=task+' '+sub,path=paths,links=['FOI-'+v for v in paths],grade='C' if any(v in '1234' for v in paths) else 'S',source_row=n+2))
 assert len(set(r['id'] for r in bank))==235
 info=dict(org=site,version='study061-offline-test',source=xlsx.name,sha256=sha(xlsx),sheet=w.active.title,csv=sha(f('*정규화*.csv')),questions=questions,grade_origin='P4 hypothesis045 graph.level, experimental only',rules=bank)
 dump(out/'post-ontology.json',info)
 print('indexed',len(bank),Counter(r['grade'] for r in bank),sum(len(r['path'])for r in bank),len(set(r['department']for r in bank)))
def inputs():
 q=rd('*BLIND_INPUT*csv');assert len(q)==len(set(r['doc_id'] for r in q))==300
 return [r['model_input_text'] for r in q]
def encode(xs,tag):
 old=util.work;util.work=out
 try:return util.embeddings(xs,tag,3)
 finally:util.work=old
def vector(wide=False):
 brief=inputs();bank=load(out/'post-ontology.json')['rules']
 if wide:
  bg=load(prior.parent/'p4-045/index.json')['nodes']
  assert len(bg)==8170
  # Split only over-limit background rules into non-overlapping slices, no discarded characters.
  tok=tokenizer('srtok')
  def split(t):
   if len(tok.encode(t).ids)<=512:return [t]
   pos=t.rfind(' ',len(t)//3,2*len(t)//3)
   if pos<0:pos=len(t)//2
   return split(t[:pos])+split(t[pos:])
  chunks=[split(v['text']) for v in bg]
  assert all(''.join(c)==q['text'] for c,q in zip(chunks,bg))
  vecs=encode([t for c in chunks for t in c],'others')
  j=0;outvec=[]
  for c in chunks:
   outvec.append(vecs[j] if len(c)==1 else np.average(vecs[j:j+len(c)],axis=0,weights=[len(t) for t in c]))
   j+=len(c)
  return np.array(outvec,dtype='f')
 return encode(brief+[r['text'] for r in bank],'postal')
def lookup(wide=False):
 q=inputs();rules=load(out/'post-ontology.json')['rules']
 m=vector()
 if wide:
  rules+=load(prior.parent/'p4-045/index.json')['nodes']
  m=np.concatenate([m,vector(True)])
 raw=scorehead(m[:300]);m=m/np.linalg.norm(m,axis=1,keepdims=True)
 z=m[:300]@m[300:].T
 order=np.argsort(-z,axis=1,kind='stable')[:,:10];arr=[]
 for i,idx in enumerate(order):
  neighbors=[]
  for j in idx:
   r=rules[j]
   neighbors.append(dict(org=r['org'],id=str(r['id']),cos=float(z[i,j]),level=r['grade']))
  r=rules[idx[0]]
  arr.append(dict(idx=i,org=site,raw=[str(raw[i])],rank=neighbors,rule=neighbors[0]['id'],level=r['grade'],selected=r))
 return arr
def conditions(r):
 # Generic probes for the same three slots; they do not rewrite text or claim legal validity.
 qs=load(out/'post-ontology.json')['questions']
 about=r['text'][:-len(r['subject'])].strip() or r['subject']
 condition=' 또는 '.join(qs['FOI-'+k]['condition'].rstrip('?.') for k in r['path'])
 return [about+' 업무에 관한 문서다.', '이 문서에 다음 세부 정보가 들어 있다. '+r['subject'], condition+'?']
def compute(wide=False):
 a=lookup(wide);text=inputs()
 base=load(out/'scoped.json') if wide else None
 selected=[i for i,r in enumerate(a) if not wide or r['rank'][0]['org']!=site];print('NLI required',len(selected))
 for i,r in enumerate(a):
  if i not in selected:
   assert r['rule']==base[i]['rule'];r['full']=base[i]['full']
 net=session('nli');tls=threading.local()
 def run(i):
  if not hasattr(tls,'tok'):tls.tok=tokenizer('nlitok')
  logits=[]
  for h in conditions(a[i]['selected']):
   ids=np.array([tls.tok.encode(text[i],h).ids],dtype=np.int64)
   assert 4<=ids.shape[1]<=510
   v=net.run(['logits'],dict(input_ids=ids,attention_mask=np.ones_like(ids)))[0][0]
   assert np.isfinite(v).all()
   logits.append(v)
  return code(logits)
 start=time.perf_counter()
 with ThreadPoolExecutor(max_workers=3) as pool:
  for j,(i,co) in enumerate(zip(selected,pool.map(run,selected))):
   a[i]['full']=co
   if j%100==99:print('done',j+1,round(time.perf_counter()-start,2))
 dump(out/('wide.json' if wide else 'scoped.json'),a)
 print('done, all',len(a),round(time.perf_counter()-start,2))
if __name__=='__main__':
 if 'wide' in sys.argv:compute(True)
 elif 'bg' in sys.argv:vector(True)
 else:make();compute()