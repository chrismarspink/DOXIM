"""Advisory outputs for local ECM/RBI simulation. No enforcement, publication, web fetching or autonomous rule writes."""
from intervention import recommendation
from search import *
import sqlite3,uuid,argparse
from datetime import datetime,timezone
scanner=poc/'target/release/post-evidence.exe'
config=root/'post-policy.json'
def digest(b):return hashlib.sha256(b).hexdigest()
def now():return int(time.time())
def identity(agency,kind,sha256):
 require(agency==org and kind in ('TEXT','FILE'),'agency or input kind not allowed')
 require(isinstance(sha256,str) and re.fullmatch('[0-9a-fA-F]{64}',sha256),'invalid sha256')
 return sha256.lower()
def options(p):
 require(set(p)=={'agency','ttl_seconds','distinct_to_C','revision','common_ruleset','test_only'},'unknown options')
 require(p['agency']==org and p['test_only'] is True and p['common_ruleset']=='DOXIM-044-local-v1','disallowed policy')
 require(type(p['ttl_seconds'])==int and p['ttl_seconds']>0,'expiry required')
 require(p['distinct_to_C'] is None or (type(p['distinct_to_C'])==int and p['distinct_to_C']>0),'invalid trigger')
 return p
def inspect(texts):
 r=subprocess.run([str(scanner)],input=''.join(json.dumps(t,ensure_ascii=False)+'\n' for t in texts).encode(),capture_output=True,timeout=90,creationflags=getattr(subprocess,'CREATE_NO_WINDOW',0))
 require(r.returncode==0,'Rust scanner failed')
 d=[json.loads(v)for v in r.stdout.splitlines()]
 require(len(d)==len(texts) and all(x['sha256']==digest(t.encode()) for x,t in zip(d,texts)),'wrong scope')
 return d
def tier(g,c,p):
 n=p['distinct_to_C']
 if g=='REVIEW':return g,None
 if n and c['distinct_values']>=n and g!='C':return 'C','CUSTOM_COUNT'
 return g,None
def concise_evidence(e):
 # No document text, identifiers, details of example documents or example keys sent downstream.
 return [dict(criterion=v['rule'],sheet_row=v['source_row'],task=v['task'],common=v['related'],review=v['condition'],exception=v['exception'],link=v['url'],
   **({f:v[f] for f in ('special','special_condition','special_link','special_exception','scope')} if v.get('special')else {}))for v in e['paths']]
def advisory(grade,detail,policy,props):
 proposed=grade['grade'];actual,policy_cause=tier(proposed,detail,policy)
 reasons=[];checks=[]
 if actual in ('C','S'):reasons.append('PROTECTED_GRADE')
 if actual=='REVIEW':reasons.append('INCOMPLETE_OR_CONFLICT')
 if detail['personal_matches']:reasons.append('PERSONAL_DATA_SIGNAL');checks.append('MASK_AND_RESUBMIT_OR_REVIEW')
 if policy_cause:reasons.append(policy_cause)
 if props['aml']:reasons.append('STR_FACT_DISCLOSURE_RISK');checks.append('CHECK_STR_SCOPE_AND_EXCEPTIONS')
 if props['conflict']:reasons.append('GRADE_EVIDENCE_CONFLICT');checks.append('RECHECK_CONTENT')
 if props['material']:checks.append('CHECK_POLICY_CANDIDATE')
 strong=reasons.copy()
 if not strong and props['material']:strong.append('CHECK_POLICY_CANDIDATE')
 reasons.append('NO_VERIFIED_RELEASE');checks.append('VERIFY_PUBLICATION_AND_COPY')
 return dict(grade=actual,grade_before_policy=proposed,
   grade_basis=dict(primary=grade['primary'],decider=grade['reason'],verified_pattern_ids=detail['verified_rules'],policy_trigger=policy_cause),
   protection=dict(signals=reasons,checks=checks,personal_matches=detail['personal_matches'],distinct_values=detail['distinct_values'],count_unit='identifier_like_value_not_people',match_counts=detail['rules'],publication='UNKNOWN'),
   storage=dict(advice='REVIEW' if actual=='REVIEW' else 'ALLOW',condition='CLASSIFIED_STORE_ONLY',required_zone=actual if actual!='REVIEW' else None),
   transfer=dict(advice='DENY',reasons=list(reasons),conditions=list(checks)),remaining_after_publication=strong,
   advisory_only=True,authority='ECM_OR_RBI',legal_status='REVIEW_ONLY')
def projection(g,q,e):
 # Keep the raw AI and graph rankings for audit only. A reference from another path cannot explain this row.
 primary=next((v for v in e['paths'] if v['rule']==e.get('selected')),None)
 proposed=recommendation(dict(search=q,evidence=e))['peer_agreement']
 aligned=proposed if primary and proposed in primary['related'] else None
 linked=primary is not None and bool(primary.get('signal'))
 special=primary is not None and 'special' in primary
 warn=bool(proposed or special)
 props=dict(aml=special,material=bool(aligned or special),conflict=bool(g['grade']=='O'and warn))
 # Secondary grade is experimental only. Never authorize transitions or mix it with the model grade.
 alt=('C' if int(aligned[-1])<=4 else 'S') if aligned else None
 extra=dict(grade_hint=alt,may_change_grade=False,grade_hint_status='TRIAL_MAPPING' if alt else 'NOT_ESTABLISHED',
  rank_conflict=bool(proposed and not aligned),candidate_count=len(e['paths']))
 evidence=dict(status=e['status'],notes=e['summary'],candidates=concise_evidence({'paths':([primary] if primary else [])}),
  suggested_clause=aligned,crosscheck='shared_encoder',verified=False,**extra)
 if primary:
  evidence['basis_type']='TOPIC_HINT' if linked else 'EXAMPLE_SIMILARITY_ONLY'
  if not special:
   # A topic alone must never be presented as confirmation of what a person did.
   evidence['notes']=f"검토 후보는 {org} {primary['rule'][1:]}번({primary['task']})입니다. 실제 포함 여부와 예외는 확인되지 않았습니다."
  evidence['notes']+=' 문서 등급과 별도의 검토 정보입니다.'
 return evidence,props
def predict(engine,t,kind,policy):
 require(kind in ('TEXT','FILE') and t.strip() and '\x00' not in t,'complete UTF-8 text required')
 ids=tokenizer('srtok').encode(t).ids
 require(2<len(ids)<=512,'input outside short text limit; no partial result')
 a=np.array([ids],dtype=np.int64)
 X=util.session('sr').run(['sentence_embedding'],dict(input_ids=a,attention_mask=np.ones_like(a)))[0]
 g=grade_only([t],X)[0];detail=inspect([t])[0];q=engine.query(org,[t],X)[0];e=engine.explain(q)
 evidence,props=projection(g,q,e)
 result=advisory(g,detail,options(policy),props)
 result.update(kind=kind,sha256=detail['sha256'],agency=org,
   evidence=evidence)
 return result
def safe_missing(status):
 return dict(status=status,grade=None,advisory_only=True,storage=dict(advice='REVIEW'),transfer=dict(advice='DENY',reasons=['RECLASSIFY']))
class Ledger:
 def __init__(self,path,p):
  self.p=options(p);self.org=p['agency']
  require(sha(cfg)==profile_digest,'wrong profile')
  self.bundle=fingerprint(dict(policy=self.p,profile=profile_digest,graph=sha(build/'postal-graph.json'),runtime=[sha(f)for f in [scanner,ranker,poc/'target/release/joint-trial.exe',asset('sr'),asset('srtok'),asset('sr').with_name('head.json'),prior/'heads.onnx',root/'advisory.py',root/'search.py',root/'intervention.py',root/'postal_graph.py']]))
  self.db=sqlite3.connect(path)
  self.db.executescript("""
   PRAGMA foreign_keys=ON;
   CREATE TABLE IF NOT EXISTS assessment(seq INTEGER PRIMARY KEY,agency TEXT,kind TEXT,h TEXT,bundle TEXT,created INTEGER,expires INTEGER,payload TEXT);
   CREATE INDEX IF NOT EXISTS lookup ON assessment(agency,kind,h,bundle,seq);
   CREATE TABLE IF NOT EXISTS event(seq INTEGER PRIMARY KEY,assessment INTEGER REFERENCES assessment(seq),ev TEXT,at INTEGER,proof TEXT,ref INTEGER);
  """)
 def save(self,obj,ts=None,parent=None):
  t=now() if ts is None else ts
  key=identity(obj['agency'],obj['kind'],obj['sha256'])
  require(obj['grade']in ('C','S','O','REVIEW')and obj['advisory_only'] is True,'bad result')
  with self.db:
   if parent is not None:
    prior=self.db.execute('SELECT h FROM assessment WHERE seq=? AND agency=? AND bundle=?',(parent,org,self.bundle)).fetchone()
    require(prior and prior[0]!=key,'source copy not found or unchanged')
   cur=self.db.execute('INSERT INTO assessment(agency,kind,h,bundle,created,expires,payload)VALUES(?,?,?,?,?,?,?)',(org,obj['kind'],key,self.bundle,t,t+self.p['ttl_seconds'],json.dumps(obj,ensure_ascii=False)))
   i=cur.lastrowid
   if parent is not None:self.db.execute('INSERT INTO event(assessment,ev,at,ref)VALUES(?,?,?,?)',(i,'DERIVED_FROM',t,parent))
   return i
 def find(self,agency,kind,h,ts=None):
  h=identity(agency,kind,h);t=now()if ts is None else ts
  r=self.db.execute('SELECT seq,created,expires,payload FROM assessment WHERE agency=? AND kind=? AND h=? AND bundle=? ORDER BY seq DESC LIMIT 1',(agency,kind,h,self.bundle)).fetchone()
  if not r:return safe_missing('NOT_FOUND_FOR_CURRENT_POLICY')
  i,t0,end,raw=r
  if not t0<=t<end:return safe_missing('STALE')
  a=json.loads(raw);a.update(status='FOUND',assessment=i,policy_version=self.p['revision'],bundle=self.bundle,created_at=t0,expires_at=end)
  event=self.db.execute("SELECT ev FROM event WHERE assessment=? AND ev IN ('CLAIM','CONFIRMED_IN_TEST','REVOKED') ORDER BY seq DESC LIMIT 1",(i,)).fetchone()
  if event:
   a['protection']['publication']={'CLAIM':'UNVERIFIED','CONFIRMED_IN_TEST':'CONFIRMED_IN_TEST','REVOKED':'REVOKED'}[event[0]]
   if event[0]=='CONFIRMED_IN_TEST':
    a['protection']['signals'].remove('NO_VERIFIED_RELEASE');a['protection']['checks'].remove('VERIFY_PUBLICATION_AND_COPY')
    a['transfer']['reasons']=a['remaining_after_publication']+['EXTERNAL_APPROVAL_REQUIRED']
    a['transfer']['conditions']=a['protection']['checks']+['ECM_FINAL_APPROVAL']
    if not a['remaining_after_publication']:a['transfer']['advice']='REVIEW'
  a.pop('remaining_after_publication')
  return a
 def submit_claim(self,kind,h,reference):
  # Untrusted input can only create a pending claim, never approve a release.
  require(isinstance(reference,bytes) and len(reference)>0,'missing reference')
  obj=self.find(self.org,kind,h);require(obj['status']=='FOUND','unknown copy')
  with self.db:
   return self.db.execute('INSERT INTO event(assessment,ev,at,proof)VALUES(?,?,?,?)',(obj['assessment'],'CLAIM',now(),digest(reference))).lastrowid
 def close(self):self.db.close()
def main():
 parser=argparse.ArgumentParser()
 parser.add_argument('--agency',default=org,choices=[org])
 parser.add_argument('--kind',default='TEXT',choices=['FILE','TEXT'])
 sub=parser.add_subparsers(dest='action',required=True)
 c=sub.add_parser('classify');c.add_argument('path',type=Path);c.add_argument('--parent',type=int)
 q=sub.add_parser('lookup');q.add_argument('digest')
 k=sub.add_parser('claim');k.add_argument('digest');k.add_argument('reference_file',type=Path)
 a=parser.parse_args();p=options(load(config));l=Ledger(build/'local-postal.sqlite',p)
 try:
  if a.action=='classify':
   # Only complete plain UTF-8 text or an unchanged UTF-8 .txt file.
   require(a.kind=='TEXT' or a.path.suffix.lower()=='.txt','only .txt files are supported here')
   t=a.path.read_bytes().decode('utf8');obj=predict(Search(a.agency),t,a.kind,p)
   l.save(obj,parent=a.parent);h=obj['sha256']
  else:
   h=a.digest
   if a.action=='claim':l.submit_claim(a.kind,h,a.reference_file.read_bytes())
  print(json.dumps(l.find(a.agency,a.kind,h),ensure_ascii=False,indent=2))
 finally:l.close()
if __name__=='__main__':
 try:main()
 except Exception:
  print(json.dumps(safe_missing('NOT_EVALUATED'),ensure_ascii=False));sys.exit(2)