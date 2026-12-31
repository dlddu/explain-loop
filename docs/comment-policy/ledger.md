# 주석 판정 원장

## L 표면 — 줄머리 주석

| 판정일 | 범위(파일) | 주석 줄 수 | 지문 | 판정 | 결과 |
|---|---|---|---|---|---|
| 2026-12-15 | `.github/workflows/image.yml`, `.github/workflows/pr.yml`, `.github/workflows/test.yml` | 91 | `sha256:6fbcf1b9cbfe25a203a52c05fcba224ece414a308091889ad94ae1f870609e89` | — | 미판정 — 워크플로 파일 편집은 App installation 에 `workflows: write` 권한이 없어 이번 PR 로 push 할 수 없다 (선행 조건: 저장소 소유자가 권한을 주거나 편집을 직접 반영) |
| 2026-12-15 | `Dockerfile`, `main.go` | 9 | `sha256:d866849756f4342b425c240d5b7bd4549003b5fb59ee8dea28a5f4be7548b6a5` | — | 미판정 — 열린 PR #3(인증 게이트 + 패턴 레지스트리 PRD-1)이 같은 파일을 고쳐 이번 슬라이스에서 뺀다. 선행 조건: 이 PR 이 머지되어 이 파일이 다시 손대여지면 그때의 줄 수·지문을 재고 판정한다. 이어받는 주체: 감지 단계 |
| 2026-12-15 | `deploy/base/deployment.yaml`, `deploy/base/kustomization.yaml`, `deploy/overlays/e2e/kustomization.yaml`, `deploy/overlays/prod/kustomization.yaml`, `deploy/overlays/prod/pvc.yaml` | 34 | `sha256:9fe1a33013d141ef50cdbf5f4a7dc4d78d1220c4a1b8d066364f0de1252891f4` | 완료 | 유지 34 · 제거 6 — [passes/2026-12-15-deploy-manifests.md](passes/2026-12-15-deploy-manifests.md) |
| 2026-12-31 | `internal/auth/auth.go`, `internal/auth/auth_test.go`, `internal/mcp/tools.go`, `internal/mcp/tools_test.go`, `internal/registry/registry.go`, `internal/registry/registry_test.go`, `internal/registry/seed.go` | 90 | `sha256:d0bff8ebb7a284a777c5fc56c2dc82dfd0fed275dee4bfb877684e3e67d8f7c8` | — | 미판정 — 열린 PR #3(인증 게이트 + 패턴 레지스트리 PRD-1)이 새로 추가한 파일이라 이번 슬라이스에서 뺀다. 선행 조건: 이 PR 이 머지되어 이 파일이 다시 손대여지면 그때의 줄 수·지문을 재고 판정한다. 이어받는 주체: 감지 단계 |
| 2026-12-15 | `internal/mcp/mcp.go`, `internal/server/server.go`, `internal/version/version.go` | 24 | `sha256:94b05e9508100d55858a0df0638ed810883b7f7524744c60674a04edf8c709ab` | — | 미판정 — 열린 PR #3(인증 게이트 + 패턴 레지스트리 PRD-1)이 같은 파일을 고쳐 이번 슬라이스에서 뺀다. 선행 조건: 이 PR 이 머지되어 이 파일이 다시 손대여지면 그때의 줄 수·지문을 재고 판정한다. 이어받는 주체: 감지 단계 |
| 2026-12-31 | `scripts/review-policy/judge.go` | 31 | `sha256:c497b9a2477e71b03c655ba7119b53b8cbf831575519d8ce7550ed867a4a73a7` | — | 미판정 — 열린 PR #10(수동 승인 판정기 주석 판정)이 이 파일을 판정하므로 이번 슬라이스에서 뺀다. 선행 조건: PR #10 이 머지되면 그때의 줄 수·지문·판정으로 이 행을 갱신한다. 이어받는 주체: 감지 단계 |
| 2026-12-15 | `scripts/comment-policy/doc.go`, `scripts/comment-policy/gate.sh`, `scripts/comment-policy/gate_test.go` | 10 | `sha256:0e9569964921bec00c67f5de52e0e9761ce87179faf38db45faecab51af39dff` | 완료 | 유지 10 · 제거 0 — [passes/2026-12-15-deploy-manifests.md](passes/2026-12-15-deploy-manifests.md) |

## D 표면 — Python docstring 본문

| 판정일 | 범위(파일) | 주석 줄 수 | 지문 | 판정 | 결과 |
|---|---|---|---|---|---|

## E 표면 — 줄 끝·줄 중간 주석

| 판정일 | 범위(파일) | 주석 줄 수 | 지문 | 판정 | 결과 |
|---|---|---|---|---|---|

## 읽는 법

- **행**: 판정 대상 범위를 파일 묶음으로 나눈 단위다. 행은 순번이 아니라 범위(첫 파일 경로)로 가리키며, 사전순으로 놓는다.
- **주석 줄 수**: 그 행의 파일에 지금 있는 L 표면 주석 줄 수다. 게이트가 실측과 같아야 한다.
- **지문**: 그 행의 파일에 있는 L 표면 주석 줄(`경로:본문`)을 정렬해 이어 붙인 sha256다. `sha256:` 접두사가 붙는다.
- **판정**: 그 행의 현재 지문에 대해 필요성 판정을 마쳤으면 `완료`, 아니면 `—`다. `—` 은 실패가 아니라 「다음 판정 슬라이스가 가져간다」는 뜻이다.
- **결과**: 제거·유지 요약과 판정 상세 파일 링크다. 경위·재측정 노트는 여기에 두지 않고 `passes/` 파일이나 PR 본문으로 간다.
- **합계·잔량**: 원장에 손으로 쓴 합계·잔량 행은 두지 않는다. 집계는 게이트가 표와 실측에서 계산해 출력한다.
- **주석을 추가하는 PR** 은 자기 파일의 행을 더하거나 고치고 판정 칸을 `—` 로 둔다.
- **빈 행(`—`)의 사유**: 결과 칸에 사유와 선행 조건·주체를 적는다. 이번 원장의 `—` 다섯 행은 각각 App 권한(워크플로), 열린 PR #3(내부 코드·루트 파일·신규 파일 7개), 열린 PR #10(수동 승인 판정기 `scripts/review-policy/judge.go`) 때문이다.
