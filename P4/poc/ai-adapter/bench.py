"""Run unlabelled local inputs through the JSONL executable. Timing includes per-item IO."""
from pathlib import Path
import hashlib,json,psutil,subprocess,sys,time
root=Path(__file__).resolve().parent.parent
tmp=root/'local-out'
out=tmp/'p4-054'
exe=root/'target/release/ai-adapter.exe'
def load(p):return json.loads(p.read_text(encoding='utf-8-sig'))
def write(p,o):p.write_text(json.dumps(o,ensure_ascii=False,indent=1),encoding='utf8')
def sha(p):
 with p.open('rb') as f:return hashlib.file_digest(f,'sha256').hexdigest()
def docs():
 records=load(tmp/'p4-052/reg-inputs.json')+load(tmp/'p4-052/fresh-inputs.json')
 ch=json.loads(load(root/'study053/review/challenge.json')['result'])
 return records+[dict(text=a[-1],site='challenge') for a in ch]
def bench(m,n,tag):
 texts=docs()[:n]
 folder=out/tag;folder.mkdir(exist_ok=True)
 start=time.perf_counter()
 diag=folder/(m+'-audit.jsonl')
 argv=[str(exe),str(out),'--lab']
 with diag.open('wb') as log:
  proc=subprocess.Popen(argv,stdin=subprocess.PIPE,stdout=subprocess.PIPE,stderr=log,creationflags=getattr(subprocess,'CREATE_NO_WINDOW',0))
  pr=psutil.Process(proc.pid);ms=[];answers=[];peak=0
  try:
   for i,x in enumerate(texts):
    req=dict(schema_version='1.0-draft',request_id='r'+str(i),task=x['site'],model=m,input=dict(type='TEXT',text=x['text']))
    payload=(json.dumps(req,ensure_ascii=False)+'\n').encode()
    t=time.perf_counter()
    proc.stdin.write(payload);proc.stdin.flush()
    raw=proc.stdout.readline()
    if not raw:raise ValueError('worker quit before reply')
    y=json.loads(raw);ms.append((time.perf_counter()-t)*1e3)
    assert y['request_id']==req['request_id'] and 'grade' in y, str(y)[:150]
    answers.append(y)
    peak=max(peak,pr.memory_info().peak_wset)
    if (i+1)%150==0:print(m,i+1,round(time.perf_counter()-start,1))
    if y['coverage']!='COMPLETE' and i<4:print(y['reasons']);break
   proc.stdin.close()
   assert proc.wait(timeout=30)==0
  finally:
   if proc.poll() is None:proc.kill()
 elapsed=time.perf_counter()-start
 write(folder/(m+'.json'),answers)
 write(folder/(m+'-time.json'),dict(n=len(answers),peak=peak,exe=sha(exe),ms=ms,elapsed=elapsed))
 print(m,len(answers),round(elapsed,2),round(peak/2**20,1),len(diag.read_bytes().splitlines()),answers[0]['grade'])
 assert len(answers)==len(texts)
if __name__=='__main__':
 import os
 if os.environ.get('P4_TEST_ORT')=='1.30':out=out/'v130'
 for m in sys.argv[3:]:bench(m,int(sys.argv[1]),sys.argv[2])
