"""No serving code. Read the answer sheet only after inference; export aggregate counts and per-record marks."""
from bench import *
import csv, statistics as st
from collections import Counter
models={'sroberta-setfit':'setfit','koelectra':'ko','eg1-jev':'eg'}
def rows(f):
 with f.open(encoding='utf-8-sig') as s:return list(csv.DictReader(s))
def metric(g,p):
 return dict(n=len(p),ok=sum(a==b for a,b in zip(g,p)),C_O=sum(a=='C' and b=='O' for a,b in zip(g,p)),S_O=sum(a=='S' and b=='O' for a,b in zip(g,p)),C_S=sum(a=='C' and b=='S' for a,b in zip(g,p)),O_ok=sum(a==b=='O' for a,b in zip(g,p)),review=p.count('REVIEW'),matrix={a:dict(Counter(x for x,y in zip(p,g) if y==a)) for a in 'CSO'})
def evaluate(version,folder,fields):
 ref=rows(root/'study053/compare.csv');chal=rows(root/'study053/challenge.csv')
 truth=load(tmp/'p4-048/exam-truth.json')+load(tmp/'p4-052/holdout-truth.json')
 gold=[x['gold'] for x in truth]+[a['gold'] for a in chal]
 assert [r['expected'] for r in ref]==gold[:948]
 ids=[str(x['applicable']) if x['gold']!='O' else '' for x in truth]+[x['clause'] if x['gold']!='O' else '' for x in chal]
 texts=docs()
 assert len(gold)==len(ids)==len(texts)==972
 stats={}
 for model,key in models.items():
  if not (folder/(model+'-time.json')).exists():continue
  data=load(folder/(model+'.json'))
  audit=[json.loads(x) for x in (folder/(model+'-audit.jsonl')).read_text().splitlines()]
  ti=load(folder/(model+'-time.json'))
  assert len(data)==len(audit)==len(ti['ms'])==972
  for i,(x,v) in enumerate(zip(data,audit)):
   assert x['grade'] in ('C','S','O','REVIEW') and x['request_id']==v['id']=='r'+str(i) and x['model']==model and x['coverage']=='COMPLETE'
   assert x['ontology']['status']=='CHECKED' and x['transfer']==x['storage']=='EXTERNAL_POLICY'
   assert all(0<=e['start']<e['end']<=len(texts[i]['text']) for e in x['evidence'])
   assert any(e['rule_id']==v['top'] and e['source_ref']==texts[i]['site']+':'+v['parent'] for e in x['evidence'])
  for tag,l,h in [('reg',0,900),('extra',900,948),('challenge',948,972)]:
   a=audit[l:h];g=gold[l:h];z=data[l:h]
   yt=[x['grade'] for x in z];raw=[x['raw'] for x in a];first=[x['initial'] for x in a]
   old=[v['level'] if v['initial'] in 'CS' and v['direct']!='C' else v['initial'] for v in a]
   prev=ref[l:h] if l<948 else chal
   prior_raw=[r[key+'_raw'] for r in prev];prior_rank=[r[key+('_1' if l<948 else '_rank')] for r in prev]
   for i,(v,d) in enumerate(zip(a,z),start=l):
    fields.append(dict(runtime=version,model=model,group=tag,id=i,expected=gold[i],raw=v['raw'],initial=v['initial'],top=v['top'],expected_rule=ids[i],prior_rule=prior_rank[i-l],prior_raw=prior_raw[i-l],apply=round(v['pair'][0],6),top_grade=v['level'],probe=old[i-l],grade=d['grade'],reason=' '.join(d['reasons']),coverage=d['coverage']))
   exact=[x['top']==y for x,y in zip(a,ids[l:h])]
   protected=sum(x!='O' for x in g)
   ms=[x['elapsed_us']/1000-x['load_us']/1000 for x in a]
   info=dict(raw=metric(g,raw),initial=metric(g,first),probe=metric(g,old),final=metric(g,yt),n=protected,top=sum(exact),matched_pass=sum(v and x['pair'][0]>=0.8 for v,x in zip(exact,a)),
    initial_unsafe=sum(u!='O' and v=='O' for u,v in zip(g,first)),
    caught_O=sum(u!='O' and v=='O' and t!='O' for u,v,t in zip(g,first,yt)),wrong_to_review=sum(u!='O' and v=='O' and t=='REVIEW' for u,v,t in zip(g,first,yt)),
    review_was_right=sum(y==v and t=='REVIEW' for y,v,t in zip(g,first,yt)),
    reasons=Counter(r for d in z for r in d['reasons']),raw_changed=sum(x!=y for x,y in zip(raw,prior_raw)),rank_changed=sum(x['top']!=y for x,y in zip(a,prior_rank)),
    timing=dict(total_s=round(sum(ms)/1000,3),median=round(st.median(ms),2),p95=round(sorted(ms)[int(.95*len(ms))],2),mean=round(st.mean(ms),2),model_mean=round(st.mean([x['model_us'] for x in a])/1000,3),pair_mean=round(st.mean([x['pair_us'] for x in a])/1000,3),peak_MiB=round(ti['peak']/2**20,2),startup_ms=round(ti['ms'][0],2),process_s=round(ti['elapsed'],2)))
   stats.setdefault(tag,{})[key]=info
   print(version,tag,key,'raw/init/probe/final',*[info[m]['ok'] for m in ['raw','initial','probe','final']],'unsafe/review/top/pass',info['final']['C_O']+info['final']['S_O'],info['final']['review'],info['top'],info['matched_pass'],'drift',info['raw_changed'],info['rank_changed'])
 return stats
if __name__=='__main__':
 fields=[];stats={v:evaluate(v,d,fields) for v,d in [('1.29',out/'live'),('1.30',out/'v130/live')]}
 write(Path('scores.json'),stats)
 with open('comparison.csv','w',encoding='utf-8-sig',newline='') as f:
  w=csv.DictWriter(f,fieldnames=list(fields[0]));w.writeheader();w.writerows(fields)