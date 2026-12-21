"""Build a non-authoritative Korea Post graph. Draft links can retrieve but cannot certify."""
from pathlib import Path
import json, sys, csv, hashlib
from collections import Counter
import networkx as nx
home=Path(__file__).resolve().parent
poc=home.parent
sys.path.insert(0,str(poc/'study062'))
from postal_graph import org,opened,sha,load,build,require,book,profile_digest
out=poc/'local-out/p4-063'
out.mkdir(parents=True,exist_ok=True)
desk=poc.parent/'guide-review-20261221'
def write(p,x):
 Path(p).write_text(json.dumps(x,ensure_ascii=False,indent=1,allow_nan=False),encoding='utf8')
def readrows(name):
 with (desk/name).open(encoding='utf-8-sig')as f:return list(csv.reader(f))[1:]
def catalog():
 # Graph membership and source digests rechecked in opened(). Never use the C/S column in study061.
 src=opened(org)
 rules=book()['rules']
 assert all(str(i+1)==r['id'] for i,r in enumerate(rules))
 g=nx.DiGraph(organization=org,parent=profile_digest,stage='draft_only')
 def add(n,k,**a):g.add_node(n,kind=k,org=org,**a)
 def edge(a,b,k):
  assert a in g and b in g
  g.add_edge(a,b,role=k)
 for a,d in src.nodes(data=True):
  if d['kind'] in ('example','contrast','out-of-scope'):continue
  g.add_node(a,**d,org=org)
 for a,b,d in src.edges(data=True):
  if a in g and b in g:edge(a,b,d['role'])
 paths=readrows('BRM-candidates.csv');jobs=readrows('task-crosswalk.csv')
 assert len(paths)==18 and len(jobs)==17
 # Candidate (not approved) one-to-many topic associations, based on corpus-independent job titles.
 links={1:[83,84,85,86,87,88,89,90,91,92,93,94],4:[27,57,58,59,61,75],5:[48],8:[56,62,98],9:[165],10:[83,84,85,86,87,88,89,90,91,92,93,94],11:[27,57,58,59,61,75],12:[94],15:[17],16:[8,11]}
 for row in paths:
  assert row[0]==org and not row[9]
  rid=int(row[1]);last='site';path=[]
  for j,v in enumerate(row[3:8],1):
   if not v:break
   path.append(v);n='BRM:'+'/'.join(path)
   add(n,'function',level=j,title=v);edge(last,n,'contains');last=n
  node='B'+str(rid);add(node,'brm_entry',title=path[-1],official_grade=None,source='과제 식별서 2쪽',status='unconfirmed')
  edge(last,node,'listed')
  for k in links.get(rid,[]):edge(node,'R'+str(k),'topic_candidate')
 guesses={1:[52],2:[83]}
 for row in jobs:
  assert row[0]==org and not row[10] and row[6] in ('S등급','O등급')
  n='W'+row[1]
  add(n,'local_job',duty=row[3],title=row[4],trial_grade=row[6][0],source='과제 식별서 3쪽',status='exercise_only',official_grade=None)
  edge('site',n,'listed')
  exact=[int(r['id']) for r in rules if r['task']==row[4]]
  assert len(exact)==int(row[8])
  for q in exact or guesses.get(int(row[1]),[]):edge(n,'R'+str(q),'name_candidate' if exact else 'alias_candidate')
 # Persistent hypothetical directions only. A missing arrow is not permission to skip global inspection.
 for n in [k for k in g if g.nodes[k]['kind']=='local_job']:
  for direction in (['up','down'] if g.nodes[n]['trial_grade']=='S' else ['up']):
   new=n+':'+direction
   add(new,'trial_condition',scope='exercise_only',condition='stronger_evidence' if direction=='up' else 'public_purpose_and_no_residual_including_combination')
   edge(n,new,'consider')
 assert set(d['org'] for _,d in g.nodes(data=True))=={org}
 assert not any(d.get('official_grade') for _,d in g.nodes(data=True))
 return g
def export(g):
 data=dict(meta=g.graph,nodes=dict(g.nodes(data=True)),edges=list(g.edges(data=True)))
 write(out/'context.json',data)
 report=dict(organization=org,approved=0,source_version=profile_digest,nodes=dict(Counter(d['kind'] for n,d in g.nodes(data=True))),edges=dict(Counter(d['role']for a,b,d in g.edges(data=True))),sha256=sha(out/'context.json'))
 write(home/'graph.json',report)
 return report
if __name__=='__main__':print(export(catalog()))