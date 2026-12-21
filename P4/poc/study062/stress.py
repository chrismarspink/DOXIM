"""Title/body swap-free diagnostic. Same labels, no modification to graph or grader."""
from search import *
from score62 import ids
from intervention import recommendation,shadow
def run():
 engine=Search(org);src=rd('*BLIND_INPUT*csv')
 # no gold supplied to ranking or grade stage
 variants={}
 for field in ['document_title','document_body']:
  xs=[q[field]for q in src];X=enc(xs,field)
  grades=grade_only(xs,X);e=engine.query(org,xs,X)
  variants[field]=[dict(grade=a,search=r,evidence=engine.explain(r))for a,r in zip(grades,e)]
  dump(build/(field+'-stress.json'),variants[field])
 variants['full']=load(build/'post300-pred.json')
 y=[t['gold_label']for t in ids()['post300']];rows=[]
 for k,v in variants.items():
  for mode in ('base','probe','graph','peer_agreement'):
   z=[shadow(a,recommendation(a)[mode]) for a in v]
   rows.append(dict(variant=k,method=mode,correct=sum(a==b for a,b in zip(y,z)),risk=sum(a!='O' and b=='O' for a,b in zip(y,z))))
 print(rows);csvfile('stress.csv',rows)
if __name__=='__main__':run()