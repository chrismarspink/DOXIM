"""P4 작업 폴더와 같은 배치의 합성 자료로 전체 실행 경로(학습→예측→채점→P4와 비교)를 확인한다."""
import csv
import json

import numpy as np
import pytest

from p4c import scoring
from p4c.__main__ import JOBS, Sources, run

from fixture import build, write_context
from original import load_engine


def write_table(path, rows):
    with path.open("w", encoding="utf-8-sig", newline="") as f:
        w = csv.DictWriter(f, fieldnames=list(rows[0]))
        w.writeheader()
        w.writerows(rows)


@pytest.fixture()
def layout(tmp_path):
    data = build()
    for job in JOBS:  # 실제 그래프처럼 신규 자료의 여섯 업무가 업무 목록에 있어야 한다
        data["graph"].add_node("T:" + job, kind="task", text=job)
    texts, x, labels = data["train"]
    eval_texts, eval_x, eval_labels = data["eval"]
    vectors = dict(zip(eval_texts, eval_x))
    frozen = tmp_path / "poc" / "local-out" / "p4-063"
    frozen.mkdir(parents=True)
    (tmp_path / "poc" / "local-out" / "p4-062").mkdir()
    package = tmp_path / "postal" / "Post_Clean_3000_v1"
    package.mkdir(parents=True)

    write_context(data["graph"], frozen / "context.json")
    np.save(tmp_path / "poc" / "local-out" / "p4-062" / "train.npy", x)
    (frozen / "train.json").write_text(json.dumps([dict(txt=t, job="") for t in texts], ensure_ascii=False))
    write_table(package / "POST_TRAIN_2400.csv", [dict(model_input_text=t, primary_rule=l) for t, l in zip(texts, labels)])

    sets = dict(post300=range(0, 20), val300=range(20, 40), new_b=range(40, 60), new_c=range(60, 80))
    master = []
    for tag, idx in sets.items():
        rows = [dict(doc_id=f"{tag}-{i}", model_input_text=eval_texts[i], gold_label=eval_labels[i][0],
                     post_criterion_no=str(i + 1) if i % 2 else "") for i in idx]
        new = tag.startswith("new")
        inputs = [dict(txt=r["model_input_text"], job=JOBS[n % 6] if new else "") for n, r in enumerate(rows)]
        (frozen / f"{tag}.json").write_text(json.dumps(inputs, ensure_ascii=False))
        if new:
            (frozen / f"{tag}-answers.json").write_text(json.dumps([dict(gold=r["gold_label"]) for r in rows]))
        else:
            name = "POST_BLIND_INPUT_300.csv" if tag == "post300" else "POST_VALIDATION_300.csv"
            write_table(package / name, [dict(doc_id=r["doc_id"], model_input_text=r["model_input_text"]) for r in rows])
            master += rows
    write_table(package / "POST_MASTER.csv", master[::-1])

    sources = Sources(tmp_path / "poc", tmp_path / "postal")
    embed = lambda batch: np.stack([vectors[t] for t in batch])
    return tmp_path, data, sources, embed


def test_full_run_matches_original_engine(layout):
    tmp_path, data, sources, embed = layout
    texts, x, labels = data["train"]
    eval_texts, eval_x, eval_labels = data["eval"]

    # 원본 엔진으로 같은 자료의 문서별 결과를 만들어 '공개된 P4 결과' 자리에 둔다.
    work = tmp_path / "orig"
    work.mkdir()
    original = load_engine(work, data["graph"], texts, x, labels)()
    original.fit()
    published = []
    for tag, start in dict(post300=0, val300=20, new_b=40, new_c=60).items():
        idx = range(start, start + 20)
        t, v = [eval_texts[i] for i in idx], eval_x[list(idx)]
        truth = [eval_labels[i][0] for i in idx]
        refs = {} if tag.startswith("new") else {n: f"R{i + 1}" for n, i in enumerate(idx) if i % 2}
        jobs = [JOBS[n % 6] for n in range(20)]
        modes = dict(inferred=None)
        if tag.startswith("new"):
            modes.update(given=jobs, wrong=[JOBS[(JOBS.index(j) + 1) % 6] for j in jobs])
        for mode, j in modes.items():
            published += scoring.item_rows(tag, mode, truth, refs, original.results(t, v, j))
    scoring.write_csv(tmp_path / "published.csv", published)

    out = tmp_path / "out"
    report = run(sources, embed, out, published=tmp_path / "published.csv")
    assert len(report) == 8 * 9 and all(r["different"] == 0 for r in report)
    assert scoring.read_csv(out / "per-item.csv") == scoring.read_csv(tmp_path / "published.csv")
    assert len(scoring.read_csv(out / "scores.csv")) == 8 * 6
    with pytest.raises(FileExistsError):  # 기존 결과를 덮어쓰지 않는다
        run(sources, embed, out, published=tmp_path / "published.csv")


def test_misaligned_inputs_are_refused(layout):
    tmp_path, _, sources, embed = layout
    path = sources.frozen / "post300.json"
    rows = json.loads(path.read_text())
    path.write_text(json.dumps(rows[::-1], ensure_ascii=False))
    with pytest.raises(ValueError, match="not aligned"):
        run(sources, embed, tmp_path / "out2", published=tmp_path / "none.csv")
