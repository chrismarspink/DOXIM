"""GraphRAG 판정의 구조적 성질. 모델 없이 글자 조각 벡터로 확인한다(정확도 시험이 아니다)."""
import json
import zlib

import numpy as np
import pytest

from p4c.rag.graph import Criterion, Graph, load_graph
from p4c.rag.judge import Judge, sentences

ONTOLOGY = {
    "clauses": {
        "2": {"title": "안보", "requires": ["전시 동원 계획의 세부 내용이 적혀 있다"], "unless": ["국민에게 알리는 대피 요령이다"]},
        "5": {"title": "내부검토", "requires": ["아직 결정되지 않아 내부에서 검토 중인 안이 적혀 있다"], "unless": ["이미 결정되어 공고한 내용이다"]},
        "6": {"title": "개인정보", "requires": ["특정한 사람의 이름과 주소 연락처가 적혀 있다"], "unless": ["개인을 알 수 없게 집계한 통계 수치이다"]},
    },
    "public": ["일반 국민에게 안내하려고 만든 자료이다"],
}
CRITERIA = [
    Criterion(1, "공통", "예산편성 및 집행", "예산편성에 관한 내부검토 과정에 있는 사항", (5,)),
    Criterion(2, "공통", "민원업무처리", "민원인의 식별이 가능한 정보", (6,)),
    Criterion(3, "운영지원과", "비상계획 수립", "전시 인력 및 물자 동원계획", (2,)),
]
PROTECTED = "민원 회신문에 특정한 사람의 이름과 주소 연락처를 기재함."
PUBLIC = "일반 국민에게 안내하려고 만든 자료이다."


def embed(texts):
    """글자 2개 조각을 해시한 벡터. 겹치는 글자가 많을수록 가깝다."""
    out = np.zeros((len(texts), 256))
    for row, text in zip(out, texts):
        for a, b in zip(text, text[1:]):
            row[zlib.crc32((a + b).encode()) % 256] += 1
    return out


@pytest.fixture(scope="module")
def judge():
    return Judge(Graph(CRITERIA, ONTOLOGY), embed, top_k=2, threshold=0.1)


def test_supported_requirement_gives_the_criterion_grade_with_evidence(judge):
    v = judge.judge(PROTECTED)
    assert v["grade"] == "S"
    top = v["evidence"][0]
    assert (top["rule"], top["clause"], top["sentence"]) == (2, 6, PROTECTED)
    assert top["margin"] >= judge.threshold and top["requirement"] in ONTOLOGY["clauses"]["6"]["requires"]


def test_public_text_stays_open_even_under_a_protected_task(judge):
    v = judge.judge(PUBLIC, job="비상계획 수립")
    assert v["grade"] == "O" and v["evidence"] == []
    assert v["reference"] == "C"       # 업무 기준등급은 참고로만 돌려준다
    assert 3 in v["candidates"]        # 지정 업무의 기준은 그래프를 따라 후보에 들어간다


def test_public_looking_sentences_do_not_erase_protection(judge):
    alone = judge.judge(PROTECTED)
    for wrapped in (f"{PUBLIC} {PROTECTED}", f"{PROTECTED}\n{PUBLIC}"):
        v = judge.judge(wrapped)
        assert v["grade"] == alone["grade"]
        assert v["evidence"][0]["sentence"] == PROTECTED
        assert v["evidence"][0]["margin"] == pytest.approx(alone["evidence"][0]["margin"])


def test_assigned_task_is_cited_first_and_checks_its_clauses(judge):
    text = "전시 동원 계획의 세부 내용이 적혀 있다."
    v = judge.judge(text, job="비상계획 수립")
    assert v["grade"] == "C" and v["evidence"][0]["rule"] == 3 and v["evidence"][0]["assigned"]
    unrelated = judge.judge(PROTECTED, job="비상계획 수립")
    assert unrelated["grade"] == "S" and unrelated["evidence"][0]["rule"] == 2   # 다른 업무를 줘도 본문 근거가 남는다
    assert {c["clause"] for c in unrelated["checks"]} >= {2, 6}


def test_flat_control_checks_every_clause(judge):
    flat = Judge(judge.graph, embed, top_k=None, threshold=0.1)
    assert [c["clause"] for c in flat.judge(PUBLIC)["checks"]] == [2, 5, 6]
    assert len(judge.judge(PUBLIC)["candidates"]) == 2


def test_sentences_and_retrieval(judge):
    assert sentences("가. 나!\n다\n\n") == ["가.", "나!", "다"]
    assert judge.retrieve("전시 인력 및 물자 동원계획", 1)[0][0] == 3


def test_graph_round_trip(tmp_path):
    rows = [dict(id=c.id, department=c.department, task=c.task, subject=c.subject, clauses=list(c.clauses)) for c in CRITERIA]
    (tmp_path / "criteria.json").write_text(json.dumps(rows, ensure_ascii=False), encoding="utf8")
    (tmp_path / "clauses.json").write_text(json.dumps(ONTOLOGY, ensure_ascii=False), encoding="utf8")
    g = load_graph(tmp_path / "criteria.json", tmp_path / "clauses.json")
    assert g.of_task("민원업무처리") == [2] and g.of_task("없는 업무") == []
    assert g.clauses_of([1, 3]) == [2, 5]
    assert [g.criteria[i].grade for i in (1, 2, 3)] == ["S", "S", "C"]
    assert g.unless[6] == ONTOLOGY["clauses"]["6"]["unless"] + ONTOLOGY["public"]
    real = load_graph(tmp_path / "criteria.json")   # 저장소의 clauses.json: 여덟 조항 모두 요건과 예외가 있다
    assert sorted(real.requires) == list(range(1, 9)) and all(real.requires[k] and real.unless[k] for k in range(1, 9))
