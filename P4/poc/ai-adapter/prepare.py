"""Offline packaging only. No test answers, tuning or inference code in this export."""
from pathlib import Path
import hashlib,json,numpy as np,onnx as ox
from onnx import helper as h,TensorProto as T,numpy_helper as nh
root=Path(__file__).resolve().parent.parent
work=root/'local-out'
out=work/'p4-054'
out.mkdir(exist_ok=True)
def load(f):return json.loads(f.read_text(encoding='utf-8-sig'))
def save(p,x):p.write_text(json.dumps(x,ensure_ascii=False,indent=1),encoding='utf8')
def sha(x):
 with x.open('rb') as f:return hashlib.file_digest(f,'sha256').hexdigest()
base=root/'judge044/baseline-044/pack'
import os
dist=Path(os.environ['P4_DOCSIM_DIST'])
sr=Path(os.environ['P4_DOCSIM_MODELS'])
eg=dist/'models/eg1jev-ofc_s0'
ko=base/'G/standalone.onnx'
pair=work/'p4-052/pair-head.npz'
proj=work/'p4-048/retrieval.npz'
meta=load(root/'study052/training.json')
assert sha(ko)==meta['net'] and sha(pair)==meta['sha'] and sha(proj)==load(root/'study048/train.json')['sha']
net=ox.load(ko)
for i in [8,11]:
 name='/bb/encoder/layer.%s/output/LayerNorm/LayerNormalization_output_0'%i
 net.graph.output.append(h.make_tensor_value_info(name,T.FLOAT,[1,'tokens',256]))
ox.save(net,out/'ko.onnx')
def export(filename,a,b,w,ops):
 types=lambda n,k:h.make_tensor_value_info(n,T.FLOAT,[1,k])
 model=h.make_model(h.make_graph([h.make_node(op,args,[name]) for op,args,name in ops],filename,[types('x',a)],[types('y',b)],[nh.from_array(np.array(v,dtype=np.float32),name=k) for k,v in w.items()]),opset_imports=[h.make_opsetid('',17)],ir_version=9)
 ox.checker.check_model(model)
 ox.save(model,out/filename)
d=dict(np.load(pair))
for k in ['w0','w1']:d[k]=d[k].T
export('relation.onnx',2048,3,d,[('Sub',['x','mean'],'a'),('Div',['a','sd'],'b'),('MatMul',['b','w0'],'c'),('Add',['c','b0'],'d'),('Tanh',['d'],'e'),('MatMul',['e','w1'],'f'),('Add',['f','b1'],'g'),('Softmax',['g'],'y')])
p=dict(np.load(proj))
export('projection.onnx',512,192,{'center':p['center'],'w':p['projection'].T},[('Sub',['x','center'],'a'),('MatMul',['a','w'],'y')])
head=load(sr/'head.json')
g=head['grade_head']
assert g['labels']==['C','O','S'] and g['strategy']=='multinomial'
export('setfit.onnx',768,3,{'w':np.array(g['coef']).T,'b':g['intercept']},[('MatMul',['x','w'],'a'),('Add',['a','b'],'y')])
profiles=load(root/'study048/profiles.json')
paths={x[0]:' '.join([x[4],x[6],x[7]]) for x in load(work/'p4-045/index.json')['paths'] if x[0].startswith('FOI-')}
assert len(paths)==8
rules=[]
for x in profiles:
 for k in ['c','s']:
  rules.append(dict(org=x['site'],id=str(100000+len(rules)),grade=k.upper(),text=x[k+'t']+' '+x[k+'x'],parent='FOI-'+str(x[k])))
for x in load(work/'p4-052/holdout-rules.json'):
 rules.append(dict(org=x['org'],id=str(x['id']),grade=x['grade'],text=x['text'],parent='FOI-'+str(x['path'][0])))
assert len(rules)==76
import re
prompt=load(root/'study053/review/challenge.json')['prompt']
refs=re.findall(r'(?m)^([0-7]) (.+?) \(([CS])\)$',prompt)
assert len(refs)==8
for (i,t,g),j in zip(refs,[3,5,3,8,4,6,2,7]):
 rules.append(dict(org='challenge',id=i,grade=g,text=t,parent='FOI-'+str(j)))
save(out/'ontology.json',dict(paths=paths,rules=rules))
files={'ort':dist/'onnxruntime.dll','ko':out/'ko.onnx','vocab':base/'assets/tokenizer.json','sr':sr/'ko-sroberta-multitask_int8.onnx','srtok':sr/'tokenizer.json','eg':eg/'model_int8.onnx','weights':eg/'model_int8.onnx.data','egtok':eg/'tokenizer.json','ep':eg/'prompt.json','cal':eg/'calibration.json','pair':out/'relation.onnx','proj':out/'projection.onnx','srhead':out/'setfit.onnx','ontology':out/'ontology.json'}
for path,ref in [(files['sr'],load(root/'study053/onnx-stats.json')['setfit_model']),(sr/'head.json',load(root/'study053/onnx-stats.json')['setfit_head']),(files['eg'],load(root/'study053/eg-stats.json')['model']),(files['weights'],load(root/'study053/eg-stats.json')['weights'])]:assert sha(path)==ref
save(out/'pack.json',{k:{'path':str(p),'sha256':sha(p)} for k,p in files.items()})
print('Exported',len(files),'assets and',len(rules),'test criteria.')
# The lab holds everything except ONNX Runtime constant across the two runs.
(out/'v130/files').mkdir(exist_ok=True,parents=True)
bundle=load(out/'pack.json')
dll=base/'assets/onnxruntime.dll'
bundle['ort']={'path':str(dll),'sha256':sha(dll)}
save(out/'v130/pack.json',bundle)
