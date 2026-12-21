"""비교 대상 A~D의 입력 특성.

A 본문 문장 벡터 / B A+업무명 유사도 / C B+세부기준 유사도 /
D C+그래프(업무·과제·개념 → 세부기준 → 각 호) 특성.
`shuffled`는 D에서 세부기준 번호를 섞은 대조군이다.
"""
import re
import unicodedata

import numpy as np
from sklearn.feature_extraction.text import TfidfVectorizer
from sklearn.preprocessing import normalize

SEED = 63
_SENTENCE_END = re.compile(r"(?<=[.!?。])\s+|\n+")


def unit_rows(x):
    """행마다 길이 1로 맞춘다. 0벡터 행은 입력 오류다."""
    norms = np.linalg.norm(x, axis=1, keepdims=True)
    if not (np.isfinite(norms).all() and (norms > 0).all()):
        raise ValueError("embedding rows must be finite and non-zero")
    return x / norms


def _l2(x):
    """행마다 길이 1로 맞추되 0벡터 행은 그대로 둔다."""
    return normalize(x, axis=1, norm="l2").astype("f")


def char_similarity(corpus):
    """문자 2~4글자 TF-IDF 코사인 유사도 함수를 만든다(문서 × corpus)."""
    vectorizer = TfidfVectorizer(analyzer="char", ngram_range=(2, 4), sublinear_tf=True, dtype=np.float32)
    index = vectorizer.fit_transform(corpus)
    return lambda docs: (vectorizer.transform(docs) @ index.T).toarray()


def concept_signals(text, concepts):
    """문장 하나 안에서 주제와 세부 표현이 함께 나온 개념을 찾는다.

    같은 문장에 예외 표현이 있으면 그 개념은 지지가 아니라 예외로 센다.
    돌려주는 값은 (지지 개념 집합, 예외 개념 집합)이다.
    """
    support, exception = set(), set()
    for sentence in _SENTENCE_END.split(unicodedata.normalize("NFKC", text)):
        for name, rx in concepts:
            if rx["topic"].search(sentence) and rx["detail"].search(sentence):
                (exception if rx["exception"].search(sentence) else support).add(name)
    return support, exception


class Featurizer:
    def __init__(self, context):
        self.ctx = context
        self.task_sim = char_similarity(context.task_names)
        self.rule_sim = char_similarity(context.rule_subjects)
        self.aux_sim = char_similarity(context.aux_titles)
        self.shuffle = np.random.default_rng(SEED).permutation(len(context.rules))

    def _signals(self, texts):
        names = [name for name, _ in self.ctx.concepts]
        support = np.zeros((len(texts), len(names)), dtype="f")
        exception = np.zeros_like(support)
        for i, text in enumerate(texts):
            yes, no = concept_signals(text, self.ctx.concepts)
            support[i, [names.index(n) for n in yes]] = 1
            exception[i, [names.index(n) for n in no]] = 1
        return support, exception

    def __call__(self, texts, embeddings, jobs=None):
        """(특성 dict, 근거 후보 점수 dict, 업무명 유사도)를 돌려준다.

        jobs가 주어지면 빈 문자열이 아닌 항목은 본문에서 추정한 업무 대신 그 업무를 쓴다.
        """
        ctx = self.ctx
        task = self.task_sim(texts)
        rule = self.rule_sim(texts)
        aux = self.aux_sim(texts)
        for i, job in enumerate(jobs or []):
            if job:
                if job not in ctx.task_names:
                    raise ValueError(f"unknown task: {job}")
                task[i] = 0
                task[i, ctx.task_names.index(job)] = 1.0
        support, exception = self._signals(texts)

        a = unit_rows(embeddings)
        b = np.column_stack([a, _l2(task)])
        c = np.column_stack([b, _l2(rule)])
        via_task = task @ ctx.task_rule

        def graph(order):
            # order로 세부기준 열을 재배열한다. 세부기준 유사도(rule)는 재배열하지 않는다.
            by_task = via_task[:, order]
            by_aux = aux @ ctx.aux_rule[:, order]
            confirm = support @ ctx.concept_rule[:, order]
            contrast = exception @ ctx.concept_rule[:, order]
            score = (by_task + rule + by_aux + confirm) / (1 + contrast)
            clause_support = score @ ctx.rule_clause[order, :]
            blocks = [c, _l2(clause_support), _l2(by_task * rule), _l2(by_aux * rule), _l2(confirm), _l2(contrast)]
            return np.column_stack(blocks), score

        d, d_score = graph(np.arange(len(ctx.rules)))
        arms = {"A": a, "B": b, "C": c, "D": d, "shuffled": graph(self.shuffle)[0]}
        ref_scores = {"B": via_task, "C": via_task + rule, "D": d_score}
        return arms, ref_scores, task
