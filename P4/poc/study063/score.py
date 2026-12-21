"""Separate from inference. Read labels only after the prediction manifest was sealed."""
from engine import *
from score62 import ids
from intervention import recommendation,shadow
def run():
 lock=load(home/'run-lock.json')
 for fn,h in lock['files'].items():
  path={'weights':out/'linear.npz','binary':exe,'graph':out/'context.json'}.get(fn,home/fn)
  require(h==sha(path),fn)
 for tag,d in lock['batches'].items():
  require(sha(out/(tag+'-pred.json'))==d['sha'],tag)
 tar=ids();table=[];pairs=[];trace=[]
 for tag in lock['batches']:
  z=load(out/(tag+'-pred.json'))
  if tag in tar:
   truth=[t['gold_label']for t in tar[tag]]
   key={i:'R'+t['post_criterion_no'] for i,t in enumerate(tar[tag])if t['post_criterion_no'].isdigit()}
   old=load(build/(tag+'-pred.json'))
  else:
   truth=[t['gold']for t in load(out/(tag+'-answers.json'))];key={}
  assert set(truth)==set('CSO')
  for mode,pred in z['sets'].items():
   heads={'frozen':[x['grade']for x in z['frozen']]}
   if tag in tar:heads['probe']=[shadow(r,recommendation(r)['probe']) for r in old]
   heads.update({k:[p['arm'][k][0] for p in pred]for k in pred[0]['arm']})
   assert len(truth)==len(pred)
   for k,picks in heads.items():
    c=Counter(zip(truth,picks,strict=True))
    right=sum(c[l,l] for l in 'CSO');u=c['C','O']+c['S','O'];over=c['O','C']+c['O','S'];mix=c['C','S']+c['S','C']
    rev=picks.count('REVIEW');n=len(truth)
    assert right+u+over+mix+rev==n
    def hit(at):
     if k not in pred[0]['ids'] or not key:return None
     return sum(val in pred[i]['ids'][k][:at]for i,val in key.items())
    table.append(dict(tag=tag,mode=mode,model=k,n=n,right=right,pct=round(right/n*100,2),unsafe=u,ctoo=c['C','O'],stoo=c['S','O'],excess=over,mix=mix,review=rev,refs=len(key),top1=hit(1),top3=hit(3),true_C=c['C','C'],true_S=c['S','S'],true_O=c['O','O']))
   def pair(arm1,arm2,a,b):
    f=Counter((t==p,t==q)for t,p,q in zip(truth,a,b,strict=True))
    pairs.append(dict(tag=tag,mode=mode,before=arm1,after=arm2,improved=f[False,True],worse=f[True,False],changes=sum(x!=y for x,y in zip(a,b)),new_unsafe=sum(t!='O' and p!='O' and q=='O'for t,p,q in zip(truth,a,b)),caught=sum(t!='O' and p=='O' and q!='O'for t,p,q in zip(truth,a,b))))
   for a,b in [('frozen','D'),('A','B'),('A','D'),('B','C'),('C','D'),('shuffled','D'),('rewired','D')]:
    pair(a,b,heads[a],heads[b])
   if mode!='inferred':
    for k in ('B','C','D'):pair('inferred'+k,k,[x['arm'][k][0]for x in z['sets']['inferred']],heads[k])
   for i,t in enumerate(truth):
    trace.append(dict(tag=tag,mode=mode,row=i+1,expected=t,reference=key.get(i,''),**{k:h[i]for k,h in heads.items()},**{'refs_'+k:' '.join(v) for k,v in pred[i]['ids'].items()}))
 for name,rows in [('scores',table),('deltas',pairs),('per-item',trace)]:
  with (home/(name+'.csv')).open('w',encoding='utf-8-sig',newline='')as f:
   w=csv.DictWriter(f,fieldnames=list(rows[0]));w.writeheader();w.writerows(rows)
 for a in table:
  if a['mode']=='inferred' or a['model']=='D':print(*[a[k]for k in 'tag mode model right unsafe excess mix review top3'.split()])
 return table
if __name__=='__main__':run()