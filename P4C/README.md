# DOXIM P4C

P4.063(업무 정보와 지식그래프의 기여도 실험, [`P4/poc/study063`](../P4/poc/study063/))을 독립적으로 다시 쓴 구현입니다. 실험 설계와 수치는 바꾸지 않았습니다. 목적은 두 가지입니다.

- 원본 구현이 계획서대로 계산하는지 다른 코드로 확인한다.
- 단계별(A 본문 → B 업무명 → C 세부기준 → D 그래프) 기여를 한 번의 명령으로 다시 잴 수 있게 한다.

P4C는 P4의 파일을 고치지 않습니다. P4의 결과와 잠금 파일도 쓰지 않습니다.

## 구성

| 경로 | 역할 | 대응하는 P4 원본 |
| --- | --- | --- |
| [judge](judge/src/main.rs) | 조정 제안 판정기(Rust) | `study063/src/main.rs` |
| [p4c/context.py](p4c/context.py) | 업무 그래프(context.json) 읽기 | `catalog.py`, `engine.py`의 초기화 |
| [p4c/features.py](p4c/features.py) | A~D와 대조군의 입력 특성 | `engine.py`의 `features`, `search.py`의 `matchinfo` |
| [p4c/model.py](p4c/model.py) | 선형 판별기 학습과 예측 | `engine.py`의 `fit`, `results` |
| [p4c/scoring.py](p4c/scoring.py) | 채점, 방법 간 변화, 두 구현 비교 | `score.py`, `audit.py` |
| [p4c/embed.py](p4c/embed.py) | S-RoBERTa 문장 벡터 | `engine.py`의 `vectors` |
| [p4c/\_\_main\_\_.py](p4c/__main__.py) | 학습 → 예측 → 채점 → P4와 비교 | `prepare.py` 이후의 실행 순서 |

원본은 060~062 단계의 모듈을 연쇄로 불러오고 import 시점에 기관 자료와 모델을 요구합니다. P4C는 필요한 입력을 인자로 받으므로 자산이 없는 환경에서도 시험할 수 있습니다. P4.062 동결 등급(`frozen`)과 이전 조항 보정(`probe`)은 063 이전 단계의 산출물이라 다시 만들지 않았습니다.

## 원문 없이 검증하기

```sh
pip install -r P4C/requirements.txt
python -m pytest P4C/tests
cargo test --locked --manifest-path P4C/judge/Cargo.toml
```

판정기 전수 대조는 두 실행파일을 빌드한 뒤 실행합니다.

```sh
cargo build --release --locked --manifest-path P4/poc/study063/Cargo.toml
cargo build --release --locked --manifest-path P4C/judge/Cargo.toml
python P4C/tests/judge_diff.py P4/poc/study063/target/release/postal-context P4C/judge/target/release/p4c-judge
```

Windows에서는 실행파일 이름에 `.exe`를 붙입니다.

| 시험 | 확인하는 것 |
| --- | --- |
| `test_equivalence.py` | 합성 자료에서 P4 원본 엔진과 P4C의 특성 행렬, 학습된 가중치, 예측이 완전히 같다 |
| `test_run.py` | P4 작업 폴더와 같은 배치의 합성 자료로 전체 실행 결과가 원본 엔진과 같다 |
| `test_scoring.py` | P4가 공개한 `per-item.csv`를 P4C 채점기로 다시 채점하면 `scores.csv`, `deltas.csv`와 같다 |
| `judge_diff.py` | 요청 필드의 모든 조합(196,626건)에서 두 판정기의 출력이 바이트 단위로 같다 |

원본 엔진은 고치지 않고 불러옵니다. 원본이 import하는 `catalog`, `corpus`, `search`만 대역으로 바꾸고, 계산에 쓰이는 `normal`, `top`, `matchinfo`는 원본 소스에서 그대로 꺼내 씁니다([tests/original.py](tests/original.py)).

이 시험들은 구현이 같은지를 봅니다. 실제 문서에서의 정확도는 아래 재실행으로만 확인할 수 있습니다.

## 실제 자료로 성능 비교하기

P4.063을 실행했던 환경(기관 자료와 `local-out`이 있는 곳)에서 실행합니다.

```sh
python -m p4c --poc <P4/poc 폴더> --postal-root <P4_POSTAL_ROOT> --out <새 결과 폴더>
```

저장소의 `P4C` 폴더에서 실행하거나 `PYTHONPATH`에 `P4C`를 넣습니다. 결과 폴더에 다음이 생깁니다.

- `per-item.csv`, `scores.csv`, `deltas.csv`: P4의 공개 CSV와 같은 열(A, B, C, D, shuffled, rewired).
- `vs-p4.csv`: 묶음·입력 방식·방법별로 P4 공개 결과와 다른 문서 수.

차이가 하나도 없으면 종료 코드 0, 있으면 1입니다. 정답 파일은 모든 예측을 저장한 뒤에 읽습니다. scikit-learn과 onnxruntime 버전이 P4 실행 때와 다르면 가중치가 미세하게 달라질 수 있습니다.

## 다시 쓰면서 확인한 점

- **대조군 `shuffled`는 그래프 연결을 거의 섞지 않습니다.** 세부기준 열만 재배열하는데, 업무·과제 → 세부기준 → 각 호 경로는 두 행렬을 같은 순서로 재배열하므로 합이 그대로입니다. 개념 지지·예외 특성은 열 순서만 바뀌어 다시 학습한 선형 모델에는 같은 정보입니다. 실제로 어긋나는 것은 재배열하지 않은 세부기준 문구 유사도와 그래프의 대응뿐입니다. "D 연결을 섞어 재학습" 행은 그래프를 제거한 대조로 읽을 수 없습니다.
- **모의 기준등급은 A~D의 등급 예측에 들어가지 않습니다.** 과제의 `trial_grade`는 판정기 흐름 시험(`pilot.py`)에만 쓰입니다. 063의 등급 차이는 기준등급 편중이 아니라 특성 추가에서 나옵니다.
- **`frozen`과 `probe`를 뺀 모든 열은 본문 벡터 하나에 단계를 덧붙인 것**이라, 공개된 `per-item.csv`만으로 단계별 손익을 문서 단위로 볼 수 있습니다(`scoring.deltas`).
