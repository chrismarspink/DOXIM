"""채점. 예측을 파일로 고정한 뒤에만 정답을 읽는다.

문서별 행(per-item)에서 집계(scores)와 방법 간 변화(deltas)를 계산한다. 열 이름과 계산식은
P4.063의 공개 CSV와 같아서, 같은 함수로 P4의 per-item.csv도 그대로 다시 채점할 수 있다.
"""
import csv
from collections import Counter
from pathlib import Path

GRADES = "CSO"
FIXED = ("tag", "mode", "row", "expected", "reference")
PAIRS = [("frozen", "D"), ("A", "B"), ("A", "D"), ("B", "C"), ("C", "D"), ("shuffled", "D"), ("rewired", "D")]
JOB_ARMS = ("B", "C", "D")  # 업무명 입력의 영향을 받는 방법


def read_csv(path):
    with Path(path).open(encoding="utf-8-sig", newline="") as f:
        return list(csv.DictReader(f))


def write_csv(path, rows):
    with Path(path).open("w", encoding="utf-8-sig", newline="") as f:
        w = csv.DictWriter(f, fieldnames=list(rows[0]))
        w.writeheader()
        w.writerows(rows)


def item_rows(tag, mode, truth, references, predictions, extra=None):
    """예측(Study.predict의 결과)과 정답을 문서별 행으로 만든다. references는 {행 번호(0부터): 세부기준 ID}."""
    from .model import grade

    rows = []
    for i, (expected, p) in enumerate(zip(truth, predictions, strict=True)):
        row = dict(tag=tag, mode=mode, row=i + 1, expected=expected, reference=references.get(i, ""))
        row.update({name: values[i] for name, values in (extra or {}).items()})
        row.update({name: grade(label) for name, label in p["arm"].items()})
        row.update({f"refs_{name}": " ".join(ids) for name, ids in p["ids"].items()})
        rows.append(row)
    return rows


def _groups(items):
    groups = {}
    for r in items:
        groups.setdefault((r["tag"], r["mode"]), []).append(r)
    return groups


def _models(row):
    return [k for k in row if k not in FIXED and not k.startswith("refs_")]


def score(items):
    """(tag, mode, 방법)마다 한 행. 검토(REVIEW)는 정답으로 세지 않는다."""
    table = []
    for (tag, mode), rows in _groups(items).items():
        with_ref = [r for r in rows if r["reference"]]
        for model in _models(rows[0]):
            if any(r[model] == "" for r in rows):
                continue  # 이 묶음에서 측정하지 않은 방법
            c = Counter((r["expected"], r[model]) for r in rows)
            n = len(rows)
            right = sum(c[g, g] for g in GRADES)
            ranked = f"refs_{model}" in rows[0] and bool(with_ref)

            def hits(k):
                if not ranked:
                    return None
                return sum(r["reference"] in r[f"refs_{model}"].split()[:k] for r in with_ref)

            table.append(dict(
                tag=tag, mode=mode, model=model, n=n, right=right, pct=round(right / n * 100, 2),
                unsafe=c["C", "O"] + c["S", "O"], ctoo=c["C", "O"], stoo=c["S", "O"],
                excess=c["O", "C"] + c["O", "S"], mix=c["C", "S"] + c["S", "C"],
                review=sum(c[g, "REVIEW"] for g in GRADES), refs=len(with_ref),
                top1=hits(1), top3=hits(3),
                true_C=c["C", "C"], true_S=c["S", "S"], true_O=c["O", "O"],
            ))
    return table


def deltas(items):
    """같은 문서에서 방법을 바꿨을 때의 변화. 업무명을 준 경우는 본문 추정 때와도 비교한다."""
    groups = _groups(items)
    table = []
    for (tag, mode), rows in groups.items():
        truth = [r["expected"] for r in rows]

        def compare(before_name, after_name, before, after):
            c = Counter((t == p, t == q) for t, p, q in zip(truth, before, after, strict=True))
            protected = [(p, q) for t, p, q in zip(truth, before, after) if t != "O"]
            table.append(dict(
                tag=tag, mode=mode, before=before_name, after=after_name,
                improved=c[False, True], worse=c[True, False],
                changes=sum(p != q for p, q in zip(before, after)),
                new_unsafe=sum(p != "O" and q == "O" for p, q in protected),
                caught=sum(p == "O" and q != "O" for p, q in protected),
            ))

        for a, b in PAIRS:
            if a in rows[0] and b in rows[0]:
                compare(a, b, [r[a] for r in rows], [r[b] for r in rows])
        if mode != "inferred":
            inferred = groups[tag, "inferred"]
            for arm in JOB_ARMS:
                compare("inferred" + arm, arm, [r[arm] for r in inferred], [r[arm] for r in rows])
    return table


def agreement(ours, theirs):
    """두 구현의 문서별 결과 비교. 같은 (tag, mode, row)끼리 방법별로 다른 건수를 센다."""
    key = lambda r: (r["tag"], r["mode"], int(r["row"]))
    theirs = {key(r): r for r in theirs}
    table = {}
    for r in ours:
        other = theirs.get(key(r))
        if other is None:
            raise ValueError(f"no matching row for {key(r)}")
        if (r["expected"], r["reference"]) != (other["expected"], other["reference"]):
            raise ValueError(f"answer key differs at {key(r)}")
        for col in r:
            if col in FIXED or col not in other:
                continue
            cell = table.setdefault((r["tag"], r["mode"], col), dict(tag=r["tag"], mode=r["mode"], column=col, n=0, different=0))
            cell["n"] += 1
            cell["different"] += str(r[col]) != str(other[col])
    return list(table.values())
