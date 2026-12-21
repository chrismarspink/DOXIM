"""P4.063이 공개한 문서별 예측을 P4C 채점기로 다시 채점하면 공개된 집계와 같아야 한다."""
from pathlib import Path

from p4c import scoring

PUBLISHED = Path(__file__).resolve().parents[2] / "P4" / "poc" / "study063"


def text(rows):
    return [{k: "" if v is None else str(v) for k, v in r.items()} for r in rows]


def test_scores_reproduce_published_table():
    items = scoring.read_csv(PUBLISHED / "per-item.csv")
    assert text(scoring.score(items)) == scoring.read_csv(PUBLISHED / "scores.csv")


def test_deltas_reproduce_published_table():
    items = scoring.read_csv(PUBLISHED / "per-item.csv")
    assert text(scoring.deltas(items)) == scoring.read_csv(PUBLISHED / "deltas.csv")


def test_item_rows_and_agreement(tmp_path):
    predictions = [
        dict(arm=dict(A="C1", D="O"), ids=dict(D=["R3", "R9"])),
        dict(arm=dict(A="SLOG", D="S5"), ids=dict(D=[])),
    ]
    rows = scoring.item_rows("t", "inferred", ["C", "S"], {0: "R9"}, predictions)
    assert rows[0] == dict(tag="t", mode="inferred", row=1, expected="C", reference="R9", A="C", D="O", refs_D="R3 R9")
    assert rows[1]["A"] == rows[1]["D"] == "S" and rows[1]["reference"] == ""
    by_model = {s["model"]: s for s in scoring.score(rows)}
    assert (by_model["A"]["right"], by_model["A"]["top3"]) == (2, None)
    assert (by_model["D"]["right"], by_model["D"]["unsafe"], by_model["D"]["top1"], by_model["D"]["top3"]) == (1, 1, 0, 1)

    scoring.write_csv(tmp_path / "x.csv", rows)
    other = scoring.read_csv(tmp_path / "x.csv")
    assert all(a["different"] == 0 for a in scoring.agreement(rows, other))
    other[0]["D"] = "C"
    diff = {a["column"]: a["different"] for a in scoring.agreement(rows, other)}
    assert diff == dict(A=0, D=1, refs_D=0)
