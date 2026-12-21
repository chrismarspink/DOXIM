from engine import *
def exercise(g,n,c,**kw):
 q=request(c,origin='exercise',reference=g.nodes[n]['trial_grade'],allow_up=g.has_edge(n,n+':up'),allow_down=g.has_edge(n,n+':down'),evidence_id='fixture')
 q.update(kw);return q
if __name__=='__main__':
 m=Engine();m.restore()
 examples=[
 (exercise(m.g,'W17','S',applicable='S'),'CHECK_UP','S'),
 (exercise(m.g,'W9','C',applicable='C'),'CHECK_UP','C'),
 (exercise(m.g,'W9','S',applicable='S'),'KEEP','S'),
 (exercise(m.g,'W9','O',applicable='O'),'DOWN_NOT_SUPPORTED',None),
 (exercise(m.g,'W9','O',applicable='O',public_scope_checked=True,residual_checked=True),'CHECK_DOWN','O'),
 (exercise(m.g,'W9','O',combined_risk=True),'CHECK_COMBINATION',None),
 (exercise(m.g,'W9','C',conflict=True),'CONFLICT',None),
 (exercise(m.g,'W9','O',origin='inferred'),'NO_CONFIRMED_REFERENCE',None),
 (request('O',complete=False),'INCOMPLETE',None),
 (request('O',agency='other'),'REJECTED',None),
 (request('O',requester='arbitrary'),'REJECTED',None),
 (exercise(m.g,'W9','S',applicable='O',public_scope_checked=True,residual_checked=True),'CONTRADICTORY_PROTECTION',None)]
 resp=rust([q for q,_,_ in examples])
 for (q,s,p),r in zip(examples,resp):
  assert r['status']==s and r.get('proposal')==p and not r['confirmed_grade'] and r['transfer']=='DENY_PENDING_AUTHORITY',(q,s,p,r)
 from run62 import samples
 v=vectors(samples);rr=m.results(samples,v)
 assert all(t['arm']['D'][0]in 'CSO' for t in rr)
 print('Pilot checks',len(resp),'demo docs',len(rr))
 write(home/'pilot.json',dict(tests=resp,synthetic_demo_count=len(rr)))