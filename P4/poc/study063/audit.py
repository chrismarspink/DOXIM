"""Audit aggregate counts from anonymous predictions with Python >=3.10. No model access."""
import csv
from pathlib import Path
from collections import Counter,defaultdict
base=Path(__file__).resolve().parent
def rows(name):
 with (base/(name+'.csv')).open('r',encoding='utf-8-sig',newline='') as f:return list(csv.DictReader(f))
def check(c,where):
 if not c:raise ValueError(where)
def main():
 groups=defaultdict(list)
 for x in rows('per-item'):groups[x['tag'],x['mode']].append(x)
 scores=rows('scores');keys=set()
 for s in scores:
  g=(s['tag'],s['mode']);k=s['model'];items=groups[g]
  check((*g,k)not in keys,'duplicate row');keys.add((*g,k))
  check([int(x['row'])for x in items]==list(range(1,int(s['n'])+1)),g)
  check(all(x['expected']in ('C','S','O') and x[k]in ('C','S','O','REVIEW')for x in items),k)
  c=Counter((x['expected'],x[k])for x in items)
  values=dict(right=sum(c[t,t]for t in 'CSO'),unsafe=c['C','O']+c['S','O'],excess=c['O','C']+c['O','S'],mix=c['C','S']+c['S','C'],review=sum(c[t,'REVIEW']for t in 'CSO'))
  check(sum(values.values())==len(items),g)
  for key,v in values.items():check(v==int(s[key]),(g,k,key))
  if s['top3']:
   for j in (1,3):
    n=sum(bool(x['reference']) and x['reference'] in x['refs_'+k].split()[:j] for x in items)
    check(n==int(s['top'+str(j)]),(g,k,j))
 expected={(tag,mode,k)for tag in ('new_b','new_c','post300','val300') for mode in (('inferred',)if tag.endswith('300')else ('inferred','given','wrong')) for k in ['A','B','C','D','frozen','shuffled','rewired']+(['probe'] if tag.endswith('300')else [])}
 check(keys==expected,'method coverage')
 print('PASS',len(scores),'score rows,',sum(len(v) for (_,m),v in groups.items()if m=='inferred'),'unique input rows. Does not validate labels or rerun inference.')
if __name__=='__main__':main()