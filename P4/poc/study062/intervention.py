from postal_graph import *
def recommendation(row):
 s=row['search'];e=row['evidence'];votes=Counter(s['votes']);leader=s['winning_seed']
 lead=leader if sum(q==votes[leader]for q in votes.values())==1 and leader.startswith('FOI-') else None
 probe=s['probe'] if s['probe'].startswith('FOI-') else None
 routes=[p for p in e['paths']if lead and lead in p['related']]
 graph=lead if routes else None
 strong=graph if any(p['signal'] for p in routes) else None
 return dict(base=None,probe=probe,neighbors=lead,graph=graph,peer_agreement=graph if probe==graph else None,explicit=strong)
def shadow(row,clause,up=False):
 g=row['grade'];v=g['grade']
 if not clause or v=='REVIEW':return v
 c='C'if int(clause[-1])<=4 else 'S'
 if g['floor']=='C' or g['ceiling']=='C' or (up and v=='C'):return 'C'
 return c
if __name__=='__main__':
 from score62 import ids
 tables={}
 for tag,ref in ids().items():
  pred=load(build/(tag+'-pred.json'));y=[r['gold_label']for r in ref]
  init=[z['grade']['grade']for z in pred]
  table=[]
  for k in recommendation(pred[0]):
   flags=[recommendation(row)[k]for row in pred]
   for upper in [False,True]:
    est=[shadow(row,f,upper) for row,f in zip(pred,flags)]
    def count(cond):return sum(cond(a,b,c,bool(f))for a,b,c,f in zip(y,init,est,flags))
    table.append(dict(test=tag,method=k+('_up' if upper else ''),n=len(y),correct=count(lambda y,o,z,f:y==z),
     unsafe=count(lambda y,o,z,f:y in ('C','S') and z=='O'),O_ok=count(lambda y,o,z,f:y=='O' and z=='O'),
     old_O_caught=count(lambda y,o,z,f:y in ('C','S') and o=='O' and f),old_O_false=count(lambda y,o,z,f:y==o=='O'and f),
     all_normal_alert=count(lambda y,o,z,f:y=='O' and f),protected_alert=count(lambda y,o,z,f:y in ('C','S') and f),
     gain=count(lambda y,o,z,f:o!=y==z),loss=count(lambda y,o,z,f:o==y!=z),switches=count(lambda y,o,z,f:y in ('C','S')and z in ('C','S') and y!=z)))
  tables[tag]=table
  if tag!='paired':print(tag,[(r['method'],r['correct'],r['unsafe'],r['old_O_caught'],r['old_O_false'],r['gain'],r['loss'])for r in table if not r['method'].endswith('_up') or r['method']=='graph_up'])
  else:print('paired negatives',[(r['method'],r['all_normal_alert'])for r in table if not r['method'].endswith('_up')])
 csvfile('intervention.csv',sum(tables.values(),[]))
 dump('intervention.json',tables)