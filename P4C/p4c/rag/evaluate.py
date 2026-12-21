"""GraphRAG 판정과 검색을 평가 문장으로 채점한다.

    python -m p4c.rag.evaluate --criteria <criteria.json> --model <model.onnx> --tokenizer <tokenizer.json> \\
        --set eval/test.json [--out results.csv]

비교 대상:
  graphrag  검색한 후보의 조항만 대조(업무명 입력 없음)
  +job      지정 업무의 세부기준을 그래프로 따라가 후보에 더함
  flat      검색 없이 여덟 조항을 모두 대조(그래프 없는 대조군)
  default   지정 업무의 기준등급을 그대로 씀(대표등급 방식)
"""
import argparse
import csv
import json
from collections import Counter
from pathlib import Path

import numpy as np

from ..embed import Embedder
from ..features import char_similarity
from .graph import load_graph
from .judge import THRESHOLD, Judge


def grade_scores(rows, predicted):
    c = Counter((r["grade"], p) for r, p in zip(rows, predicted, strict=True))
    return dict(n=len(rows), right=sum(c[g, g] for g in "CSO"), unsafe=c["C", "O"] + c["S", "O"],
                excess=c["O", "C"] + c["O", "S"], mix=c["C", "S"] + c["S", "C"])


def pair_consistency(rows, predicted):
    """같은 내용을 다르게 쓴 쌍(P1·P2, O1·O2)이 같은 판정을 받은 수와 전체 쌍 수."""
    by_id = {r["id"]: p for r, p in zip(rows, predicted)}
    pairs = [(i, i[:-1] + "2") for i in by_id if i.endswith(("P1", "O1"))]
    return sum(by_id[a] == by_id[b] for a, b in pairs), len(pairs)


def hit_counts(rows, ranked):
    """근거 세부기준이 있는 문장 중 그 기준이 상위 1·3·5위 안에 든 수."""
    targets = [(r["rule"], ids) for r, ids in zip(rows, ranked) if "rule" in r]
    return {k: sum(rule in ids[:k] for rule, ids in targets) for k in (1, 3, 5)} | dict(n=len(targets))


def main(argv=None):
    p = argparse.ArgumentParser(prog="p4c.rag.evaluate")
    p.add_argument("--criteria", required=True)
    p.add_argument("--model", required=True)
    p.add_argument("--tokenizer", required=True)
    p.add_argument("--set", required=True, dest="path")
    p.add_argument("--threshold", type=float, default=THRESHOLD)
    p.add_argument("--out")
    args = p.parse_args(argv)

    rows = json.loads(Path(args.path).read_text(encoding="utf8"))
    graph = load_graph(args.criteria)
    embed = Embedder(args.model, args.tokenizer)
    judge = Judge(graph, embed, threshold=args.threshold)
    flat = Judge(graph, embed, top_k=None, threshold=args.threshold)

    results = dict(graphrag=[judge.judge(r["text"]) for r in rows],
                   job=[judge.judge(r["text"], r["job"] or None) for r in rows],
                   flat=[flat.judge(r["text"]) for r in rows])
    grades = {name: [v["grade"] for v in vs] for name, vs in results.items()}
    grades["default"] = [v["reference"] or "O" for v in results["job"]]

    print(f"{args.path}: {len(rows)} sentences, threshold {args.threshold}")
    print("method    right unsafe excess mix  same-pairs")
    for name in ("graphrag", "job", "flat", "default"):
        s = grade_scores(rows, grades[name])
        same, pairs = pair_consistency(rows, grades[name])
        print(f"{name:9} {s['right']:3}/{s['n']} {s['unsafe']:5} {s['excess']:6} {s['mix']:4}  {same}/{pairs}")
    if any("kind" in r for r in rows):
        print("right by kind (graphrag / job):")
        for kind in sorted({r["kind"] for r in rows}):
            idx = [i for i, r in enumerate(rows) if r["kind"] == kind]
            ok = [sum(grades[m][i] == rows[i]["grade"] for i in idx) for m in ("graphrag", "job")]
            print(f"  {kind}: {ok[0]}/{len(idx)}  {ok[1]}/{len(idx)}")

    # 검색만 따로: P4.063의 문자 유사도와 문장 벡터, 그리고 업무 지정(그래프 한 걸음)의 효과.
    ids = sorted(graph.criteria)
    chars = char_similarity([graph.criteria[i].subject for i in ids])([r["text"] for r in rows])
    by_chars = [[ids[j] for j in np.argsort(-row, kind="stable")[:5]] for row in chars]
    by_vector = [[i for i, _ in judge.retrieve(r["text"], 5)] for r in rows]
    by_graph = [v["candidates"] for v in results["job"]]
    print("retrieval of the expected criterion (top1 top3 top5 / n):")
    for name, ranked in (("char tf-idf (P4.063)", by_chars), ("sentence vector", by_vector), ("vector + task hop", by_graph)):
        h = hit_counts(rows, ranked)
        top5 = h[5] if name != "vector + task hop" else sum(r["rule"] in c for r, c in zip(rows, ranked) if "rule" in r)
        print(f"  {name:22} {h[1]:3} {h[3]:3} {top5:3} / {h['n']}")

    if args.out:
        with open(args.out, "w", encoding="utf-8-sig", newline="") as f:
            w = csv.writer(f)
            w.writerow(["id", "kind", "expected", "rule", "graphrag", "job", "flat", "default", "cited", "clause", "margin", "max_margin"])
            for i, r in enumerate(rows):
                v = results["job"][i]
                e = v["evidence"][0] if v["evidence"] else {}
                w.writerow([r["id"], r.get("kind", ""), r["grade"], r.get("rule", ""), *(grades[m][i] for m in ("graphrag", "job", "flat", "default")),
                            e.get("rule", ""), e.get("clause", ""), f"{e['margin']:.3f}" if e else "",
                            f"{max(c['margin'] for c in v['checks']):.3f}"])


if __name__ == "__main__":
    main()
