"""Short text research module. No scoring keys, requester features or official guide grades."""
from catalog import *
import re,time,subprocess
from corpus import normal,train,tokenizer,util,asset,prior
from search import grade_only,top,matchinfo
import numpy as np
from sklearn.linear_model import LogisticRegression
from sklearn.feature_extraction.text import TfidfVectorizer
from sklearn.preprocessing import normalize
from threadpoolctl import threadpool_limits
import onnxruntime
threadlimit=threadpool_limits(limits=1)
exe=poc/'target/release/postal-context.exe'
def rust(requests):
 r=subprocess.run([str(exe)],input=''.join(json.dumps(q,ensure_ascii=False)+'\n'for q in requests).encode(),capture_output=True,timeout=30,check=True,creationflags=getattr(subprocess,'CREATE_NO_WINDOW',0))
 response=[json.loads(y) for y in r.stdout.splitlines()]
 assert len(response)==len(requests)
 return response
def vectors(texts):
 net=util.session('sr');tok=tokenizer('srtok')
 result=[]
 for t in texts:
  ids=tok.encode(t).ids
  if not t.strip() or not 2<len(ids)<=512:raise ValueError("complete short text required")
  a=np.asarray([ids],dtype='int64')
  result.append(net.run(['sentence_embedding'],dict(input_ids=a,attention_mask=np.ones_like(a)))[0][0])
 return np.stack(result)
def read(tag):
 doc=out/(tag+'.json')
 require(sha(doc)==load(home/'inputs.json')[tag]['sha'],'tampered input')
 return load(doc)
def mat(x):return normalize(x,axis=1,norm='l2').astype('f')
def charfit(s):
 v=TfidfVectorizer(analyzer='char',ngram_range=(2,4),sublinear_tf=True,dtype=np.float32)
 M=v.fit_transform(s);return lambda docs:(v.transform(docs)@M.T).toarray()
def vecfit(texts):
 V=normal(vectors(texts));return lambda x:normal(x)@V.T
def tags(t):return t[:1]
class Engine:
 def __init__(self):
  self.g=g=catalog()
  self.rs=rs=['R'+str(i+1)for i in range(235)]
  self.titles=tasks=[n for n,d in g.nodes(data=True) if d['kind']=='task']
  self.groups=group=[n for n,d in g.nodes(data=True) if d['kind']=='concept']
  self.aux=aux=[n for n,d in g.nodes(data=True) if d['kind']in('brm_entry','local_job')]
  self.choices=[g.nodes[n]['text'] for n in tasks]
  self.duty=charfit(self.choices)
  self.criteria=charfit([g.nodes[n]['subject']for n in rs])
  self.area=charfit([g.nodes[n]['title']for n in aux])
  self.concepts={n:{g[x][n]['role']:re.compile(g.nodes[x]['rx'],re.I)for x in g.predecessors(n)}for n in group}
  def adj(a,b):return np.array([[g.has_edge(u,v) for v in b] for u in a],dtype='f')
  self.J=adj(tasks,rs);self.A=adj(aux,rs);self.L=adj(rs,['FOI-'+str(i) for i in range(1,9)])
  self.P=adj(group,rs)
  self.shuffle=np.random.default_rng(63).permutation(235)
  self.tasks={n:list(g.successors(n))for n in aux}
  self.models={}
 def features(self,docs,X,jobs=None,controls=False):
  D=self.duty(docs);R=self.criteria(docs);T=self.area(docs)
  if jobs is not None:
   for i,j in enumerate(jobs):
    if j:
     require(j in self.choices,'unknown task')
     D[i]=0;D[i,self.choices.index(j)]=1.
  signs=np.zeros((len(docs),len(self.groups)*2),dtype='f')
  for i,t in enumerate(docs):
   yes,no,_=matchinfo(t,self.concepts)
   for k,xs in enumerate((yes,no)):
    for x in xs:signs[i,self.groups.index(x)+len(self.groups)*k]=1
  A=normal(X);B=np.column_stack([A,mat(D)])
  C=np.column_stack([B,mat(R)])
  path_score=D@self.J
  def joined(order):
   # A topic alone is never a verified law or grade.
   generic=T@self.A[:,order]
   J=path_score[:,order]
   confirm=signs[:,:len(self.groups)]@self.P[:,order]
   contrast=signs[:,len(self.groups):]@self.P[:,order]
   sim=(J+R+generic+confirm)/(1+contrast)
   supports=sim@self.L[order,:]
   # Retain content and expose conflicts as separate signals. No suppression of document-level detections.
   return np.column_stack([C,mat(supports),mat(J*R),mat(generic*R),mat(confirm),mat(contrast)]),sim
  Dall,score=joined(np.arange(235))
  F=dict(A=A,B=B,C=C,D=Dall)
  if controls:F['shuffled']=joined(self.shuffle)[0]
  return F,dict(B=path_score,C=path_score+R,D=score),D
 def fit(self):
  texts=[x['model_input_text']for x in train()]
  y=[x['primary_rule'] for x in train()]
  assert set(y)=={'C1','C2','C3','C4','S5','S6','S7','S8','SLOG','O'}
  require(sha(build/'train.npy')==load(build/'train-index.json')['sha'] and load(build/'train-index.json')['digest']==util.stamp(json.dumps(texts)+util.pack['sr']['sha256']+util.pack['srtok']['sha256']),'wrong training embedding order')
  x=np.load(build/'train.npy')
  F,_,_=self.features(texts,x,controls=True)
  for name,u in F.items():
   m=LogisticRegression(max_iter=1000,random_state=63).fit(u,y)
   self.models[name]=(m.coef_,m.intercept_,m.classes_)
  self.save()
 def save(self):
  d={k+'_'+z:v for k,t in self.models.items()for z,v in zip(['w','b','c'],t)}
  np.savez_compressed(out/'linear.npz',**d)
 def restore(self):
  with np.load(out/'linear.npz',allow_pickle=False)as a:
   for k in ('A','B','C','D','shuffled'):
    self.models[k]=tuple(a[k+'_'+z]for z in ('w','b','c'))
 def results(self,docs,X,jobs=None):
  F,d,U=self.features(docs,X,jobs,controls=True)
  def infer(k,v):
   w,b,labels=self.models[k]
   return labels[np.argmax(v@w.T+b,axis=1)].tolist()
  pred={k:infer(k,f)for k,f in F.items()}
  # Additional placebo uses proper weights, but replaces the graph relationships for inference only.
  pred['rewired']=infer('D',F['shuffled'])
  pick={}
  for k,s in d.items():
   rank=top(s,3)
   pick[k]=[[self.rs[j]for j in row if s[i,j]>0]for i,row in enumerate(rank)]
  return [dict(arm={k:v[i]for k,v in pred.items()},ids={k:v[i]for k,v in pick.items()},topic=self.choices[int(u.argmax())]if u.max()>0 else None,
   score=float(u.max())) for i,u in enumerate(U)]
def request(content,**over):
 q=dict(agency=org,content=content,reference=None,origin='missing',complete=True,conflict=False,combined_risk=False,applicable=None,allow_up=False,allow_down=False,public_scope_checked=False,residual_checked=False,evidence_id=None)
 q.update(over);return q
if __name__=='__main__':
 t=time.perf_counter();m=Engine();m.fit()
 print('fit',round(time.perf_counter()-t,2),[t[0].shape for t in m.models.values()])