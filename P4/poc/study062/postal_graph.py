"""Build a single immutable, scoped evidence graph. Models propose; the graph has no grade input."""
from corpus import *
import networkx as nx
import hashlib
org='우정사업본부'
cfg=root/'profile.json'
profile_digest='84bceda9653683a00602ac1085a5d1916b74a2950306880afeFA57798b300257'.lower()
url='https://www.law.go.kr/lsLinkCommonInfo.do?chrClsCd=010202&lsJoLnkSeq=1034049343'
aml='https://www.law.go.kr/lsLinkCommonInfo.do?chrClsCd=010202&lsJoLnkSeq=1035200619'
law_scope='https://www.law.go.kr/lsInfoP.do?efYd=20261002&lsiSeq=290725'
def require(ok,why):
 if not ok:raise ValueError(why)
def fingerprint(o):
 return hashlib.sha256(json.dumps(o,ensure_ascii=False,sort_keys=True,separators=(',',':')).encode()).hexdigest()
def accept(p,b,organization=org):
 require(organization==org==p['organization']==b['org'],'wrong tenant')
 require(p==load(cfg) and sha(cfg)==profile_digest,'policy is outside frozen profile')
 require(sha(ont)==p['rulebook'] and b==load(ont),'unrecognized local rule source')
 require(b['sha256']==org_hash and sha(f('*TRAIN*.csv'))==p['training'],'seed source not allowed')
 require(set(p['common'])==set(b['questions'])=={'FOI-'+str(i) for i in range(1,9)},'law set')
 require(len(b['rules'])==235 and len(set(t['id']for t in b['rules']))==235,'duplicate rule')
 for r in b['rules']:
  require(r['org']==org and set(r['links'])<=set(p['common']),'mixed tenant or unapproved common law')
def create():
 p=load(cfg);b=book();accept(p,b)
 G=nx.DiGraph()
 def put(uid,kind,**kw):
  val=dict(owner=org,kind=kind,**kw)
  if uid in G:require(G.nodes[uid]==val,'conflicting duplicate')
  G.add_node(uid,**val)
 def link(a,b,role):
  require(a in G and b in G,'dangling link');G.add_edge(a,b,role=role)
 put('site','agency',name=org,profile=p['profile'])
 for k,v in b['questions'].items():
  put(k,'common',title='정보공개법 제9조 제1항 제'+k[-1]+'호',url=url,**v);link('site',k,'allows')
 put('AML-2.1.타','business',title='특정금융정보법 제2조 제1호 타목',condition='체신관서의 업무인지 확인',url=law_scope)
 put('AML-4.6','business',title='특정금융정보법 제4조 제6항',condition='금융회사등 종사자의 제1항상 의심거래 보고 예정 또는 완료 사실 누설 관련',exception='자금세탁 등 방지를 위한 같은 금융회사 내부 제공, 외국 법령에 따른 해당 외국 금융정보분석기구 보고 예외 확인',url=aml)
 link('AML-4.6','AML-2.1.타','scope')
 for r in b['rules']:
  n='R'+r['id'];unit='D:'+r['department'];task='T:'+r['task']
  put(unit,'department',text=r['department']);put(task,'task',text=r['task'])
  put(n,'criterion',number=r['id'],subject=r['subject'],row=r['source_row'])
  link('site',unit,'owns');link(unit,n,'responsible');link(task,n,'describes')
  for c in r['links']:link(n,c,'references')
  for c in p['business'].get(r['id'],[]):link(n,c,'special')
 for name,nums,a,h,exc in p['pattern_groups']:
  n='G:'+name;put(n,'concept',name=name)
  for slot,s in [('topic',a),('detail',h),('exception',exc)]:
   re.compile(s);key='P:'+name+':'+slot;put(key,'pattern',rx=s);link(key,n,slot)
  for i in nums:link(n,'R'+str(i),'suggests')
 put('OUT','out-of-scope',name='로그 전용 기준 미연결');put('NEG','contrast',name='일반 사례')
 for i,t in enumerate(train()):
  tag=t['primary_rule'];n='E'+str(i)
  target='OUT' if tag=='SLOG' else 'NEG' if tag=='O' else 'FOI-'+tag[-1]
  require(tag in ['O','SLOG','C1','C2','C3','C4','S5','S6','S7','S8'],'unknown class')
  put(n,'example',key=hashlib.sha256(t['model_input_text'].encode()).hexdigest(),origin='TRAIN')
  link(n,target,'illustrates' if target.startswith('FOI') else 'contrast')
 return G
def dump_graph(G):
 return dict(profile=profile_digest,nodes={n:a for n,a in G.nodes(data=True)},edges=[[a,b,d['role']] for a,b,d in G.edges(data=True)])
def checked(obj,expected,who):
 require(who==org and obj['profile']==profile_digest,'scope mismatch')
 require(all(v['owner']==who for v in obj['nodes'].values()),'foreign nodes')
 require(all(a in obj['nodes'] and b in obj['nodes'] for a,b,k in obj['edges']),'missing node')
 require(fingerprint(obj)==expected,'unapproved policy graph')
 G=nx.DiGraph();G.add_nodes_from(obj['nodes'].items());G.add_edges_from((a,b,dict(role=k))for a,b,k in obj['edges'])
 return G
def opened(who):
 # Compare against the pinned, reproducible graph before use, not a digest supplied by the caller.
 return checked(load(build/'postal-graph.json'),fingerprint(dump_graph(create())),who)
if __name__=='__main__':
 G=create();v=dump_graph(G);dump(build/'postal-graph.json',v)
 print('graph',len(G),G.number_of_edges(),Counter(x['kind'] for _,x in G.nodes(data=True)),fingerprint(v))
 print('audit',len(opened(org)))