"""P4.063 원본 engine.py를 고치지 않고 불러온다.

원본은 import 시점에 기관 자료와 모델 자산을 요구한다. 그 의존 모듈(catalog, corpus, search)만
대역으로 바꾸고, 계산에 쓰이는 원본 함수(normal, top, matchinfo)는 원본 소스에서 그대로 꺼내 쓴다.
"""
import ast
import csv
import hashlib
import json
import re
import sys
import types
import unicodedata
from collections import Counter
from pathlib import Path

import networkx as nx
import numpy as np

POC = Path(__file__).resolve().parents[2] / "P4" / "poc"


def _functions(path, names):
    tree = ast.parse(path.read_text(encoding="utf8"))
    picked = [n for n in tree.body if isinstance(n, ast.FunctionDef) and n.name in names]
    assert {n.name for n in picked} == set(names), path
    scope = dict(np=np, re=re, unicodedata=unicodedata)
    exec(compile(ast.Module(picked, []), str(path), "exec"), scope)
    return [scope[n] for n in names]


def _sha(path):
    return hashlib.sha256(Path(path).read_bytes()).hexdigest()


def _stamp(s):
    return hashlib.sha256(s.encode()).hexdigest()


def _require(ok, why):
    if not ok:
        raise ValueError(why)


def load_engine(work, graph, train_texts, train_embeddings, train_labels):
    """합성 자료를 원본이 기대하는 파일 배치로 놓고 원본 Engine 클래스를 돌려준다."""
    out, build = work / "out", work / "build"
    out.mkdir()
    build.mkdir()
    pack = dict(sr=dict(sha256="sr"), srtok=dict(sha256="tok"))
    np.save(build / "train.npy", train_embeddings)
    digest = _stamp(json.dumps(train_texts) + pack["sr"]["sha256"] + pack["srtok"]["sha256"])
    (build / "train-index.json").write_text(json.dumps(dict(sha=_sha(build / "train.npy"), digest=digest)))
    rows = [dict(model_input_text=t, primary_rule=l) for t, l in zip(train_texts, train_labels)]

    def load(p):
        return json.loads(Path(p).read_text(encoding="utf8"))

    catalog = types.ModuleType("catalog")
    catalog.__dict__.update(json=json, sys=sys, csv=csv, hashlib=hashlib, Counter=Counter, nx=nx, Path=Path,
                            home=work, poc=work, out=out, build=build, org="우정사업본부", sha=_sha, load=load,
                            require=_require, catalog=lambda: graph)
    (normal,) = _functions(POC / "study062" / "corpus.py", ["normal"])
    top, matchinfo = _functions(POC / "study062" / "search.py", ["top", "matchinfo"])
    corpus = types.ModuleType("corpus")
    corpus.__dict__.update(normal=normal, train=lambda: rows, tokenizer=None, asset=None, prior=None,
                           util=types.SimpleNamespace(stamp=_stamp, pack=pack))
    search = types.ModuleType("search")
    search.__dict__.update(grade_only=None, top=top, matchinfo=matchinfo)

    stubs = dict(catalog=catalog, corpus=corpus, search=search)
    saved = {k: sys.modules.get(k) for k in stubs}
    sys.modules.update(stubs)
    try:
        engine = types.ModuleType("p4_engine")
        source = (POC / "study063" / "engine.py").read_text(encoding="utf8")
        exec(compile(source, "P4/poc/study063/engine.py", "exec"), engine.__dict__)
    finally:
        for k, v in saved.items():
            if v is None:
                del sys.modules[k]
            else:
                sys.modules[k] = v
    return engine.Engine
