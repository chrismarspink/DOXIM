"""Score only after all retrieval outputs were frozen. Never import this in the runtime."""
from run62 import *
def ids():
 valid=rd('*VALIDATION*csv');test=rd('*BLIND_INPUT*csv');trainset=train()
 def tokens(s,field):return {norm(t[field]) for t in s}
 for f1 in ['doc_id','pair_id','model_input_text']:
  groups=[tokens(s,f1) for s in [trainset,valid,test] if f1 in s[0]]
  require(all(not x&y for i,x in enumerate(groups)for y in groups[i+1:]),'duplicate '+f1)
 gold={t['doc_id']:t for t in rd('*GOLD*.csv')}
 master={r['doc_id']:r for r in rd('*MASTER*.csv')}
 a=[master[t['doc_id']] for t in test]
 b=[master[t['doc_id']] for t in valid]
 require(all(gold[t['doc_id']]['gold_label']==t['gold_label']for t in a),'gold inconsistency')
 require(all(t['model_input_text']==q['model_input_text']for t,q in zip(a+b,test+valid)),'input integrity')
 require(len({t['pair_id']for t in b+a})==200 and not {t['pair_id']for t in trainset}&{t['pair_id']for t in a+b},'pair overlap')
 print('source overlap',len({t['source_key']for t in trainset}&{t['source_key']for t in a}))
 labels=[233,155,51,223,165,221,212,225]
 paired=[dict(post_criterion_no=str(n) if j<2 else '',primary_rule='NA',gold_label='?'if j<2 else 'O',doc_id=f'P{i}-{j}',pair_id=str(i))for i,n in enumerate(labels)for j in range(4)]
 return {'val300':b,'post300':a,'paired':paired}
def analyze(tag,rows,targets):
 n=len(rows);assert n==len(targets)
 I=[i for i,t in enumerate(targets)if t['post_criterion_no'].isdigit()]
 J=[i for i,t in enumerate(targets)if t['gold_label']=='O']
 expected={i:'R'+targets[i]['post_criterion_no'] for i in I}
 rules={'R'+t['id']:t for t in book()['rules']}
 g=[r['grade']['grade'] for r in rows]
 truth=[r['gold_label'] for r in targets]
 methods=list(rows[0]['search']['ranking'])
 def calc(m,at):
  return {i for i,k in expected.items()if k in rows[i]['search']['ranking'][m][:at]}
 def linked(i,ls):
  return targets[i]['primary_rule'][-1] in set(c for n in ls for c in rules[n]['path'])
 def mh(m,i,k):return linked(i,rows[i]['search']['ranking'][m][:k])
 v1=calc('vector',1);v3=calc('vector',3)
 full=[];examples=[]
 for m in methods:
  one=calc(m,1);three=calc(m,3)
  a=dict(arm=m,eligible=len(I),at1=len(one),at3=len(three),rescued_vs_1=len(three-v1),new_vs_3=len(three-v3),lost_vs_3=len(v3-three))
  if tag!='paired':
   law={i for i in I if mh(m,i,3)};L={i for i in I if mh('vector',i,3)}
   a.update(clause1=sum(mh(m,i,1) for i in I),clause3=len(law),clauses_won=len(law-L),clauses_lost=len(L-law),avg_laws=round(np.mean([len(set(c for rr in rows[i]['search']['ranking'][m][:3]for c in rules[rr]['path']))for i in I]),2))
  full.append(a)
 for i,t in enumerate(targets):
  s=rows[i]['search'];e=rows[i]['evidence']
  examples.append(dict(id=t['doc_id'],gold=t['gold_label'],grade=g[i],expected=t['post_criterion_no'],law=t['primary_rule'],ai=s['probe'],seed=s['winning_seed'],vector='/'.join(s['cosine']),equal='/'.join(s['ranking']['plus_equal_graph']),rrf='/'.join(s['ranking']['plus_rrf_graph']),status=e['status'],selected=e.get('selected',''),shown='/'.join(p['rule']for p in e['paths'])))
 report=dict(n=n,eligible=len(I),controls=len(J),table=full,won=sorted(typed['id']for typed in examples if typed['expected'].isdigit() and 'R'+typed['expected'] in typed['equal'].split('/') and 'R'+typed['expected'] not in typed['vector'].split('/')))
 report.update(displayed_ref=sum(any(p['rule']==expected[i]for p in rows[i]['evidence']['paths'])for i in I),recommended_ref=sum(rows[i]['evidence'].get('selected')==expected[i]for i in I),normal_has_candidate=sum(bool(rows[i]['evidence']['paths'])for i in J),normal_topical_hit=sum(bool(rows[i]['evidence']['paths']) and tag=='paired' and 'R'+str([233,155,51,223,165,221,212,225][i//4]) in [p['rule']for p in rows[i]['evidence']['paths']]for i in J),ties=sum(x['search']['tie']>1 for x in rows))
 if tag!='paired':
  ref={i:'FOI-'+targets[i]['primary_rule'][-1] for i in I}
  correct_ai={i for i in I if rows[i]['search']['probe']==ref[i]}
  correct_seed={i for i in I if rows[i]['search']['winning_seed']==ref[i]}
  grades=dict(correct=sum(x==y for x,y in zip(g,truth)),unsafe=sum(x=='O' and y!='O' for x,y in zip(g,truth)),review=g.count('REVIEW'))
  report.update(grades=grades,probe_exact=len(correct_ai),seed_exact=len(correct_seed),seed_adds=len(correct_seed-correct_ai),multi_clause=len([i for i in I if len(rules[expected[i]]['path'])>1]))
  if tag=='post300':
   old=load(prior/'post/blind-predictions.json')
   assert g==[a['variants']['doc_simple']['grade']for a in old]
   report['grade_changes']=0
 print(tag,{k:v for k,v in report.items() if k not in ('table','won')})
 print([(r['arm'],r['at1'],r['at3'],r.get('clause3'),r['new_vs_3'],r['lost_vs_3'])for r in full if r['arm'] in ['vector','plus_equal_text','plus_equal_seed','plus_equal_graph','plus_rrf_text','plus_rrf_seed','plus_rrf_graph']])
 dump(root/(tag+'-scores.json'),report);csvfile(root/(tag+'-table.csv'),full);csvfile(root/(tag+'-details.csv'),examples)
if __name__=='__main__':
 lock=load(build/'run-lock.json')
 for t,q in ids().items():
  path=build/(t+'-pred.json')
  assert sha(path)==lock['outputs'][t]['sha']
  analyze(t,load(path),q)