"""Graph traversal and constrained, citation-bound natural language realisation."""
from postal_graph import *
import subprocess
from sklearn.feature_extraction.text import TfidfVectorizer
from sklearn.linear_model import LogisticRegression
import compare61 as bench
ranker=poc/'target/release/postal-retrieval.exe'
def grade_only(texts,X):
 # Frozen 061 document grade path. No retrieved IDs, rule grades, clause terms or neighbours passed.
 bench.exe=poc/'target/release/joint-trial.exe'
 require(sha(bench.exe)=='62a55697775a0089a8cda69a7b7cadd4ac2ffabc2146e86269337c3451102bf6','frozen grade binary')
 old=scorehead(X)
 require(sha(prior/'heads.onnx')=='144a4cb4e8ee491bb888239e86c2c7066dd901528a47570d319d15e53e5d6b56','unexpected document classifier')
 opt=bench.ort.SessionOptions();opt.intra_op_num_threads=1;opt.inter_op_num_threads=1
 net=bench.ort.InferenceSession(str(prior/'heads.onnx'),sess_options=opt,providers=['CPUExecutionProvider'])
 h=load(poc/'study061/heads.json')['strict_threshold']
 require(h==0.,'unexpected contrast threshold')
 logits=np.vstack([net.run(None,{'x':z[None,:]})[0]for z in X])
 tasks=[dict(text=t,old=str(k),rule=str(k) if k!='O' else ('C'if c>=0 else 'S'),nli='NNN',protection=float(p),tier=float(c),open=float(o)-h)for t,k,(p,c,o) in zip(texts,old,logits,strict=True)]
 answer=bench.invoke(tasks)
 return [dict(grade=r['variants']['safe_full']['grade'],primary=a['old'],floor=r['floor'],ceiling=r['ceiling'],reason=r['variants']['safe_full']['basis']) for a,r in zip(tasks,answer)]
def top(arr,k):
 return np.argsort(-arr,kind='stable',axis=-1)[...,:k]
def firstplus(a,b,limit=3):
 return list(dict.fromkeys([a[0]]+list(b)))[:limit]
def matchinfo(t,groups):
 # Match both roles in a single statement. Do not suppress unrelated portions of a document.
 pos=[];deny=[];facts=[]
 for unit in re.split(r'(?<=[.!?。])\s+|\n+',unicodedata.normalize('NFKC',t)):
  for label,pat in groups.items():
   if not pat['topic'].search(unit) or not pat['detail'].search(unit):continue
   if pat['exception'].search(unit):deny.append(label);continue
   pos.append(label)
   if label=='G:신고사실' and re.search(r'의심\s*거래|의심스러운\s*거래|의심되는\s*거래|\bSTR\b',unit,re.I):
    completed=re.search(r'(보고|제출|전송|접수|통보|송신)\s*(?:를\s*)?(?:마쳤|완료|하였|했|됐|되었|할\s*예정|예정|하려고|하기로|했다|한다|한\s*사실)',unit)
    blocked=re.search(r'가정|예시|교육|안내|절차|서식|대상이\s*아니|않|취소|보류|아님|미진행|연습|여부|없다|없음|아니다|경우|예정이\s*아니',unit)
    if completed and not blocked:facts.append('STR_STATUS_SIGNAL')
 return sorted(set(pos)),sorted(set(deny)),sorted(set(facts))
def rank(features):
 j=subprocess.run([str(ranker)],input=''.join(json.dumps(row.tolist(),separators=(',',':'))+'\n' for row in features).encode(),capture_output=True,timeout=90,creationflags=getattr(subprocess,'CREATE_NO_WINDOW',0))
 require(j.returncode==0,'ranker failed')
 a=np.array([json.loads(y) for y in j.stdout.splitlines()])
 require(a.shape==(len(features),6,235) and np.isfinite(a).all(),'invalid ranker output')
 return a
class Search:
 def __init__(self,who):
  self.g=G=opened(who);self.org=who
  self.rules=['R'+str(i)for i in range(1,236)]
  self.seed=['E'+str(i)for i in range(2400)]
  self.dest=[next(G.successors(n)) for n in self.seed]
  self.cls=sorted(set(self.dest))
  self.links={n:[c for c in G.successors(n)if G[n][c]['role']=='references'] for n in self.rules}
  self.concepts={n:{G[x][n]['role']:re.compile(G.nodes[x]['rx'],re.I) for x in G.predecessors(n)} for n in G if n.startswith('G:')}
  self.names={n:G.nodes[n]['text'] for n in G if n.startswith(('D:','T:')) and G.nodes[n]['text']!='공통' and len(G.nodes[n]['text'])>=3}
  text=[next(G.nodes[v]['text']for v in G.predecessors(n)if v.startswith('T:'))+' '+G.nodes[n]['subject'] for n in self.rules]
  self.lex=TfidfVectorizer(analyzer='char',ngram_range=(2,4),sublinear_tf=True)
  self.char=self.lex.fit_transform(text)
  self.V=normal(enc(text,'post235'))
  self.Z=normal(enc([z['model_input_text']for z in train()],'train'))
  self.prob=LogisticRegression(max_iter=1000,random_state=61).fit(self.Z,self.dest)
 def query(self,who,texts,X):
  require(who==self.org==org and len(X)==len(texts) and all(t.strip() for t in texts),'tenant or input mismatch')
  G=self.g;Q=normal(X)
  cos=Q@self.V.T;word=(self.lex.transform(texts)@self.char.T).toarray()
  sims=Q@self.Z.T;kn=top(sims,15)
  # An independent supervised probe is diagnostic, it cannot modify grades or retrieved rules.
  aicls=self.prob.predict(Q)
  routes=[];feat=[]
  for i,text in enumerate(texts):
   matched,excluded,facts=matchinfo(text,self.concepts)
   named=[n for n,v in self.names.items() if v in text]
   # E -> clause -> all admissible local rules, with one vote per example.
   votes=Counter();example={}
   for k in kn[i]:
    e=self.seed[k];dest=next(G.successors(e));votes[dest]+=1
    example.setdefault(dest,e)
   reachable=defaultdict(list)
   for c in votes:
    for r in G.predecessors(c):
     if G[r][c]['role']=='references':reachable[r].append(c)
   positives=defaultdict(list)
   for u in matched+named:
    for r in G.successors(u):
     if r.startswith('R'):positives[r].append(u)
   f=[]
   for n,r in enumerate(self.rules):
    support=max([votes[c]/len(kn[i]) for c in reachable[r]] or [0.])
    f.append([cos[i,n],word[i,n],support,float(any(k.startswith('G:') for k in positives[r])),float(any(k.startswith(('D:','T:'))for k in positives[r]))])
   feat.append(f)
   context=dict(matched=matched,excluded=excluded,facts=facts,units=named,votes=dict(votes),prototype=example,probe=str(aicls[i]))
   routes.append(context)
  features=np.asarray(feat,dtype='f');scores=rank(features);data=[]
  for i,r in enumerate(routes):
   r['cosine']=[self.rules[v]for v in top(cos[i],3)]
   r['ranking']={'vector':r['cosine']}
   for j,key in enumerate(['equal_text','equal_seed','equal_graph','rrf_text','rrf_seed','rrf_graph']):
    seq=[self.rules[v]for v in top(scores[i,j],4)]
    r['ranking'][key]=seq[:3]
    r['ranking']['plus_'+key]=firstplus(r['cosine'],seq)
   r['tie']=int((scores[i,2]==scores[i,2].max()).sum())
   v=r['votes']
   r['winning_seed']=sorted(v,key=lambda c:(-v[c],list(v).index(c)))[0]
   r['suppress']=r['winning_seed'] in ('NEG','OUT') and not any(list(G.successors(x))for x in r['matched'])
   data.append(r)
  return data
 def explain(self,r):
  G=self.g
  picks=r['ranking']['plus_equal_graph']
  if r['suppress']:
   return dict(status='근거 보류',paths=[],summary='일반 문서 대조 사례가 우세하거나 등록된 조항이 부족해 근거 제시를 보류합니다.')
  paths=[]
  for n in picks:
   obj=G.nodes[n];cs=self.links[n]
   evidence=[a for a in r['matched']+r['units'] if G.has_edge(a,n)]
   votes={c:r['votes'].get(c,0) for c in cs}
   c=max(cs,key=lambda k:votes[k]);seed=r['prototype'].get(c)
   if not evidence and not seed:continue
   route=[evidence[0],n,c] if evidence else [seed,c,n]
   # Preserve the provenance direction even if traversal is inverted.
   require(all(G.has_edge(a,b) or G.has_edge(b,a) for a,b in zip(route,route[1:])),'unsupported path')
   item=dict(rule=n,source_row=obj['row'],task=next(G.nodes[q]['text']for q in G.predecessors(n)if q.startswith('T:')),
    subject=obj['subject'],agency=org,route=route,related=cs,condition=G.nodes[c]['condition'],exception=G.nodes[c]['exception'],url=G.nodes[c]['url'],signal=evidence,verified=False)
   if n=='R233' and 'STR_STATUS_SIGNAL' in r['facts'] and G.has_edge(n,'AML-4.6'):
    law=G.nodes['AML-4.6']
    item.update(special=law['title'],special_link=law['url'],special_condition=law['condition'],special_exception=law['exception'],scope=G.nodes['AML-2.1.타']['title'])
   paths.append(item)
  if not paths:return dict(status='근거 보류',paths=[],summary='연결 근거가 부족해 근거 제시를 보류합니다.')
  p=next((x for x in paths if x.get('special')),next((x for x in paths if x['signal']),paths[0]))
  why='·'.join(a.split(':',1)[-1] for a in p['signal']) or '비슷한 학습 예시의 조항 연결'
  text=f"{why} 단서로 {org} {p['rule'][1:]}번({p['task']})을 찾았습니다. "
  if 'special' in p:
   text+='의심거래 보고 예정 또는 완료 사실이 드러날 우려가 있어 '+p['special']+' 검토가 필요합니다. '+p['special_exception']+'.'
  else:
   text+='관련 후보는 '+', '.join(G.nodes[c]['title'] for c in p['related'])+'입니다. 확인할 점은 ‘'+p['condition']+'’입니다.'
  return dict(status='검토 후보',paths=paths,summary=text,selected=p['rule'])