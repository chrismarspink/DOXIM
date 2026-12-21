"""Extract inputs only for execution. Gold is a separate file used at scoring time."""
from common6 import *
import numpy as np
from collections import Counter,defaultdict
def decode(f):
 v=load(f)['txt'];return json.loads(v[v.find('['):v.rfind(']')+1])
def getset():
 old=ref.docs();new=[];truth=[];providers=[]
 for ch in 'abc':
  file=Path('generated')/(ch+('-test-0.json' if ch=='c' else '-test-1.json'))
  b=decode(file)
  assert len(b)==24 and Counter(g for j,g,t in b)==dict(C=8,S=8,O=8)
  assert all(Counter(g for k,g,t in b if int(k)==i)=={('S' if i%2 else 'C'):2,'O':1} for i in range(8))
  providers.append(load(file)['meta'])
  for j,g,t in b:
   new.append(dict(text=t,site='challenge'));truth.append(dict(gold=g,source=ch,id=str(j)))
 y=set(norm(x) for x in audit_texts());train=set(norm(q['text']) for q in load(work/'training.json'))
 assert len(set(norm(x['text']) for x in new))==72
 assert not (set(norm(x['text']) for x in new)&(y|train))
 def sh(s):return {s[i:i+24] for i in range(len(s)-23)}
 overlap=set().union(*(sh(s) for s in train)) & set().union(*(sh(norm(j['text'])) for j in new))
 assert len(old)==1020
 dump(work/'independent-gold.json',truth)
 rows=old+new
 dump(work/'inputs.json',rows);dump('evaluation-lock.json',dict(eval_sha=sha(work/'inputs.json'),gold_sha=sha(work/'independent-gold.json'),new=len(new),old=len(old),normalized_train_overlap=0,shared24grams=len(overlap),sources=providers))
 return rows
def unit(x):
 return x/np.linalg.norm(x,axis=1,keepdims=True)
def classes(X):
 orig=load(asset('sr').with_name('head.json'))['grade_head'];assert orig['labels']==list('COS')
 new=np.load(work/'srhead.npz')
 H=[(np.array(orig['coef'],dtype='f'),np.array(orig['intercept'],dtype='f')),(new['W'],new['b'])]
 out=[]
 for w,b in H:
  l=X@w.T + b
  out.append(['COS'[k] for k in np.argmax(l,axis=1)])
 return list(zip(*out))
def segments(t):
 # retain every character in the original. Only supplemental views can be shorter.
 ranges=[];i=0
 for m in re.finditer(r'(?<=[?!。])\s*|(?<=[.,;])\s+|\n+',t):
  if m.end()>i:ranges.append((i,m.end()));i=m.end()
 if i<len(t):ranges.append((i,len(t)))
 assert ''.join(t[x:y] for x,y in ranges)==t
 return [(x,y) for x,y in ranges if len(norm(t[x:y]))>=8] if len(ranges)>1 else []
def main():
 rows=ref.docs() if 'first' in sys.argv else getset()[1020:];bank=load(asset('ontology'))['rules'];rules=defaultdict(list)
 for i,k in enumerate(bank):rules[k['org']].append(i)
 spans=[segments(d['text']) for d in rows]
 docs=[r['text'] for r in rows];R=[x['text'] for x in bank]
 pieces=[d['text'][a:b].strip() for d,ss in zip(rows,spans) for a,b in ss]
 texts=list(dict.fromkeys(docs+R+pieces));index={t:i for i,t in enumerate(texts)}
 main_n=len(rows); V=embeddings(texts,'views'+str(main_n),3);scores=classes(V);V=unit(V)
 rulemat=V[[index[t] for t in R]]
 def lookup(t,inds):
  j=index[t];ix=inds[np.argmax(rulemat[inds]@V[j])]
  return ix,scores[j],float(rulemat[ix]@V[j])
 selected=[]
 for i,(d,ss) in enumerate(zip(rows,spans)):
  t=d['text'];inds=rules[d['site']]
  k,heads,sim=lookup(t,inds);rule=bank[k];rel=[]
  for a,b in ss:
   si,sp,sim2=lookup(t[a:b].strip(),inds)
   if k==si:rel.append(dict(start=a,end=b,heads=sp,cos=sim2))
  top=max(rel,key=lambda r:r['cos']) if rel else None
  selected.append(dict(idx=i,org=d['site'],text=t,raw=heads,rule=rule['id'],level=rule['grade'],cos=sim,span=top))
 dump(work/('views-main.json' if 'first' in sys.argv else 'views-new.json'),selected)
 _,old=ref.read(ref.out/'main','strict')
 if 'first' in sys.argv:assert all(x['rule']==z['top'] and x['raw'][0]==z['raw'] for x,z in zip(selected,old))
 print('views',len(texts),'segments',len(pieces),'eligible',sum(q['span'] is not None for q in selected),'baseline parity',len(old))
if __name__=='__main__':main()