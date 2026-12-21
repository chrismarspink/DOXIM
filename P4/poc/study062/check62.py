from advisory import *
from run62 import samples
import copy,tempfile
tests=[]
def ok(name,cond):
 if not cond:raise AssertionError(name)
 tests.append(name)
def rejects(name,fun):
 try:fun()
 except ValueError:tests.append(name);return
 raise AssertionError(name)
def simulate_confirm(db,id,claim):
 # Test harness only. No confirmation endpoint in the product.
 row=db.db.execute("SELECT ev FROM event WHERE seq=? AND assessment=?",(claim,id)).fetchone()
 require(row==('CLAIM',),'invalid evidence target')
 with db.db:db.db.execute("INSERT INTO event(assessment,ev,at,ref)VALUES(?,?,?,?)",(id,'CONFIRMED_IN_TEST',now(),claim))
def selftest():
 p=load(config);engine=Search(org);b=book()
 raw=dump_graph(engine.g);expected=fingerprint(raw)
 rejects('unknown agency',lambda:opened('UNKNOWN'))
 rejects('wrong caller',lambda:engine.query('UNKNOWN',['abc'],np.ones((1,768))))
 invalid=copy.deepcopy(raw);invalid['nodes']['R233']['owner']='NOT_PERMITTED'
 rejects('cross-scope node',lambda:checked(invalid,expected,org))
 invalid=copy.deepcopy(raw);invalid['edges'].append(['R6','AML-4.6','special'])
 rejects('unauthorized business law binding',lambda:checked(invalid,expected,org))
 invalid=copy.deepcopy(raw);invalid['edges'].append(['R6','NOT_APPROVED','references'])
 rejects('missing common citation',lambda:checked(invalid,expected,org))
 invalid=copy.deepcopy(b);invalid['rules'][0]['org']='UNBOUND'
 rejects('wrong source',lambda:accept(load(cfg),invalid))
 rejects('no fallback for unsupported text',lambda:predict(engine,' ','TEXT',p))
 rejects('oversize refused without clipping',lambda:predict(engine,'데이터 '*700,'TEXT',p))
 # Counts from full synthetic strings, no real people. Pure policy decision unit tested independently of token limit.
 q=p|{'distinct_to_C':100}
 nums=['010-0000-'+str(i).zfill(4) for i in range(100)]
 counts=inspect([' '.join(nums[:99]),' '.join(nums),' '.join([nums[0]]*100)])
 ok('count boundary', [t['distinct_values']for t in counts]==[99,100,1])
 ok('no implicit count upgrade',tier('S',counts[1],p)==('S',None))
 ok('configurable 100', [tier('S',x,q)[0]for x in counts]==['S','C','S'])
 ok('review remains',tier('REVIEW',counts[1],q)[0]=='REVIEW')
 fake='우체국 민원 회신용 연락처 010-0000-0000 및 민원인의 상담 기록입니다.'
 edited='우체국 민원 창구의 이용 시간을 안내합니다. 평일에 신청할 수 있습니다.'
 objs=[predict(engine,s,'TEXT',p)for s in [fake,edited,samples[0],samples[1],samples[4],samples[7]]]
 one,two,aml_yes,aml_generic,aml_no,aml_plan=objs
 ok('identifier count',one['protection']['personal_matches']>=1 and two['protection']['personal_matches']==0)
 ok('AML restricted to explicit report signals', ['STR_FACT_DISCLOSURE_RISK'in x['protection']['signals']for x in objs[2:]]==[True,False,False,True])
 ok('conditional law reference',any(z.get('special') and z.get('special_exception')for z in aml_yes['evidence']['candidates']))
 ok('no automatic enforcement',all(x['advisory_only'] and x['transfer']['advice']=='DENY'for x in objs))
 checked_graph=sha(build/'postal-graph.json')
 with tempfile.TemporaryDirectory(dir=build)as tmp:
  path=Path(tmp)/'test.db';db=Ledger(path,p)
  a=db.save(one);b=db.save(two,parent=a);c=db.save(aml_yes);db.close()
  db=Ledger(path,p)
  def get(x):return db.find(org,'TEXT',x['sha256'])
  ok('RBI hash lookup',get(one)['grade']==one['grade'] and get(one)['status']=='FOUND')
  ok('copy has own result',get(two)['assessment']==b and get(one)['assessment']==a and a!=b)
  ok('same hash wrong kind',db.find(org,'FILE',one['sha256'])['grade'] is None)
  rejects('unknown requester scope',lambda:db.find('OTHER','TEXT',one['sha256']))
  rejects('invalid hash',lambda:db.find(org,'TEXT','abc'))
  ok('unknown hash fails closed',db.find(org,'TEXT','0'*64)['transfer']['advice']=='DENY')
  ok('expired output',db.find(org,'TEXT',one['sha256'],now()+p['ttl_seconds']+1)['status']=='STALE')
  changed=Ledger(path,p|{'revision':'NEW'});ok('wrong revision',changed.find(org,'TEXT',one['sha256'])['grade'] is None);changed.close()
  ev=db.submit_claim('TEXT',two['sha256'],b'unverified link')
  ok('no automatic release on claim',get(two)['protection']['publication']=='UNVERIFIED'and get(two)['transfer']['advice']=='DENY')
  rejects('cannot approve another copy',lambda:simulate_confirm(db,a,ev))
  simulate_confirm(db,b,ev)
  ok('confirmed copy still needs external authorization',get(two)['grade']==two['grade'] and get(two)['transfer']['advice']!='ALLOW')
  ok('claim isolation',get(one)['protection']['publication']=='UNKNOWN')
  ev2=db.submit_claim('TEXT',one['sha256'],b'copy confirmation')
  simulate_confirm(db,a,ev2)
  ok('personal data stays protected',get(one)['transfer']['advice']=='DENY'and 'PERSONAL_DATA_SIGNAL'in get(one)['transfer']['reasons'])
  prior_confirmation=get(two)
  db.save(two)
  ok('reinspection has own claim state',get(two)['protection']['publication']=='UNKNOWN')
  ok('graph unchanged',sha(build/'postal-graph.json')==checked_graph)
  ok('no raw secrets or content',not any(s.encode()in path.read_bytes() for s in (fake,edited,nums[0],'unverified link')))
  example=get(aml_yes)
  ok('selected authority',example['evidence']['suggested_clause'] is None or example['evidence']['suggested_clause'] in example['evidence']['candidates'][0]['common'])
  ok('one scope per returned law',len(example['evidence']['candidates'])==1)
  dump(root/'sample-rbi.json',example)
  dump(root/'sample-ecm.json',dict(source=get(one),derived_after_confirmation=prior_confirmation,processed_after_new_assessment=get(two)))
  db.close()
 print('PASS',len(tests),'sample',example['grade'],example['evidence']['notes'])
 dump(root/'checks.json',tests)
if __name__=='__main__':selftest()