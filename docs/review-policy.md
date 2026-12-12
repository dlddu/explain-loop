# PR 수동 승인 정책

> 수동 승인 케이스 · 위험 표면 · 의도적 제외 · 미탐 원장의 SSOT. 모델 `tbm_explain-loop-pr-manual-approval`, 템플릿 reconciler `templates/pr-manual-approval.tbm.md`.
> 판정기(`scripts/review-policy/judge.go`)는 **이 문서의 케이스 표**에서 대상 경로를 읽고, 자기 안에는 케이스 ID 집합만 가진다 — 케이스 본문을 판정기에 되풀이하지 않는다.

이 레포의 PR 수동 승인은 **하나의 프로세스**다. 판정기 하나가 PR 이 아래 케이스 어디에도 닿지 않았다고 확인될 때만 head 커밋에 `review/manual-approval` = success 를 붙이고, 기본 브랜치 ruleset 이 그 status 를 required 로 요구한다. 닿았을 가능성이 있으면 판정기는 아무 status 도 붙이지 않는다 — status 의 **부재**가 곧 「사람이 본다」이고, 판정기가 죽거나 판정이 불가능해도(정책 파싱 실패 · 정책과 판정기의 케이스 ID 불일치 · 빈 변경 목록 · files API 상한) 같은 결과가 된다. 사람의 승인은 PR 을 검토한 사람이 **같은 이름으로 직접 success 를 붙이는 것**(수동 status) 하나뿐이다.

케이스 집합은 사람의 결정이다. 저장소 소유자는 2026-11-04 「제품 문서(가치·PRD·테스트·여정) 변경은 사람 승인 대상, doc-tracker·목업·디자인 시스템은 제외」로 정했고, 이 문서는 그 결정대로 **MA1**(제품 문서)과 **MA2**(자기 참조)를 두었다. `deploy/`·`Dockerfile`·인증 코드를 사람 승인 케이스로 더 넣을지는 이 문서를 낸 제안 PR 에서 소유자에게 묻는다 — 그 답에 따라 아래 표·surface·anchors 와 판정기를 **같은 PR 에서** 함께 고친다.

## 프로세스

| 항목 | 값 |
|---|---|
| status context | `review/manual-approval` |
| 판정기 | `scripts/review-policy/judge.go` — Go 1.24+ 표준 라이브러리만 사용. `go run ./scripts/review-policy --policy docs/review-policy.md` 로 돌리고 표준 입력에는 변경 경로 목록(한 줄에 하나)을 넣는다. 종료 코드 0 = 케이스 미접촉, 1 = 접촉(케이스 ID 와 경로를 출력), 2 = 판정 불가. 대상 경로는 **이 문서의 케이스 표**에서 읽는다(정책이 SSOT) — 판정기 안에는 케이스 ID 집합(`MA1`·`MA2`)만 있고, 표의 ID 집합과 다르면 판정 불가로 멈춘다. 표의 대상 칸에 `!` 로 시작하는 경로가 있으면 그 케이스의 제외 경로로 본다 |
| 워크플로 | `.github/workflows/review-policy.yml` — `pull_request_target` 로 돈다. **base 브랜치**를 체크아웃해 base 쪽 판정기로 판정하고, PR 의 변경 경로는 `pulls/{n}/files` API 로 받아 판정기의 입력(데이터)으로만 쓴다. PR 코드는 체크아웃도 실행도 하지 않는다. 종료 코드 0 일 때만 status 를 붙이고, 1 이면 아무것도 붙이지 않으며, 2 면 워크플로가 실패한다 |
| 게이트 | 기본 브랜치 ruleset `default`(id 28214806 · active · 조건 `~DEFAULT_BRANCH` · bypass `never`)의 required status check — 이 정책의 것은 `review/manual-approval`(integration 고정 없음) 하나다. 같은 ruleset 이 CI 단일 게이트 `pr-gate`(integration 15368 · GitHub Actions 고정 · `.github/workflows/pr.yml`)도 요구하지만 그것은 이 정책의 대상이 아니다. **현재는 `pr-gate` 하나뿐이라 `review/manual-approval` 이 게이트에 없다** — ruleset 은 레포 밖 설정이라 이 저장소 App(권한에 `administration` 이 없음)이 고칠 수 없다. 저장소 소유자가 ruleset 화면에서 `review/manual-approval`(integration 고정 없음)을 required check 로 추가해야 게이트가 켜진다. **순서**: 워크플로가 먼저 main 에 붙어야 그 status 가 붙기 시작한다 — 그 전에 required check 로 추가하면 status 가 안 붙은 PR 이 전부 막힌다. 확인 명령: `gh api "repos/dlddu/explain-loop/rulesets/28214806" --jq '.rules[] | select(.type=="required_status_checks") | .parameters.required_status_checks[] | "\(.context) integration=\(.integration_id // "any")"'` → 지금은 `pr-gate integration=15368` 만 나오고, 추가된 뒤에는 `review/manual-approval integration=any` 가 함께 보여야 한다. `review/` 계열 다른 context 가 새로 생겨도 안 된다(R2). 앱에 고정하면 사람이 붙인 수동 status 가 인정되지 않으므로 `integration=any` 여야 한다(P8) |
| 사람 승인 | 수동 status (P7 고정) — 승인을 붙일 수 있는 사람: 저장소 소유자(`dlddu`). PR 을 검토한 뒤 head 커밋에 직접 붙인다: `gh api -X POST "repos/dlddu/explain-loop/statuses/<head sha>" -f state=success -f context=review/manual-approval -f description="수동 승인 — <승인자>" -f target_url=<PR URL>`. 이 레포에는 승인 전용 도구가 등록되어 있지 않다(연결된 k3s MCP 서버는 commit status 를 붙이는 도구를 노출하지 않는다) — 도구가 등록되면 **그 도구가 붙일 수 있는 context 범위**를 이 칸에 적어야 한다(P8: 승인 네임스페이스 밖의 required check 를 그 도구가 못 쓰게 해야 한다). ruleset bypass · 관리자 머지 · required check 해제는 승인 경로가 아니다. 승인은 head 커밋에 묶인다 — 승인 뒤 새 푸시가 오면 승인은 무효가 되고 판정기가 다시 판정한다 |
| 마지막 재검토 | 2026-12-12 |
| 다음 재검토 | 2027-03-12 |

재검토 때는 날짜만 옮기지 않는다: 아래 `surface` 블록이 여전히 위험을 다 담는지(위험이 새 위치·새 기술로 나타나지 않았는지), ruleset 의 bypass 목록이 비어 있는지(admin 권한 필요)를 사람이 보고 결과를 이 절에 한 줄로 남긴다.

## 수동 승인 케이스

| ID | 대상 | 이유 |
|---|---|---|
| MA1 | `docs/explain-loop-values.md` · `docs/explain-loop-prd-*.md` · `docs/explain-loop-test-*.md` · `docs/explain-loop-journey-*.md` | 제품 문서 — 가치·PRD·테스트·여정의 **모든** 변경(개명은 옛 경로와 새 경로 둘 다 판정 입력이 된다). 제품이 무엇을 왜 하는가의 결정이고 소유자는 사용자다(`docs/explain-loop-values.md` 「제품 소유자」). 정합성 루프가 어긋남을 「문서를 구현에 맞추는」 방향으로 닫으면 제품 결정이 사람 눈 없이 바뀐다. 테스트 문서는 AC 의 검증 기준을 정하므로 함께 건다. 집계(doc-tracker)·목업·디자인 시스템은 2026-11-04 결정으로 대상이 아니다 |
| MA2 | `scripts/review-policy/` · `.github/workflows/review-policy.yml` · `docs/review-policy.md` | 판정기·워크플로·정책 자신. 워크플로가 `pull_request_target` 이라 PR 은 **base 쪽 판정기**로 판정된다 — PR 이 규칙을 고쳐 자기를 통과시킬 수는 없지만, 그 변경 자체(케이스를 줄이거나 자기 경로를 빼는 편집)는 옛 판정기가 보지 못한 채 다음 PR 부터 효력을 가진다. 그래서 이 경로의 변경은 사람 눈에 올린다 |

## 위험 표면

케이스의 위험이 레포에 나타나는 모양. reconciler as-is 지문이 이 블록에 걸리는 (파일, 토큰) 집합을 잰다 — 위험 신호가 새 파일에 나타나면 지문이 움직여 이 정책이 다시 판정된다. 걸리는 파일은 전부 위 케이스에 덮이거나 아래 「의도적 제외」에 있어야 한다.

```surface
scope: docs scripts/review-policy .github/workflows/review-policy.yml
exclude: ^docs/explain-loop-doc-tracker/
ere: ^## 제품 가치|^## 제품 소유자|^## 제품 한 줄 정의|^### V[0-9]+:|^## Acceptance Criteria|^## 달성 가치|^## 검증 대상 AC|^## 테스트 시나리오|^### T[0-9]+-S[0-9]+:|^## 여정
ere: review/manual-approval|pull_request_target
```

## 앵커

케이스가 이름으로 지목하는 경로. 하나라도 사라지면 그 케이스는 죽은 케이스다 — 판정기와 이 문서를 새 위치로 옮기거나, 위험 자체가 사라졌으면 케이스를 지운다.

```anchors
docs/explain-loop-values.md
docs/explain-loop-prd-*
docs/explain-loop-test-*
scripts/review-policy/judge.go
.github/workflows/review-policy.yml
docs/review-policy.md
```

## 의도적 제외

판정기가 보지 않지만 위 케이스의 위험에 닿을 수 있는 변경. 재개 조건이 참이 되면 그 행을 지우고 케이스를 더한다. 제외를 연장하려면 새 재개 조건을 쓴다(조건 없는 연장은 조용한 영구 면제다).

| 대상 | 사유 | 재개 조건 | 소관 |
|---|---|---|---|
| `docs/explain-loop-doc-tracker/` | 문서 체계의 집계 — 가치·PRD·AC·테스트 연결 상태를 옮겨 적은 것이지 결정 그 자체가 아니다. 2026-11-04 저장소 소유자 결정으로 제품 문서 케이스(MA1)에서 제외했고, 위험 표면의 `exclude` 로도 표면에서 뺀다 | `docs/explain-loop-doc-tracker/` 안의 `### 수용된 위험` 절이 `(없음)` 대신 실제 항목을 담는다 — 관측 리터럴: 그 절 바로 다음 줄의 `- (없음)` 이 사라진다 (지금: `### 수용된 위험` 다음이 `- (없음)`) | 저장소 소유자(`dlddu`) |

## 미탐 원장

`review/manual-approval` 이 자동으로 붙어 머지된 PR 에서, 사람 승인이 필요했던 변경을 뒤늦게 발견하면 한 행을 더한다. 보강 케이스 ID 는 케이스 표와 판정기에 실재해야 한다. 비어 있는 것이 정상이다.

| PR | 놓친 것 | 보강 케이스 ID | 기록일 |
|---|---|---|---|
