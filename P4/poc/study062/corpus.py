"""Local postal-only rulebook and training split. No scoring labels or master CSV in this module."""
import sys,os,hashlib,json,collections,time,unicodedata,re,csv
from pathlib import Path
for var in ('OPENBLAS_NUM_THREADS','OMP_NUM_THREADS','MKL_NUM_THREADS'):os.environ[var]='1'
root=Path(__file__).resolve().parent
poc=root.parent
sys.path.insert(0,str(poc/'study061'))
from post61 import f,rd,sha,load,dump,norm,tokenizer,asset,util,scorehead,np,csvfile
from collections import Counter,defaultdict
site='우정사업본부'
build=poc/'local-out/p4-062';build.mkdir(exist_ok=True)
prior=poc/'local-out/p4-061'
ont=prior/'post/post-ontology.json'
org_hash='2720d35f0c9eac863bfb791138cd330f1c02ab3285d32ac9e1befb399420caaf'
def book():
 b=load(ont)
 assert b['org']==site and b['sha256']==org_hash and all(r['org']==site for r in b['rules'])
 assert len(b['rules'])==235
 return b
def train():return rd('*TRAIN*.csv')
def enc(xs,key):
 prev=util.work
 try:
  util.work=build
  return util.embeddings(xs,key,3)
 finally:util.work=prev
def normal(x):
 m=np.linalg.norm(x,axis=1,keepdims=True)
 assert np.isfinite(m).all() and (m>0).all()
 return x/m
def training():
 data=train()
 txt=[a['model_input_text']for a in data]
 assert len(set(map(norm,txt)))==len(txt)==2400
 V=enc(txt,'train')
 assert len(V)==len(data)
 print('train',V.shape)
def reference():
 rules=book()['rules']
 txt=[x['text'] for x in rules]
 return enc(txt,'post235')
def validation():
 xs=[a['model_input_text']for a in rd('*VALIDATION*.csv')]
 return enc(xs,'val300')
if __name__=='__main__':
 training();reference();validation()