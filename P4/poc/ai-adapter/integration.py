"""Plain text, same local file, registry and failure cases, using a real Rust process."""
from bench import *
import tempfile
def invoke(tmpdir,rows):
 inp=''.join(json.dumps(r,ensure_ascii=False)+'\n' for r in rows)
 p=subprocess.run([str(exe),str(tmpdir),'challenge'],input=inp.encode(),stdout=subprocess.PIPE,stderr=subprocess.PIPE,check=True,creationflags=getattr(subprocess,'CREATE_NO_WINDOW',0))
 out=list(map(json.loads,p.stdout.splitlines()))
 assert len(out)==len(rows)
 return out
def run():
 text=docs()[-1]['text']
 base={'schema_version':'1.0-draft','request_id':'sample','task':'triage','model':'sroberta-setfit','input':{'type':'TEXT','text':text}}
 def file(k):return dict(base,input=dict(type='FILE',file_id=k))
 report={}
 with tempfile.TemporaryDirectory(dir=out) as d:
  folder=Path(d);files=folder/'files';files.mkdir()
  conf=load(out/'v130/pack.json')
  write(folder/'pack.json',conf)
  (files/'sample.txt').write_bytes(text.encode())
  (files/'bad.txt').write_bytes(bytes([0xff,0xff]))
  rows=[]
  for m in ['sroberta-setfit','koelectra','eg1-jev']:
   rows.extend([dict(base,model=m),dict(file('sample'),model=m)])
  rows+=[file('../other'),file('bad'),file('unavailable'),dict(base,model='forbidden-external'),dict(base,grade='O'),dict(base,input=dict(type='TEXT',text='비공개 ' * 1500)),dict(base,input=dict(type='TEXT',text=''))]
  r=invoke(folder,rows)
  for i in (0,2,4):
   assert r[i]==r[i+1] and r[i]['coverage']=='COMPLETE'
   report[r[i]['model']]=r[i]['grade']
  for i in [6,7,8,11,12]:
   assert r[i]['coverage']=='INCOMPLETE' and r[i]['grade']=='REVIEW'
  assert r[9]['error']=='UNKNOWN_MODEL' and r[10]['error']=='INVALID_REQUEST'
  conf['ontology']['sha256']='0'*64
  write(folder/'pack.json',conf)
  failed=invoke(folder,[base])[0]
  assert failed['ontology']['status']=='UNAVAILABLE' and failed['grade']=='REVIEW'
  write(Path('integration.json'),dict(same_text_and_file=report,invalid_file=3,disallowed=2,empty=1,over_limit=r[11]['reasons'],ontology_mismatch=failed['grade'],binary_sha256=sha(exe)))
  print(report,'failure cases OK')
if __name__=='__main__':run()