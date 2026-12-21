"""기준 그래프: 업무 → 세부기준 → 조항(호) → 요건·예외 개념.

세부기준은 기관의 비공개 대상정보 세부기준 표에서, 요건과 예외는 clauses.json(법 조문을 개념 문장으로
옮긴 것)에서 온다. 그래프는 무엇과 대조할지만 정한다. 등급을 미리 정해 두지 않는다.

    python -m p4c.rag.graph <세부기준.xlsx> <criteria.json>   # 기관 표를 JSON으로 추출(저장소 밖에 둔다)
"""
import json
import re
import sys
from dataclasses import dataclass
from pathlib import Path

CLAUSES = Path(__file__).with_name("clauses.json")


@dataclass(frozen=True)
class Criterion:
    id: int
    department: str
    task: str
    subject: str    # 비공개 대상정보 문구
    clauses: tuple  # 근거 조항의 호 번호

    @property
    def text(self):
        return f"{self.task} {self.subject}"

    @property
    def grade(self):
        """P4의 실험 규칙: 근거 조항에 제1~4호가 있으면 C, 아니면 S. 기관 확정 등급이 아니다."""
        return clause_grade(min(self.clauses))


def clause_grade(clause):
    return "C" if clause <= 4 else "S"


class Graph:
    def __init__(self, criteria, ontology):
        self.criteria = {c.id: c for c in criteria}
        self.requires = {int(k): v["requires"] for k, v in ontology["clauses"].items()}
        # 어느 조항에서든 공개 가능한 정보의 일반 개념을 예외와 함께 대조한다.
        self.unless = {int(k): v["unless"] + ontology["public"] for k, v in ontology["clauses"].items()}
        self.titles = {int(k): v["title"] for k, v in ontology["clauses"].items()}
        self._by_task = {}
        for c in criteria:
            self._by_task.setdefault(c.task, []).append(c.id)

    def of_task(self, task):
        """업무 → 세부기준."""
        return self._by_task.get(task, [])

    def clauses_of(self, criterion_ids):
        """세부기준 → 조항."""
        return sorted({k for i in criterion_ids for k in self.criteria[i].clauses})


def load_graph(criteria_path, clauses_path=CLAUSES):
    rows = json.loads(Path(criteria_path).read_text(encoding="utf8"))
    criteria = [Criterion(r["id"], r["department"], r["task"], r["subject"], tuple(r["clauses"])) for r in rows]
    return Graph(criteria, json.loads(Path(clauses_path).read_text(encoding="utf8")))


def extract(xlsx_path, out_path):
    """기관 표(연번, 소관부서명, 업무 단위과제명, 비공개 대상정보, 비공개 근거 조항)를 JSON으로 옮긴다."""
    import openpyxl

    sheet = openpyxl.load_workbook(xlsx_path, read_only=True, data_only=True).active
    rows = []
    for number, department, task, subject, basis in (r[:5] for r in list(sheet.values)[2:] if r[0]):
        clauses = [int(k) for k in re.findall(r"제([1-8])호", basis)]
        if not clauses:
            raise ValueError(f"row {number}: no clause in {basis!r}")
        rows.append(dict(id=int(number), department=department.strip(), task=task.strip(),
                         subject=str(subject).strip(), clauses=clauses))
    if [r["id"] for r in rows] != list(range(1, len(rows) + 1)):
        raise ValueError("criterion numbers are not consecutive")
    Path(out_path).write_text(json.dumps(rows, ensure_ascii=False, indent=1), encoding="utf8")
    return len(rows)


if __name__ == "__main__":
    print(extract(*sys.argv[1:3]), "criteria")
