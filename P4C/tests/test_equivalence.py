"""같은 입력에서 P4C가 P4.063 원본 엔진과 같은 특성, 같은 가중치, 같은 예측을 내는지 본다."""
import numpy as np
import pytest

from p4c.context import load_context
from p4c.model import Study

from fixture import build, write_context
from original import load_engine


@pytest.fixture(scope="module")
def pair(tmp_path_factory):
    work = tmp_path_factory.mktemp("p4")
    data = build()
    texts, x, labels = data["train"]
    original = load_engine(work, data["graph"], texts, x, labels)()
    original.fit()
    write_context(data["graph"], work / "context.json")
    study = Study(load_context(work / "context.json"))
    study.fit(texts, x, labels)
    return data, original, study


def jobs_variants(data):
    n = len(data["eval"][0])
    tasks = data["tasks"]
    yield None
    yield [tasks[i % len(tasks)] for i in range(n)]
    yield [tasks[i % len(tasks)] if i % 3 else "" for i in range(n)]


def test_features_match(pair):
    data, original, study = pair
    texts, x, _ = data["eval"]
    for jobs in jobs_variants(data):
        theirs, their_scores, their_task = original.features(texts, x, jobs, controls=True)
        ours, our_scores, our_task = study.features(texts, x, jobs)
        assert list(ours) == list(theirs) == ["A", "B", "C", "D", "shuffled"]
        for name in theirs:
            assert ours[name].dtype == theirs[name].dtype, name
            np.testing.assert_array_equal(ours[name], theirs[name], err_msg=name)
        for name in their_scores:
            np.testing.assert_array_equal(our_scores[name], their_scores[name], err_msg=name)
        np.testing.assert_array_equal(our_task, their_task)


def test_fixture_exercises_the_graph(pair):
    data, _, study = pair
    texts, x, _ = data["eval"]
    arms, scores, task = study.features(texts, x)
    graph_only = arms["D"][:, arms["C"].shape[1]:]
    n = len(study.features.ctx.rules)
    blocks = np.split(graph_only, [8, 8 + n, 8 + 2 * n, 8 + 3 * n], axis=1)
    assert [b.shape[1] for b in blocks] == [8, n, n, n, n]
    for name, block in zip(["clause", "task*rule", "aux*rule", "confirm", "contrast"], blocks):
        assert block.any(), name                        # 그래프 특성 묶음마다 값이 있다
    assert not np.array_equal(arms["D"], arms["shuffled"])
    assert (task.max(axis=1) == 0).any()                # 업무명과 전혀 겹치지 않는 문서도 있다


def test_weights_match(pair):
    _, original, study = pair
    assert set(study.weights) == set(original.models)
    for name, theirs in original.models.items():
        for ours, expected in zip(study.weights[name], theirs):
            np.testing.assert_array_equal(ours, expected, err_msg=name)


def test_predictions_match(pair):
    data, original, study = pair
    texts, x, _ = data["eval"]
    for jobs in jobs_variants(data):
        assert study.predict(texts, x, jobs) == original.results(texts, x, jobs)


def test_saved_weights_round_trip(pair, tmp_path):
    data, _, study = pair
    texts, x, _ = data["eval"]
    study.save(tmp_path / "linear.npz")
    again = Study(study.features.ctx)
    again.load(tmp_path / "linear.npz")
    assert again.predict(texts, x) == study.predict(texts, x)


def test_unknown_job_is_rejected(pair):
    data, _, study = pair
    texts, x, _ = data["eval"]
    with pytest.raises(ValueError, match="unknown task"):
        study.predict(texts[:1], x[:1], ["없는 업무"])
