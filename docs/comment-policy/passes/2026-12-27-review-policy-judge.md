# 판정 패스 — 2026-12-27 · 수동 승인 판정기(scripts/review-policy/judge.go)

task `rct_20261225-0001` · model `tbm_explain-loop-comment-necessity` · 슬러그 `review-policy-judge`

## 이 패스가 판정한 범위

| 범위(파일) | 판정 전 줄 수 | 판정 후 줄 수 | 유지 | 제거 |
|---|---|---|---|---|
| `scripts/review-policy/judge.go` | 31 | 15 | 15 | 16 |

이 패스가 판정한 범위는 PR #5(수동 승인 프로세스 신설)가 추가한 판정기 `scripts/review-policy/judge.go` 다. 이 파일의 L 표면 주석 31줄은 원장 어느 행에도 등재되지 않아 전수 불변식이 깨졌고(게이트 `L 표면에 없는 파일: scripts/review-policy/judge.go`), `passes/` 에 유지 사유도 기록돼 있지 않았다. 이 패스는 31줄을 필요성 시험으로 한 줄씩 판정해 유지 15줄·제거 16줄을 확정했고, 유지분마다 사유 한 문장을 적었다. 행의 상태와 사유는 [ledger.md](../ledger.md) 에 있다.

## 제거 목록

### `scripts/review-policy/judge.go` (16줄)

- 「Usage:」 블록(4줄 — `Usage:`·빈 줄·`go run ./scripts/review-policy --policy docs/review-policy.md < paths.txt`·빈 줄) — 저장소 문서 재진술(실행 형식과 표준 입력 계약은 정책 문서 `docs/review-policy.md` 「프로세스」 칸이 SSOT) + 코드 재진술(flag 기본값과 표준 입력 읽기가 코드에 있음)
- 「Exit codes:」 블록(6줄 — `Exit codes:`·빈 줄·종료 코드 0/1/2 세 줄·빈 줄) — 저장소 문서 재진술(종료 코드 0/1/2 와 그 뜻이 정책 문서 「프로세스」 칸에 있음) + 코드 재진술(`os.Exit` 호출이 코드를 말함)
- 「loadRules reads the case table of the policy document. The table row is "| ID | 대상 | 이유 |" — the target column carries the paths as backticked literals, and a leading "!" marks an exclusion.」(3줄) — 저장소 문서 재진술(케이스 표의 열 구성과 `!` 제외 규칙이 정책 문서 「수동 승인 케이스」 표에 있음) + 코드 재진술(표 행 정규식과 cells 인덱스가 같은 내용을 말함)
- 「cells[0] is the empty string before the leading "|", cells[1] the ID and cells[2] the target column.」(2줄) — 코드 재진술(바로 위 `strings.Split` 표현의 인덱스 의미)
- 「readPaths reads the changed paths from the given reader, one path per line.」(1줄) — 코드 재진술(함수 이름과 입력 계약이 코드에 있음)

## 유지 목록

### `scripts/review-policy/judge.go`

- 「Command judge decides whether a pull request touches any manual-approval case.」 — doc 주석 수준(이름으로 시작하는 한 줄 요약)이므로 시험 면제다.
- 「This program is not the SSOT of the cases: docs/review-policy.md is. The policy table holds the case IDs and their target paths; this program keeps only the set of case IDs it can decide and reads everything else from the policy document, so a case body never drifts between the document and the judge.」 — 코드 검사는 ID 집합만 비교하므로 같은 ID 를 유지한 채 판정기에 케이스 본문을 넣으면 문서와 조용히 갈라진다 — 이 불변식을 지키게 해 주는 게 이 주석이다.
- 「The judge never approves anything. It only reports which case, if any, a human has to look at.」 — 승인 status 를 사람이 직접 붙이는 것이 프로세스 그 자체라 판정기가 승인·부정을 쓰면 사람이 붙인 승인 경로가 깨진다 — 여기서 무엇을 하지 않는지가 곧 프로세스다.
- 「judgeCaseIDs is the set of case IDs this judge can decide. The policy document must declare exactly these IDs — a disagreement means the two sides drifted and the judge refuses to decide.」 — 정책 문서와 판정기의 케이스 ID 집합이 어긋나면 판정기가 실행을 막으므로 한쪽만 고치면 다른 쪽이 깨진다 — 어느 파일을 함께 고쳐야 하는지가 코드에는 없다.
- 「matches reports whether the path is covered by one of the patterns. A pattern holding "*" is a glob, a pattern ending with "/" is a directory prefix, and anything else is an exact path.」 — 정책 표의 대상 경로가 성립하는 형태는 이 셋뿐이라 다른 형태를 쓰면 조용히 매칭되지 않아 그 케이스가 아예 발동하지 않는다 — 케이스 발동 여부는 사람 눈에 보이는 자리가 아니다.

패키지 doc 주석의 빈 줄 2줄은 godoc 문단 구분자라 남겼다(장식이 아니라 주석 블록 구조다).

## 이번 패스에서 다루지 않은 범위

- `.github/workflows/image.yml` · `pr.yml` · `test.yml` (91줄) — 판정은 끝냈지만 이 저장소 App 에 `workflows` 권한이 없어 편집을 push 할 수 없다. 적용 가능한 diff 는 PR #7 본문에 있다. 선행 조건: 저장소 소유자가 App installation 에 `workflows: write` 를 주거나 편집을 직접 반영. 이어받는 주체: 저장소 소유자(`dlddu`).
- `Dockerfile` · `main.go` (3줄) — 열린 PR #3(인증·패턴 레지스트리)이 같은 파일을 고쳐 이번 슬라이스에서 뺀다. 이어받는 주체: 감지 단계(다음 판정 슬라이스).
- `internal/mcp/mcp.go` · `internal/server/server.go` (15줄) — 열린 PR #3 와 그 위에 적층된 PR #8 이 같은 파일을 고쳐 이번 슬라이스에서 뺀다. 이어받는 주체: 감지 단계(다음 판정 슬라이스).
- `internal/version/version.go` (3줄) — 열린 형제 task `rct_20261224-0001`(PR #9)가 판정 중이므로 여기서는 건드리지 않는다. 이어받는 주체: 형제 task `rct_20261224-0001`.
