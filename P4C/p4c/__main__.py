"""P4.063 자산이 있는 환경에서 P4C를 처음부터 다시 돌리고 P4의 공개 결과와 비교한다.

    python -m p4c --poc <P4/poc 작업 폴더> --postal-root <기관 자료 폴더> --out <새 결과 폴더>

읽기만 하는 것: <poc>/local-out/p4-063(그래프와 고정 입력), p4-062/train.npy(학습 문장 벡터),
p4-059/pack.json(모델 경로), 기관 자료의 TRAIN·BLIND_INPUT·VALIDATION·MASTER CSV.
쓰는 곳은 --out 폴더뿐이다. P4의 결과와 잠금 파일은 건드리지 않는다.
"""
import argparse
import csv
import json
import sys
from pathlib import Path

import numpy as np

from . import scoring
from .context import load_context
from .model import Study

OLD_SETS = {"post300": "*BLIND_INPUT*csv", "val300": "*VALIDATION*.csv"}
NEW_SETS = ("new_b", "new_c")
# 신규 자료를 만들 때 지정한 여섯 업무. '다른 업무'는 이 순서에서 다음 업무다.
JOBS = ["소송", "비상계획 수립", "청사관리", "채용", "예산편성 및 집행", "국제우편 관련 법령 제개정"]
PUBLISHED = Path(__file__).resolve().parents[2] / "P4" / "poc" / "study063" / "per-item.csv"


def load_json(path):
    return json.loads(Path(path).read_text(encoding="utf8"))


def write_json(path, data):
    Path(path).write_text(json.dumps(data, ensure_ascii=False, indent=1, allow_nan=False), encoding="utf8")


class Sources:
    def __init__(self, poc, postal_root):
        self.frozen = Path(poc) / "local-out" / "p4-063"
        self.train_vectors = Path(poc) / "local-out" / "p4-062" / "train.npy"
        self.pack = Path(poc) / "local-out" / "p4-059" / "pack.json"
        self.package = next(p for p in Path(postal_root).glob("*Clean_3000*") if p.is_dir())

    def table(self, pattern):
        with next(self.package.rglob(pattern)).open(encoding="utf-8-sig", newline="") as f:
            return list(csv.DictReader(f))

    def inputs(self, tag):
        return load_json(self.frozen / f"{tag}.json")

    def training(self):
        rows = self.table("*TRAIN*.csv")
        texts = [r["txt"] for r in self.inputs("train")]
        if texts != [r["model_input_text"] for r in rows]:
            raise ValueError("frozen training input does not match the TRAIN csv")
        vectors = np.load(self.train_vectors)
        if len(vectors) != len(texts):
            raise ValueError("training embeddings do not match the training input")
        return texts, vectors, [r["primary_rule"] for r in rows]

    def answers(self, tag):
        """(정답 등급, {행 번호: 근거 세부기준}). 예측을 저장한 뒤에만 부른다."""
        if tag in NEW_SETS:
            return [a["gold"] for a in load_json(self.frozen / f"{tag}-answers.json")], {}
        master = {r["doc_id"]: r for r in self.table("*MASTER*.csv")}
        rows = [master[r["doc_id"]] for r in self.table(OLD_SETS[tag])]
        if [r["model_input_text"] for r in rows] != [r["txt"] for r in self.inputs(tag)]:
            raise ValueError(f"{tag}: answer key is not aligned with the frozen input")
        refs = {i: "R" + r["post_criterion_no"] for i, r in enumerate(rows) if r["post_criterion_no"].isdigit()}
        return [r["gold_label"] for r in rows], refs


def predict(study, embed, inputs):
    """묶음 하나의 예측. 신규 자료는 업무명을 준 경우와 다른 업무를 준 경우도 계산한다."""
    texts = [r["txt"] for r in inputs]
    jobs = [r["job"] for r in inputs]
    vectors = embed(texts)
    modes = dict(inferred=study.predict(texts, vectors))
    if any(jobs):
        modes["given"] = study.predict(texts, vectors, jobs)
        modes["wrong"] = study.predict(texts, vectors, [JOBS[(JOBS.index(j) + 1) % len(JOBS)] for j in jobs])
    return modes


def run(sources, embed, out, published=PUBLISHED):
    out = Path(out)
    out.mkdir(parents=True, exist_ok=False)
    study = Study(load_context(sources.frozen / "context.json"))
    study.fit(*sources.training())
    study.save(out / "linear.npz")

    tags = [*OLD_SETS, *NEW_SETS]
    for tag in tags:  # 정답을 읽기 전에 모든 예측을 파일로 고정한다
        write_json(out / f"{tag}-pred.json", predict(study, embed, sources.inputs(tag)))

    items = []
    for tag in tags:
        truth, refs = sources.answers(tag)
        for mode, predictions in load_json(out / f"{tag}-pred.json").items():
            items += scoring.item_rows(tag, mode, truth, refs, predictions)
    scoring.write_csv(out / "per-item.csv", items)
    scoring.write_csv(out / "scores.csv", scoring.score(items))
    scoring.write_csv(out / "deltas.csv", scoring.deltas(items))

    report = scoring.agreement(items, scoring.read_csv(published))
    scoring.write_csv(out / "vs-p4.csv", report)
    return report


def main(argv=None):
    p = argparse.ArgumentParser(prog="p4c", description=__doc__.split("\n")[0])
    p.add_argument("--poc", required=True, help="P4.063을 실행한 P4/poc 폴더(local-out 포함)")
    p.add_argument("--postal-root", required=True, help="기관 자료 폴더(P4_POSTAL_ROOT와 같은 값)")
    p.add_argument("--out", required=True, help="결과를 쓸 새 폴더. 이미 있으면 멈춘다")
    args = p.parse_args(argv)

    from .embed import Embedder

    sources = Sources(args.poc, args.postal_root)
    pack = load_json(sources.pack)
    report = run(sources, Embedder(pack["sr"]["path"], pack["srtok"]["path"]), args.out)
    different = [r for r in report if r["different"]]
    for r in different:
        print(f"DIFF {r['tag']} {r['mode']} {r['column']}: {r['different']}/{r['n']}")
    print(f"P4C vs P4.063: {len(report)} comparisons, {len(different)} with differences. See {args.out}")
    return 1 if different else 0


if __name__ == "__main__":
    sys.exit(main())
