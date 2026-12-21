"""Independent path comparison with the frozen relation head and runtime pairing."""
from score import *
def run():
 s=rows(Path('comparison.csv'))
 assert len(s)==2*3*972
 ref=load(tmp/'p4-052/reg-signals.json')
 outcome={}
 for m,k in models.items():
  col=[]
  for v,folder in [('1.29',out/'live'),('1.30',out/'v130/live')]:
   rs=[r for r in s if r['runtime']==v and r['model']==m and r['group']=='reg']
   assert len(rs)==900
   col.append(rs)
   audit=[json.loads(q) for q in (folder/(m+'-audit.jsonl')).read_text().splitlines()]
   dif=[abs(w['apply']-row['pair'][0]) for x,row in zip(ref,audit) for w in x['candidates'] if str(w['id'])==row['top']]
   supported=sum(x['expected']==x['probe'] and x['grade']=='REVIEW' for x in rs)
   rankmiss=sum(x['expected'] in ['C','S'] and x['grade']=='O' and x['top']==x['expected_rule'] for x in rs)
   a=load(folder/(m+'.json'))
   # Post hoc diagnosis only: count whether the proposed grade receives an exact criterion match.
   controls=[r['probe'] if r['initial'] in ['C','S'] else r['grade'] for r in rs]
   outcome.setdefault(k,{})[v]=dict(pair_matches=len(dif),max_pair_delta=max(dif),over_1e_5=sum(x>1e-5 for x in dif),correct_probe_to_review=supported,correct_retrieval_unsafe=rankmiss,posthoc_status_only=metric([r['expected'] for r in rs],controls),applied_agency=sum(any(e['relation']=='APPLIES' and e['rule_id']==r['top'] for e in a[i]['evidence']) for i,r in enumerate(rs)))
   assert all(len(c['versions']['policy'])==64 for c in a)
   assert all(load(folder/(m+'-time.json'))['exe']==sha(exe) for m in models)
  outcome[k]['changes']={f:sum(x[f]!=y[f] for x,y in zip(*col)) for f in ('raw','top','grade')}
 write(Path('audit.json'),outcome)
 for k,x in outcome.items():print(k,x['changes'],[(v,x[v]['pair_matches'],x[v]['max_pair_delta'],x[v]['correct_probe_to_review'],x[v]['correct_retrieval_unsafe']) for v in ['1.29','1.30']])
if __name__=='__main__':run()