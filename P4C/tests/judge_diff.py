"""원본 판정기와 P4C 판정기의 전수 대조. 사용: python judge_diff.py <원본 실행파일> <P4C 실행파일>

요청 필드가 가질 수 있는 값의 모든 조합과 형식이 깨진 입력을 두 실행파일에 똑같이 넣고
출력이 바이트 단위로 같은지 본다. 표준 라이브러리만 쓴다.
"""
import itertools, json, subprocess, sys

LEVELS = [None, "O", "S", "C"]
FIELDS = dict(
    agency=["우정사업본부", "other"],
    content=LEVELS,
    reference=LEVELS,
    origin=["missing", "inferred", "exercise"],
    complete=[True, False],
    conflict=[True, False],
    combined_risk=[True, False],
    applicable=LEVELS,
    allow_up=[True, False],
    allow_down=[True, False],
    public_scope_checked=[True, False],
    residual_checked=[True, False],
    evidence_id=[None, "", "  ", "fixture"],
)
BASE = {k: v[0] for k, v in FIELDS.items()} | dict(content="O", origin="exercise")
MALFORMED = [
    "", " ", "{}", "[]", "null", "not json", '{"agency":"우정사업본부"}',
    json.dumps(BASE | dict(requester="arbitrary"), ensure_ascii=False),
    json.dumps(BASE | dict(content="o"), ensure_ascii=False),
    json.dumps(BASE | dict(content="REVIEW"), ensure_ascii=False),
    json.dumps(BASE | dict(origin="EXERCISE"), ensure_ascii=False),
    json.dumps(BASE | dict(complete="true"), ensure_ascii=False),
    json.dumps(BASE | dict(complete=None), ensure_ascii=False),
    json.dumps(BASE | dict(evidence_id=7), ensure_ascii=False),
    json.dumps(BASE | dict(agency=" 우정사업본부"), ensure_ascii=False),
    json.dumps({k: v for k, v in BASE.items() if k != "evidence_id"}, ensure_ascii=False),
    json.dumps(BASE, ensure_ascii=False) + " trailing",
    json.dumps(BASE),  # 유니코드 이스케이프로 쓴 기관명
]


def lines():
    for combo in itertools.product(*FIELDS.values()):
        yield json.dumps(dict(zip(FIELDS, combo)), ensure_ascii=False)
    yield from MALFORMED


def run(exe, payload):
    return subprocess.run([exe], input=payload, capture_output=True, check=True).stdout.splitlines()


def main(original, rewrite):
    requests = list(lines())
    payload = "".join(r + "\n" for r in requests).encode()
    a, b = run(original, payload), run(rewrite, payload)
    assert len(a) == len(b) == len(requests), (len(a), len(b), len(requests))
    diffs = [(q, x, y) for q, x, y in zip(requests, a, b) if x != y]
    for q, x, y in diffs[:10]:
        print("DIFF", q, x.decode(), y.decode(), sep="\n  ")
    statuses = sorted({json.loads(x)["status"] for x in a})
    print(f"{len(requests)} requests, {len(statuses)} statuses seen, {len(diffs)} differences")
    return 1 if diffs else 0


if __name__ == "__main__":
    sys.exit(main(*sys.argv[1:3]))
