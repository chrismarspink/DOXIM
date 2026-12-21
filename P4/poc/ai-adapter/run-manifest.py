from bench import *
from pathlib import Path
import csv
report={'binary':sha(exe),'schema':sha(root.parent/'contracts/ai-adapter/response.schema.json'),'sources':{str(p):sha(p) for p in [Path('Cargo.lock'),Path('src/main.rs'),Path('src/model.rs'),root/'judge044/src/detect.rs',root/'judge044/src/lib.rs',root/'study052/policy.json',root/'judge044/baseline-044/src/tok.rs',root/'judge044/graph.json',root/'judge044/direct.json']},'runtime_packs':{}}
report['sources']={str(Path(k).relative_to(root)) if Path(k).is_absolute() else k:v for k,v in report['sources'].items()}
for v,f in [('1.29',out),('1.30',out/'v130')]:
 a=load(f/'pack.json')
 assert all(sha(Path(x['path']))==x['sha256'] for x in a.values())
 report['runtime_packs'][v]={n:t['sha256'] for n,t in a.items()}
assert [k for k,x in report['runtime_packs']['1.29'].items() if x!=report['runtime_packs']['1.30'][k]]==['ort']
report['score_files']={p:sha(Path(p)) for p in ['scores.json','blind-results.json','audit.json','integration.json','contract-check.json','comparison.csv','review/blind.json']}
write(Path('run-manifest.json'),report)
print('hashes OK')