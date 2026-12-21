"""P4.063이 내보낸 업무 그래프(context.json)를 행렬 몇 개로 읽는다.

그래프의 연결은 검토 후보일 뿐이다. 여기서 등급을 읽지 않는다.
"""
import json
import re
from dataclasses import dataclass
from pathlib import Path

import numpy as np

CLAUSES = [f"FOI-{i}" for i in range(1, 9)]


@dataclass(frozen=True)
class Context:
    rules: list            # 세부기준 ID, "R1".."Rn"
    rule_subjects: list    # 세부기준의 비공개 대상 문구
    task_names: list       # 기관 업무명
    aux_titles: list       # BRM 항목과 기관 과제의 제목
    concepts: list         # (개념 ID, {"topic"|"detail"|"exception": 정규식})
    task_rule: np.ndarray     # 업무 → 세부기준
    aux_rule: np.ndarray      # BRM·과제 → 세부기준
    concept_rule: np.ndarray  # 개념 → 세부기준
    rule_clause: np.ndarray   # 세부기준 → 정보공개법 제9조제1항 각 호


def load_context(path):
    data = json.loads(Path(path).read_text(encoding="utf8"))
    nodes = data["nodes"]
    edges = {(a, b): attrs["role"] for a, b, attrs in data["edges"]}

    def of_kind(*kinds):
        return [n for n, d in nodes.items() if d["kind"] in kinds]

    def adjacency(sources, targets):
        return np.array([[(s, t) in edges for t in targets] for s in sources], dtype="f")

    rules = [f"R{i}" for i in range(1, len(of_kind("criterion")) + 1)]
    missing = [n for n in rules + CLAUSES if n not in nodes]
    if missing:
        raise ValueError(f"context is missing nodes: {missing[:5]}")
    tasks, aux, groups = of_kind("task"), of_kind("brm_entry", "local_job"), of_kind("concept")

    def patterns(group):
        return {role: re.compile(nodes[a]["rx"], re.I) for (a, b), role in edges.items() if b == group}

    return Context(
        rules=rules,
        rule_subjects=[nodes[n]["subject"] for n in rules],
        task_names=[nodes[n]["text"] for n in tasks],
        aux_titles=[nodes[n]["title"] for n in aux],
        concepts=[(g, patterns(g)) for g in groups],
        task_rule=adjacency(tasks, rules),
        aux_rule=adjacency(aux, rules),
        concept_rule=adjacency(groups, rules),
        rule_clause=adjacency(rules, CLAUSES),
    )
