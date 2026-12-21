"""GraphRAG 판정.

1. 검색: 문서의 각 문장과 세부기준(업무명+비공개 대상 문구)의 의미 유사도로 후보를 찾는다.
   업무가 주어지면 그 업무의 세부기준을 그래프에서 따라가 후보에 더한다.
2. 대조: 후보 세부기준의 근거 조항마다, 문장이 그 조항의 보호 요건에 가까운지 예외·공개 개념에 가까운지 본다.
3. 판정: 요건 쪽이 임계값 이상으로 앞서는 조항이 있으면, 그 조항을 근거로 둔 세부기준의 등급을 제안한다.
   없으면 O. 업무의 기준등급은 참고로만 돌려주고 판정에 쓰지 않는다.

보호 근거는 문서 어느 문장에서든 한 번 확인되면 유지된다. 다른 문장이 공개용처럼 보여도 지워지지 않는다.
"""
import re
import unicodedata

import numpy as np


_SENTENCE_END = re.compile(r"(?<=[.!?。])\s+|\n+")
TOP_K = 5
THRESHOLD = 0.10  # eval/dev.json에서만 정했다. eval/README.md 참고.


def sentences(text):
    return [s.strip() for s in _SENTENCE_END.split(unicodedata.normalize("NFKC", text)) if s.strip()]


def _unit(x):
    return x / np.linalg.norm(x, axis=1, keepdims=True)


class Judge:
    def __init__(self, graph, embed, top_k=TOP_K, threshold=THRESHOLD):
        """top_k=None이면 검색 없이 모든 조항을 대조한다(그래프 없는 대조군)."""
        self.graph, self.embed, self.top_k, self.threshold = graph, embed, top_k, threshold
        self.ids = sorted(graph.criteria)
        self.index = _unit(embed([graph.criteria[i].text for i in self.ids]))
        self.requires = {k: _unit(embed(v)) for k, v in graph.requires.items()}
        self.unless = {k: _unit(embed(v)) for k, v in graph.unless.items()}

    def retrieve(self, text, k=None):
        """문서와 가장 가까운 세부기준 번호와 유사도. 문장별 유사도의 최댓값을 쓴다."""
        scores = (_unit(self.embed(sentences(text))) @ self.index.T).max(axis=0)
        order = np.argsort(-scores, kind="stable")[: k or self.top_k]
        return [(self.ids[j], float(scores[j])) for j in order]

    def judge(self, text, job=None):
        graph = self.graph
        parts = sentences(text)
        vectors = _unit(self.embed(parts))
        topic = dict(zip(self.ids, (vectors @ self.index.T).max(axis=0).tolist()))
        assigned = graph.of_task(job) if job else []
        if self.top_k is None:
            candidates = list(self.ids)
        else:
            retrieved = sorted(self.ids, key=lambda i: -topic[i])[: self.top_k]
            candidates = list(dict.fromkeys([*assigned, *retrieved]))

        checks = []
        for clause in graph.clauses_of(candidates):
            support = vectors @ self.requires[clause].T
            counter = vectors @ self.unless[clause].T
            margin = support.max(axis=1) - counter.max(axis=1)
            s = int(margin.argmax())
            checks.append(dict(
                clause=clause, margin=float(margin[s]), sentence=parts[s],
                requirement=graph.requires[clause][int(support[s].argmax())],
                counter=graph.unless[clause][int(counter[s].argmax())],
            ))
        supported = [c for c in checks if c["margin"] >= self.threshold]

        evidence = []
        for check in supported:
            cited = [i for i in candidates if check["clause"] in graph.criteria[i].clauses]
            rule = max(cited, key=lambda i: (i in assigned, topic[i]))
            evidence.append(dict(check, rule=rule, task=graph.criteria[rule].task, grade=graph.criteria[rule].grade,
                                 assigned=rule in assigned, topic=topic[rule]))
        # 적용되는 세부기준: 지정 업무의 기준이 먼저, 그다음 문서와 주제가 가장 가까운 기준.
        evidence.sort(key=lambda e: (not e["assigned"], -e["topic"], -e["margin"]))
        return dict(
            grade=evidence[0]["grade"] if evidence else "O",
            evidence=evidence,
            candidates=candidates,
            checks=checks,
            reference=min((graph.criteria[i].grade for i in assigned), default=None),  # C < S: 더 높은 등급
        )
