"""Local sequential tests. No labels or clauses in the adapter requests."""
from pathlib import Path
import sys,os,json,hashlib,subprocess,time,statistics,psutil
lab=Path(__file__).resolve().parent
base=lab.parent
work=base/'local-out'
out=work/'p4-059'
exe=base/'target/release/promote-nli-trial.exe'
def load(f):return json.loads(Path(f).read_text(encoding='utf-8-sig'))
def dump(f,x):Path(f).write_text(json.dumps(x,indent=1,ensure_ascii=False),encoding='utf8')
def sha(f):
 with Path(f).open('rb') as fp:return hashlib.file_digest(fp,'sha256').hexdigest()
def challenge(p):
 return json.loads(load(p)['result'].strip().removeprefix('```json').removesuffix('```'))
def docs():
 a=load(work/'p4-052/reg-inputs.json')+load(work/'p4-052/fresh-inputs.json')
 for s in (base/'study053/review/challenge.json',base/'ai-adapter/review/blind.json',base/'nli055/review/new24.json'):
  a.extend([dict(text=x[-1],site='challenge') for x in challenge(s)])
 assert len(a)==1020 and len(set(x['text'] for x in a))==1020
 return a
modes=['review','strict','paired','alert','single']
def trial(mode,inputs,tag,indices):
 folder=out/tag;folder.mkdir(exist_ok=True)
 reports=[];latency=[];peak=0
 warm=indices[:10]
 path=folder/(mode+'.jsonl')
 def request(i):
  row=inputs[i]
  return (json.dumps(dict(schema_version='1.0-draft',request_id='r'+str(i),model='sroberta-setfit',task=row['site'],input=dict(type='TEXT',text=row['text'])),ensure_ascii=False)+'\n').encode()
 with path.open('wb') as logs:
  start=time.perf_counter()
  child=subprocess.Popen([str(exe),str(out),'--lab',mode],stdin=subprocess.PIPE,stdout=subprocess.PIPE,stderr=logs,creationflags=getattr(subprocess,'CREATE_NO_WINDOW',0))
  proc=psutil.Process(child.pid)
  try:
   for j,i in enumerate(warm+indices):
    msg=request(i);t=time.perf_counter()
    child.stdin.write(msg);child.stdin.flush()
    buf=child.stdout.readline()
    dt=1000*(time.perf_counter()-t)
    report=json.loads(buf)
    if j==0:cold=1000*(time.perf_counter()-start)
    assert report.get('request_id')=='r'+str(i) and report.get('coverage')=='COMPLETE',(i,str(report)[:550])
    assert report['ontology']['status']=='CHECKED' and report['storage']==report['transfer']=='EXTERNAL_POLICY'
    peak=max(peak,proc.memory_info().peak_wset)
    if j>=len(warm):
     reports.append(report);latency.append(dt)
     if len(reports)%300==0:print(mode,len(reports),round(sum(latency)/1000,2),flush=True)
   child.stdin.close(); assert child.wait(timeout=30)==0
  finally:
   if child.poll() is None:child.kill()
 audit=[json.loads(x) for x in path.read_text(encoding='utf8').splitlines()]
 assert len(audit)==len(reports)+len(warm)
 for i,u,v in zip(indices,reports,audit[len(warm):]):
  assert u['request_id']==v['id']=='r'+str(i)
  expected=v['initial']=='O'
  assert v['variants'][mode]==u['grade'] and sorted(v['variants'])==sorted(modes)
  assert v['arm']==mode and len(v['pair'])==(3 if expected else 0)
  assert any(e['rule_id'] in (v['top'],'LAB_RANK1/'+v['top'],'LAB_NLI/'+v['top']) and e['source_ref']==inputs[i]['site']+':'+v['parent'] for e in u['evidence'])
  assert all(0<=e['start']<e['end']<=len(inputs[i]['text']) for e in u['evidence'])
 dump(folder/(mode+'.json'),dict(exe=sha(exe),warmup=len(warm),cold_ms=cold,ms=latency,peak_wset=peak,replies=reports))
 print(tag,mode,len(reports),round(statistics.median(latency),2),round(peak/2**20,1))

def fresh():return challenge(base/'alarm056/review/fresh.json')
def extra(tag):return challenge(base/'split058/review/blind.json' if tag=='blind' else lab/'review/unseen.json')
def pick(tag):
 if tag in ('blind','unseen'):
  x=[dict(text=r[-1],site='challenge') for r in extra(tag)]
  assert len(x)==len(set(j['text'] for j in x))==24
  return x,list(range(24))
 if tag=='quick':
  x=[dict(text=r[-1],site='challenge') for r in fresh()]
  assert len(x)==len(set(v['text'] for v in x))==24
  return x,list(range(24))
 assert tag in ('main','repeat')
 return docs(),list(range(1020) if tag=='main' else range(900,1020))
if __name__=='__main__':
 tag,mode=sys.argv[1:3]
 assert mode in modes
 keys=['sr','srhead','srtok','ort','ontology','nli','nlitok']
 source=load(work/'p4-055/pack.json')
 p={key:source[key] for key in keys}
 assert all(v['sha256']==sha(v['path']) for v in p.values())
 assert p['nli']['sha256']==load(base/'nli055/export-check.json')['model_sha']
 if not (out/'pack.json').exists():dump(out/'pack.json',p)
 assert p==load(out/'pack.json') and sha('PLAN.md')
 assertions=load(lab/'assertions.json')
 assert assertions['ontology_sha256']==p['ontology']['sha256']
 assert len(assertions['rules'])==84 and sha(lab/'assertions.json')==sha(base/'split058/assertions.json')
 assert p==load(work/'p4-058/pack.json')
 if not (out/'assertions.json').exists():dump(out/'assertions.json',assertions)
 assert load(out/'assertions.json')==assertions
 inputs,ids=pick(tag)
 trial(mode,inputs,tag,ids)
 if tag=='quick':
  g=[r[1] for r in fresh()]
  y=[v['grade'] for v in load(out/tag/(mode+'.json'))['replies']]
  logs=[json.loads(x) for x in (out/tag/(mode+'.jsonl')).read_text().splitlines()[10:]]
  print('quick: correct, review, protected-to-O, calls',sum(a==b for a,b in zip(g,y)),y.count('REVIEW'),sum(a!='O' and b=='O' for a,b in zip(g,y)),sum(bool(t['pair']) for t in logs))