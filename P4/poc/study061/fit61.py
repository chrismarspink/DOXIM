"""Fit three independent linear heads over the immutable encoder in the trial."""
from lab61 import *
from sklearn.linear_model import LogisticRegression as LR
def fit():
 legacy=load(prior/'training.json');X=np.load(prior/'training.npy')
 assert sha(prior/'training.npy')==load(prior/'training-index.json')['sha']
 assert sha(prior/'training.json')==load(poc/'study060/fit-manifest.json')['training_sha']
 ai=np.asarray([z['src']=='legacy' or z['src'].startswith('API_') for z in legacy])
 gold=np.array([z['g'] for z in legacy])[ai]
 protected=gold!='O';Z=X[ai]
 seen=[norm(z['text']) for z,w in zip(legacy,ai) if w]
 pairs=[];test={norm(x['text']) for x in load(prior/'inputs.json')+load(work/'sites-input.json')}
 assert not set(seen)&test
 assert len(gold)==2266
 for comp in 'abc':
  for j in range(2):
   q=generated(f'{comp}-vocab-{j}.json');assert len(q)==20
   for theme,s,o in q:
    assert len(norm(s))>8 and len(norm(o))>8 and norm(o)!=norm(s)
    pairs.append((norm(theme),s,o))
 texts=[x for t,p,a in pairs for x in [p,a]]
 ys=set(norm(t) for t in texts)
 assert not ys&test and not ys&set(seen)
 topics=sorted(set(t for t,_,_ in pairs),key=lambda t:stamp('group61'+t))
 calibration=set(topics[:len(topics)//4])
 valid=np.array([r[0] in calibration for r in pairs])
 assert 15<=sum(valid)<=50 and len(set(norm(v) for t,p,a in pairs if t in calibration for v in (p,a)) & set(norm(v) for t,p,a in pairs if t not in calibration for v in (p,a)))==0
 E=embed(texts,'contrast')
 m=LR(C=4.,max_iter=5000).fit(Z,protected.astype(int))
 # S versus C independent of the agency lookup. Positive is C.
 cs=LR(C=4.,max_iter=5000).fit(Z[protected],(gold[protected]=='C').astype(int))
 # Conditional pair preference: direction is toward legitimate general text.
 D=E[1::2]-E[::2]
 xp=D[~valid];L=len(xp)
 pref=LR(C=1.,fit_intercept=False,max_iter=5000).fit(np.vstack([xp,-xp]),np.repeat([1,0],L))
 w=pref.coef_[0]
 mid=(E[::2]+E[1::2])/2
 center=float(np.mean(mid[~valid]@w))
 scores=E@w-center
 gate=max(0.,float(scores[::2][valid].max()))
 def stats(mask):
  return dict(pairs=int(mask.sum()),order_ok=int(np.sum(D[mask]@w>0)),strong_O=int(np.sum(scores[1::2][mask]>gate)),false_O=int(np.sum(scores[::2][mask]>gate+1e-5)))
 weights=np.stack([m.coef_[0],cs.coef_[0],w]).astype('float32')
 bias=np.array([m.intercept_[0],cs.intercept_[0],-center],dtype='float32')
 np.savez(work/'heads.npz',W=weights,b=bias)
 from onnx import load as readmodel,save,checker,numpy_helper
 net=readmodel(asset('srhead'))
 for z in net.graph.initializer:
  assert z.name in ('w','b')
  z.CopyFrom(numpy_helper.from_array(weights.T.copy() if z.name=='w' else bias,z.name))
 checker.check_model(net);save(net,str(work/'heads.onnx'))
 meta=dict(base=collections.Counter(gold.tolist()),encoder_sha=sha(asset('sr')),train_original_sha=sha(prior/'training.json'),train_count=len(Z),unique_pair_texts=len(ys),pair_train=stats(~valid),calibration=stats(valid),calib_groups=len(calibration),total_groups=len(topics),strict_threshold=gate,fit_seed='group61',model_hash=sha(work/'heads.onnx'),model_bytes=(work/'heads.onnx').stat().st_size,overlap=0,fit_source_sha=[sha(p) for p in sorted((here/'generated').glob('*vocab*.json'))])
 dump('heads.json',meta)
 print(meta['base'],meta['pair_train'],meta['calibration'],round(gate,3))
if __name__=='__main__':fit()