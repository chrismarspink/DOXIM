"""원문 없이 돌릴 수 있는 합성 자료. 실제 그래프와 같은 모양(세부기준 235개)이다."""
import json
import random

import networkx as nx
import numpy as np

ORG = "우정사업본부"
LABELS = ["C1", "C2", "C3", "C4", "S5", "S6", "S7", "S8", "SLOG", "O"]
WORDS = ("우편 물류 창구 예금 보험 채용 면접 채점표 소송 답변서 비상 계획 청사 출입 예산 집행 국제 법령 개정 "
         "고객 민원 계약 입찰 감사 징계 인사 평정 보안 점검 시설 도면 전산 장애 통계 홍보 행사 교육 안내 "
         "서식 보고 신고 의심 거래 고액 현금 금융정보분석원 내부 검토 회의록 결재 위원 명단 개인정보 주소").split()
GROUPS = [
    ("신고사실", r"의심\s*거래", r"보고|금융정보분석원", r"교육|안내"),
    ("채점", r"면접|채용", r"채점표|평정", r"서식|견본"),
    ("시설", r"청사|시설", r"도면|출입", r"홍보"),
    ("소송", r"소송", r"답변서|검토", r"통계"),
]


def build(n_train=400, n_eval=80, dim=24, n_rules=235, n_tasks=40, seed=7):
    rnd = random.Random(seed)
    rng = np.random.default_rng(seed)

    def phrase(lo, hi):
        return " ".join(rnd.sample(WORDS, rnd.randint(lo, hi)))

    g = nx.DiGraph(organization=ORG, stage="draft_only")
    g.add_node("site", kind="agency")
    for i in range(1, 9):
        g.add_node(f"FOI-{i}", kind="common")
    tasks = []
    while len(tasks) < n_tasks:
        name = phrase(2, 3)
        if name not in tasks:
            tasks.append(name)
            g.add_node("T:" + name, kind="task", text=name)
    for i in range(1, n_rules + 1):
        rule = f"R{i}"
        g.add_node(rule, kind="criterion", subject=phrase(3, 6))
        g.add_edge("T:" + rnd.choice(tasks), rule, role="describes")
        for clause in rnd.sample(range(1, 9), rnd.randint(1, 2)):
            g.add_edge(rule, f"FOI-{clause}", role="references")
    for name, *patterns in GROUPS:
        g.add_node("G:" + name, kind="concept", name=name)
        for slot, rx in zip(("topic", "detail", "exception"), patterns):
            g.add_node(f"P:{name}:{slot}", kind="pattern", rx=rx)
            g.add_edge(f"P:{name}:{slot}", "G:" + name, role=slot)
        for i in rnd.sample(range(1, n_rules + 1), 3):
            g.add_edge("G:" + name, f"R{i}", role="suggests")
    for i in range(1, 13):
        kind, node = ("brm_entry", f"B{i}") if i % 2 else ("local_job", f"W{i}")
        g.add_node(node, kind=kind, title=phrase(1, 3))
        for j in rnd.sample(range(1, n_rules + 1), rnd.randint(0, 5)):
            g.add_edge(node, f"R{j}", role="topic_candidate")

    def document():
        sentences = [phrase(3, 9) + rnd.choice(".!?") for _ in range(rnd.randint(1, 3))]
        return rnd.choice([" ", "\n", "  "]).join(sentences)

    def batch(n):
        texts = [document() for _ in range(n)]
        texts[0] = "abc def."                      # 어떤 어휘와도 겹치지 않는 문서
        texts[1] = "의심 거래 보고 완료. 채용 면접 채점표 서식 안내."  # 지지와 예외가 함께 있는 문서
        labels = [LABELS[i % len(LABELS)] for i in range(n)]
        centers = rng.normal(size=(len(LABELS), dim))
        x = centers[[LABELS.index(l) for l in labels]] + rng.normal(scale=2.0, size=(n, dim))
        return texts, x.astype("f"), labels

    return dict(graph=g, tasks=tasks, train=batch(n_train), eval=batch(n_eval))


def write_context(g, path):
    """P4.063 catalog.export와 같은 형식."""
    data = dict(meta=g.graph, nodes=dict(g.nodes(data=True)), edges=list(g.edges(data=True)))
    path.write_text(json.dumps(data, ensure_ascii=False, indent=1), encoding="utf8")
