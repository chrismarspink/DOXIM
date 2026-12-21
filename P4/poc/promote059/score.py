"""Paired metrics. Read answer sheets only after each model has produced all responses."""
from run import *
from collections import Counter
import csv,math

def group_defs():
 return [('reg900',0,900),('extra48',900,948),('challenge24',948,972),('later24',972,996),('new24',996,1020),('pooled',0,1020)]
def labels():
 allref=load(work/'p4-048/exam-truth.json')+load(work/'p4-052/holdout-truth.json')
 g=[x['gold'] for x in allref]
 ids=[str(x['applicable']) if x['gold']!='O' else '' for x in allref]
 for p in (base/'study053/review/challenge.json',base/'ai-adapter/review/blind.json',base/'nli055/review/new24.json'):
  r=challenge(p);assert len(r)==24
  assert Counter(x[1] for x in r)=={'C':8,'S':8,'O':8}
  g.extend([x[1] for x in r]);ids.extend([str(x[-2] if len(x)==4 else x[0]) if x[1]!='O' else '' for x in r])
 assert len(g)==1020
 return g,ids
def count(g,y):
 n=len(y)
 correct=sum(a==b for a,b in zip(g,y));review=y.count('REVIEW')
 clo=sum(a=='C' and b=='O' for a,b in zip(g,y));slo=sum(a=='S' and b=='O' for a,b in zip(g,y))
 n_protected=sum(x!='O' for x in g)
 return dict(n=n,protected=n_protected,correct=correct,pct=round(100*correct/n,2),review=review,review_pct=round(100*review/n,2),wrong=n-correct-review,auto_correct_pct=round(100*correct/(n-review),2) if n>review else None,
             C_O=clo,S_O=slo,unsafe=clo+slo,unsafe_pct=round(100*(clo+slo)/n_protected,2),
             C_S=sum(a=='C' and b=='S' for a,b in zip(g,y)),O_ok=sum(a==b=='O' for a,b in zip(g,y)),matrix={a:dict(Counter(x for x,b in zip(y,g) if b==a)) for a in 'CSO'})
def speed(t):
 return dict(median_ms=round(statistics.median(t),2),p95_ms=round(sorted(t)[math.ceil(.95*len(t))-1],2),mean_ms=round(statistics.mean(t),2),total_s=round(sum(t)/1000,3))

def read(folder,mode):
 z=load(folder/(mode+'.json'))
 t=[json.loads(line) for line in (folder/(mode+'.jsonl')).read_text().splitlines()][z['warmup']:]
 assert len(z['replies'])==len(t)==len(z['ms'])
 assert all(j['request_id']==r['id'] and j['coverage']=='COMPLETE' and j['ontology']['status']=='CHECKED' for j,r in zip(z['replies'],t))
 return z,t

def detail(row):
 if not row['pair']:return []
 return [p.index(max(p)) for p in row['pair']]

def supports(k,j):
 if not j:return False
 assert len(j)==3
 a,b,c=j
 return dict(review=False,strict=j==[0,0,0],paired=b==0 and (a==0 or c==0) and 2 not in j,alert=b==0 and (a==0 or c==0),single=0 in j and 2 not in j)[k]

def table(tag):
 a,t=read(out/tag,'strict')
 assert a['exe']==sha(exe)
 if tag=='main':
  g,ids=labels()
 else:
  f=fresh() if tag=='quick' else extra(tag)
  g=[x[1] for x in f];ids=[str(x[0]) if x[1]!='O' else '' for x in f]
  assert len(g)==24 and Counter(g)=={'C':8,'S':8,'O':8}
  if tag=='unseen':
   assert all(Counter(y[1] for y in f if int(y[0])==n)=={('S' if n%2 else 'C'):2,'O':1} for n in range(8))
   prior={z['text'] for b in ('quick','main','blind') for z in pick(b)[0]}
   assert all(q[-1] not in prior for q in f)
 assert len(t)==len(g)
 v={k:[r['variants'][k] for r in t] for k in modes}
 if tag!='unseen':
  old,z=read(work/'p4-058'/tag,'split-o')
  assert len(z)==len(t)
  assert v['review']==[r['grade'] for r in old['replies']]
  for j,r in enumerate(t):
   assert all(r[k]==z[j][k] for k in ('raw','direct','id','top','initial','cos','level','parent','pair'))
   assert old['replies'][j]['ontology']==a['replies'][j]['ontology']
   assert old['replies'][j]['versions']['model']==a['replies'][j]['versions']['model']
 rows=[];changes=[]
 for j,r in enumerate(t):
  p=detail(r)
  assert len(p)==(3 if r['initial']=='O' else 0)
  orig=v['review'][j]
  for k in modes:
   now=v[k][j]
   assert now in ('C','S','O','REVIEW')
   if now!=orig:
    assert orig in ('REVIEW','O') and r['initial']=='O' and now==r['level'] and supports(k,p)
    changes.append(dict(cohort=tag,id=j,gold=g[j],arm=k,old=orig,new=now,hit=g[j]==now,rule=r['top'],status=''.join('ENC'[q] for q in p)))
   if orig in ('C','S'):assert now==orig
  final=a['replies'][j]
  assert v['strict'][j]==final['grade']
  if v['strict'][j]!=orig:
   assert 'NLI_O_UPGRADED' in final['reasons']
   assert any(e['rule_id']=='LAB_NLI/'+r['top'] and e['level']==final['grade'] and e['relation']=='APPLIES' for e in final['evidence'])
  rec=dict(id=j,gold=g[j],first=r['initial'],gold_rule=ids[j],top=r['top'],top_grade=r['level'],**r['variants'],ms=round(a['ms'][j],3))
  for i,ax in enumerate(('target','detail','state')):
   rec[ax]='ENC'[p[i]] if p else ''
   rec[ax+'_support']=r['pair'][i][0] if p else ''
  rows.append(rec)
 def save(file,data):
  with open(file,'w',encoding='utf-8-sig',newline='') as st:
   w=csv.DictWriter(st,fieldnames=list(data[0]));w.writeheader();w.writerows(data)
 save(tag+'.csv',rows)
 if changes:save(tag+'-changes.csv',changes)
 report={}
 for k in modes:
  stats=count(g,v[k])
  c=[x for x in changes if x['arm']==k]
  stats['upgrades']=len(c)
  stats['good_upgrades']=sum(x['hit'] for x in c)
  stats['bad_upgrades']=len(c)-stats['good_upgrades']
  stats['lost_correct']=sum(x['old']==x['gold'] for x in c)
  stats['overprotection']=sum(s=='O' and p in ['C','S'] for s,p in zip(g,v[k]))
  stats['unsafe_ids']=[i for i in range(len(g)) if g[i]!='O' and v[k][i]=='O']
  stats['review_to_wrong']=sum(x['old']=='REVIEW' and not x['hit'] for x in c)
  stats['ids']=[x['id'] for x in c]
  stats['upgraded_from_unsafe']=sum(x['old']=='O' and x['gold']!='O' for x in c)
  if tag=='main':
   stats['by_group']={n:count(g[l:h],v[k][l:h]) for n,l,h in group_defs() if n!='pooled'}
  report[k]=stats
 report['profile']=dict(speed=speed(a['ms']),nli_docs=sum(bool(x['pair']) for x in t),peak_mib=round(a['peak_wset']/2**20,2),cold_ms=round(a['cold_ms'],2),o_speed=speed([ms for ms,x in zip(a['ms'],t) if x['pair']]))
 print(tag,[(k,*[report[k][key] for key in ('correct','review','unsafe','good_upgrades','bad_upgrades','lost_correct')]) for k in modes])
 dump(tag+'-scores.json',report)
 return report
if __name__=='__main__':
 for tag in sys.argv[1:]:table(tag)