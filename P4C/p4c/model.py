"""비교 대상별 선형 판별기. 같은 학습 자료, 같은 설정, 임계값 탐색 없음."""
import numpy as np
from sklearn.linear_model import LogisticRegression

from .features import SEED, Featurizer

CLASSES = {"C1", "C2", "C3", "C4", "S5", "S6", "S7", "S8", "SLOG", "O"}
TOP_REFS = 3


class Study:
    def __init__(self, context):
        self.features = Featurizer(context)
        self.weights = {}  # 이름 → (계수, 절편, 분류 라벨)

    def fit(self, texts, embeddings, labels):
        if set(labels) != CLASSES:
            raise ValueError(f"unexpected training labels: {sorted(set(labels) ^ CLASSES)}")
        arms, _, _ = self.features(texts, embeddings)
        for name, x in arms.items():
            m = LogisticRegression(max_iter=1000, random_state=SEED).fit(x, labels)
            self.weights[name] = (m.coef_, m.intercept_, m.classes_)

    def save(self, path):
        flat = {f"{name}_{part}": value for name, parts in self.weights.items() for part, value in zip("wbc", parts)}
        np.savez_compressed(path, **flat)

    def load(self, path):
        with np.load(path, allow_pickle=False) as z:
            names = {key.rsplit("_", 1)[0] for key in z.files}
            self.weights = {n: tuple(z[f"{n}_{part}"] for part in "wbc") for n in names}

    def _classify(self, name, x):
        coef, intercept, classes = self.weights[name]
        return classes[np.argmax(x @ coef.T + intercept, axis=1)].tolist()

    def predict(self, texts, embeddings, jobs=None):
        """문서마다 dict(arm=조항 라벨, ids=근거 후보 상위 3개, topic=추정 업무, score)."""
        arms, ref_scores, task = self.features(texts, embeddings, jobs)
        labels = {name: self._classify(name, x) for name, x in arms.items()}
        # 학습은 실제 그래프로 하고 추론 때만 섞은 그래프를 넣는 두 번째 대조군.
        labels["rewired"] = self._classify("D", arms["shuffled"])
        rules, task_names = self.features.ctx.rules, self.features.ctx.task_names
        refs = {}
        for name, score in ref_scores.items():
            best = np.argsort(-score, kind="stable", axis=1)[:, :TOP_REFS]
            refs[name] = [[rules[j] for j in row if score[i, j] > 0] for i, row in enumerate(best)]
        return [
            dict(
                arm={name: values[i] for name, values in labels.items()},
                ids={name: values[i] for name, values in refs.items()},
                topic=task_names[int(sims.argmax())] if sims.max() > 0 else None,
                score=float(sims.max()),
            )
            for i, sims in enumerate(task)
        ]


def grade(label):
    """조항 라벨(C1..S8, SLOG, O)의 등급."""
    return label[0]
