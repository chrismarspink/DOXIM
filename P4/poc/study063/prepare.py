"""Isolate model inputs and evaluation keys. Never inspect input labels in inference."""
from catalog import *
from corpus import rd,train,norm,tokenizer
from random import Random
cases={'A':'소송','B':'비상계획 수립','C':'청사관리','D':'채용','E':'예산편성 및 집행','F':'국제우편 관련 법령 제개정'}
def make():
 base=rd('*BLIND_INPUT*csv');val=rd('*VALIDATION*.csv')
 seen=set();tok=tokenizer('srtok')
 def freeze(tag,records):
  assert set(records[0])=={'txt','job'}
  sizes=[]
  for r in records:
   key=norm(r['txt']);assert key and key not in seen
   seen.add(key);sizes.append(len(tok.encode(r['txt']).ids))
  assert max(sizes)<=512 and min(sizes)>2
  write(out/(tag+'.json'),records)
  return dict(n=len(records),bytes=sum(len(r['txt'].encode()) for r in records),max_tokens=max(sizes),sha=sha(out/(tag+'.json')))
 meta={}
 for name,rows in [('train',train()),('post300',base),('val300',val)]:
  meta[name]=freeze(name,[dict(txt=t['model_input_text'],job='')for t in rows])
 for ch in ['b','c']:
  resp=load(home/'generated'/(ch+'-test-0.json'));raw=resp['txt']
  a=json.loads(raw[raw.index('['):raw.rindex(']')+1])
  assert [q[0][0] for q in a]==list(cases)
  pairs=[]
  for row in a:
   code=row[0][0];assert len(row)==7
   for j,t in enumerate(row[1:]):
    item=dict(txt=t,job=cases[code])
    pairs.append((item,dict(gold=('C' if code in 'ABC' else 'S') if j%2==0 else 'O',family=code)))
  Random(63).shuffle(pairs);tag='new_'+ch
  meta[tag]=freeze(tag,[a for a,b in pairs]);meta[tag]['generator']=resp['meta']['model']
  write(out/(tag+'-answers.json'),[b for a,b in pairs])
 write(home/'inputs.json',meta)
 print(meta)
if __name__=='__main__':make()