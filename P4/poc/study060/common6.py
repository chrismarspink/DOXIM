from pathlib import Path
import os,sys,json,re,hashlib,time,csv,collections,statistics,unicodedata
here=Path(__file__).resolve().parent
poc=here.parent
sys.path.insert(0,str(poc/'promote059'))
import score as ref
work=poc/'local-out'/'p4-060'
work.mkdir(exist_ok=True)
load,dump,sha=ref.load,ref.dump,ref.sha
pack=load(ref.out/'pack.json')
def asset(k):
 p=Path(pack[k]['path']);assert sha(p)==pack[k]['sha256'];return p
def norm(s):return re.sub(r'[^가-힣a-z0-9]+','',unicodedata.normalize('NFKC',s).lower())
def stamp(s):return hashlib.sha256(s.encode()).hexdigest()
def csvfile(f,rs):
 with open(f,'w',encoding='utf-8-sig',newline='') as o:
  w=csv.DictWriter(o,fieldnames=rs[0].keys());w.writeheader();w.writerows(rs)
def session(k):
 import onnxruntime as rt
 cfg=rt.SessionOptions();cfg.intra_op_num_threads=1;cfg.inter_op_num_threads=1
 return rt.InferenceSession(str(asset(k)),sess_options=cfg,providers=['CPUExecutionProvider'])
def tokenizer(k):
 from tokenizers import Tokenizer
 t=Tokenizer.from_file(str(asset(k)));t.no_padding();t.no_truncation();return t
def audit_texts():
 return [s['text'] for tag in ('main','quick','blind','unseen') for s in ref.pick(tag)[0]]
def embeddings(texts,cache,threads=3):
 import numpy as np
 from concurrent.futures import ThreadPoolExecutor
 p=work/(cache+'.npy');m=work/(cache+'-index.json')
 digest=stamp(json.dumps(texts)+pack['sr']['sha256']+pack['srtok']['sha256'])
 if m.exists() and p.exists() and load(m)['digest']==digest and load(m)['sha']==sha(p):return np.load(p)
 net=session('sr');tok=tokenizer('srtok')
 def run(t):
  x=np.array([tok.encode(t).ids],dtype=np.int64)
  assert 2<x.shape[1]<=512
  return net.run(['sentence_embedding'],{'input_ids':x,'attention_mask':np.ones_like(x)})[0][0]
 start=time.perf_counter();V=[]
 with ThreadPoolExecutor(max_workers=threads) as pool:
  for i,v in enumerate(pool.map(run,texts)):
   V.append(v)
   if (i+1)%400==0:print(cache,i+1,round(time.perf_counter()-start,1),flush=True)
 V=np.stack(V);assert V.shape==(len(texts),768) and np.isfinite(V).all()
 np.save(p,V);dump(m,dict(digest=digest,sha=sha(p),seconds=time.perf_counter()-start,n=len(V)))
 return V