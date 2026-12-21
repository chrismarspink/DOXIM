from search import *
import argparse
samples=[
 '준법감시담당관실에서 해당 거래에 대한 의심거래 보고를 완료했다. 내부 확인용 보고 사실 기록이다.',
 '우체국에서 신입 직원을 위해 자금세탁방지와 고액현금거래 보고 제도 안내 교육을 진행한다.',
 '우체국은 국민을 위해 창구 이용 시간을 조정한다.',
 '이 시설의 노출은 국민의 생명에 위해를 가할 우려가 있다.',
 '우체국에서 신고 절차를 안내했으며 해당 자료는 의심거래 보고를 하지 않았다는 설명이다.',
 '우체국은 면접시험의 채점표에 응시자별로 각 심사위원의 평정을 기재했다.',
 '면접시험 채점표 빈 서식과 기입 방법을 소개하는 교육용 견본이다.',
 '준법감시담당관실에서 금융정보분석원에 의심거래를 보고할 예정이다. 고객에게 알리지 않도록 관리한다.'
]
def paired():
 z=load(root/'review/paired.json')['result']
 a=json.loads(z[z.index('['):z.rindex(']')+1])
 assert [j[0]for j in a]==list(range(8))and all(len(j)==5 for j in a)
 return [t for j in a for t in j[1:]]
def run(engine,tag,xs,X):
 t=time.perf_counter()
 grades=grade_only(xs,X);a=time.perf_counter()
 q=engine.query(org,xs,X);b=time.perf_counter()
 evidence=[engine.explain(v)for v in q];end=time.perf_counter()
 answer=[dict(scope=org,grade=g,search=s,evidence=e,authority='evidence_only',law_status='검토용·법적 판단 미수행')for g,s,e in zip(grades,q,evidence,strict=True)]
 dump(build/(tag+'-pred.json'),answer)
 print(tag,len(xs),round(a-t,2),round(b-a,2),round(end-b,3))
 return dict(n=len(xs),grade_replay=round(a-t,4),retrieval=round(b-a,4),generation=round(end-b,4),sha=sha(build/(tag+'-pred.json')))
def main():
 parser=argparse.ArgumentParser()
 parser.add_argument('--org',default=org,choices=[org])
 parser.add_argument('--text-file',type=Path)
 args=parser.parse_args()
 engine=Search(args.org)
 if args.text_file:
  x=args.text_file.read_text(encoding='utf-8-sig')
  if not x.strip() or len(tokenizer('srtok').encode(x).ids)>512:raise ValueError('short text only, no partial evaluation')
  net=util.session('sr');ids=np.array([tokenizer('srtok').encode(x).ids],dtype='int64')
  X=net.run(['sentence_embedding'],dict(input_ids=ids,attention_mask=np.ones_like(ids)))[0]
  result=engine.explain(engine.query(args.org,[x],X)[0])
  print(json.dumps(dict(organization=org,document=grade_only([x],X)[0],evidence=result,law_status='검토용·법적 판단 미수행'),ensure_ascii=False,indent=2))
  return
 saved={}
 for tag,xs in [('samples',samples),('paired',paired()),('val300',[q['model_input_text'] for q in rd('*VALIDATION*csv')]),('post300',[q['model_input_text']for q in rd('*BLIND_INPUT*csv')])]:
  if tag=='post300':
   X=np.load(prior/'post/postal.npy')[:len(xs)]
   require(sha(f('*BLIND_INPUT*csv'))==load(prior/'post/pre-score-lock.json')['input'],'physical input changed')
   require(sha(prior/'post/postal.npy')==load(prior/'post/postal-index.json')['sha'],'original embedding changed')
  else:X=enc(xs,tag)
  saved[tag]=run(engine,tag,xs,X)
 dump(build/'run-lock.json',dict(profiles=profile_digest,inputs={p.name:sha(p)for p in (ont,ranker,root/'src/main.rs',root/'src/fable.rs',root/'search.py',root/'postal_graph.py',root/'run62.py',build/'postal-graph.json')},outputs=saved))
if __name__=='__main__':main()