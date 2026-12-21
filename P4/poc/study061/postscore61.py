"""One fixed classifier, multiple retrieval scopes. Inputs never include master data."""
import compare61 as bench
from post61 import *
from compare61 import engine,invoke,analyze
def run(scopes):
 x=vector()[:300];net=engine()
 vals=np.vstack([net.run(None,{'x':z[None,:]})[0]for z in x])
 h=load('heads.json')['strict_threshold']
 bench.exe=poc/'target/release/joint-trial.exe'
 text=inputs()
 allrows=[dict(variants={}) for _ in text]
 for scope in scopes:
  rows=load(out/(scope+'.json'))
  assert [r['raw'][0] for r in rows]==scorehead(x).tolist()
  tasks=[dict(text=t,old=r['raw'][0],protection=float(p),tier=float(z),open=float(o)-h,rule=r['level'],nli=r['full']) for r,t,(p,z,o) in zip(rows,text,vals,strict=True)]
  if scope in ('scoped','scoped-decl'):
   control=invoke([dict(a,rule='S' if a['old']=='O' else a['old'],nli='NNN') for a in tasks])
   for d,ans,task in zip(allrows,control,tasks):
    k=ans['variants']['safe_plain']
    assert k['proposal']==task['old']
    d['variants']['base']=k
    d['variants']['raw']=dict(grade=task['old'],proposal=task['old'],basis='Raw')
   # Replay unchanged arms. Supply document-only tier instead of the grade of a retrieved rule.
   # Disable condition inputs so a search cannot be cited as corroboration.
   alone=[dict(a,rule=(a['old'] if a['old']!='O' else ('C' if a['tier']>=0 else 'S')),nli='NNN')for a in tasks]
   for d,r in zip(allrows,invoke(alone),strict=True):
    for k,fixed in [('doc_fable','fable_full'),('doc_codex','codex_full'),('doc_union','fable_no_open'),('doc_simple','safe_full')]:
     d['variants'][k]=r['variants'][fixed]
  variants=invoke(tasks);assert variants==list(reversed(invoke(tasks[::-1])))
  for d,ans in zip(allrows,variants):
   for name,arm in [('historical','safe_no_new'),('fable','fable_full'),('codex','codex_full'),('simple','safe_full'),('protect_union','fable_no_open'),('no_nli','fable_no_nli')]:
    d['variants'][scope+'_'+name]=ans['variants'][arm]
 dump(out/'blind-predictions.json',allrows)
 dump(out/'pre-score-lock.json',dict(input=sha(f('*BLIND_INPUT*csv')),outputs=sha(out/'blind-predictions.json'),versions={q:sha(out/(q+'.json'))for q in scopes},engine=sha(bench.exe),heads=sha(work/'heads.onnx'),ontology=sha(out/'post-ontology.json')))
def score(scopes):
 pred=load(out/'blind-predictions.json')
 assert sha(out/'blind-predictions.json')==load(out/'pre-score-lock.json')['outputs']
 keys=[v['doc_id']for v in rd('*BLIND_INPUT*.csv')]
 gold={v['doc_id']:v for v in rd('*GOLD*.csv')}
 master={v['doc_id']:v for v in rd('*MASTER*.csv') if v['doc_id'] in gold}
 assert len(gold)==len(master)==300 and all(master[k]['gold_label']==gold[k]['gold_label'] and master[k]['model_input_text']==t for k,t in zip(keys,inputs()))
 ys=[gold[k]['gold_label']for k in keys];assert Counter(ys)==dict(C=100,S=100,O=100)
 refs=[master[k]['post_criterion_no'].strip()for k in keys]
 mapping={z['id']:z['grade'] for z in load(out/'post-ontology.json')['rules']}
 valid=[i for i,k in enumerate(refs) if k in mapping and ys[i]!='O']
 byscope={}
 trace=[dict(doc_id=k,expected=ys[i],reference=refs[i],**{a:b['grade'] for a,b in pred[i]['variants'].items()})for i,k in enumerate(keys)]
 for scope in scopes:
  views=load(out/(scope+'.json'))
  def rank(i):return next((j+1 for j,r in enumerate(views[i]['rank']) if r['org']==site and r['id']==refs[i]),0)
  byscope[scope]=dict(eligible=len(valid),hits={k:sum(0<rank(i)<=k for i in valid)for k in (1,3,5,10)},agency_first=sum(r['rank'][0]['org']==site for r in views),grade_compatible=sum(ys[i]==mapping[refs[i]] for i in valid),nli=Counter(z['full'] for z in views),top_class=Counter(r['level'] for r in views),matched_grade=sum(ys[i]==views[i]['level'] for i in valid))
  for i,r in enumerate(views):
   trace[i][scope+'_first_org']=r['rank'][0]['org'];trace[i][scope+'_first']=r['rule'];trace[i][scope+'_level']=r['level'];trace[i][scope+'_nli']=r['full'];trace[i][scope+'_rank']=rank(i)
 m=analyze(ys,pred)
 for k,v in m.items():
  v['C_ok']=sum(z['expected']==z[k]=='C' for z in trace);v['S_ok']=sum(z['expected']==z[k]=='S' for z in trace)
  v['protected_correct']=sum(z['expected']!='O' and z[k] in ('C','S') for z in trace)
  v['C_S_switches']=v['protected_correct']-v['C_ok']-v['S_ok']
 print('retrieval',byscope)
 print('labels',Counter(refs[i]for i in range(300)if i not in valid))
 print('method correct C S O unsafe review bothProtectedWrong',[(k,v['correct'],v['C_ok'],v['S_ok'],v['O_ok'],v['unsafe'],v['review'],v['C_S_switches'])for k,v in m.items()])
 report=dict(assessment=Counter(master[k]['review_status']for k in keys),scores=m,search=byscope,unmatched=Counter(refs[i]for i in range(300)if i not in valid))
 dump(('post-metrics.json' if 'all' in sys.argv else 'post-first.json'),report);csvfile('post-comparison.csv',[dict(arm=k,**{a:b for a,b in v.items()if not isinstance(b,dict)})for k,v in m.items()])
 csvfile('post-trace.csv',trace)
if __name__=='__main__':
 scopes=['scoped-decl','wide-decl'] if 'all' in sys.argv else ['scoped']
 run(scopes);score(scopes)