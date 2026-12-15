# 주석 판정 원장

## L 표면 — 줄머리 주석

| 판정일 | 범위(파일) | 주석 줄 수 | 지문 | 판정 | 결과 |
|---|---|---|---|---|---|
| 2026-12-15 | `.github/workflows/image.yml`, `.github/workflows/pr.yml`, `.github/workflows/test.yml` | 68 | `sha256:93764cea2de20f567ae81a4c40cfe6a6a0ee3a386c40b49c70c73edd2ea029da` | 완료 | 유지 68 · 제거 23 — [passes/2026-12-15-ci-deploy-contract.md](passes/2026-12-15-ci-deploy-contract.md) |
| 2026-12-15 | `Dockerfile`, `main.go` | 3 | `sha256:6570ce814dce6896fb92185ab3378912ae5e8309aa3f983d1f3f62a795222801` | — | 미판정 — 열린 PR #3(认证·패턴 레지스트리)이 같은 파일을 고쳐 이번 슬라이스에서 뺀다 |
| 2026-12-15 | `deploy/base/deployment.yaml`, `deploy/base/kustomization.yaml`, `deploy/overlays/e2e/kustomization.yaml`, `deploy/overlays/prod/kustomization.yaml`, `deploy/overlays/prod/pvc.yaml` | 34 | `sha256:9fe1a33013d141ef50cdbf5f4a7dc4d78d1220c4a1b8d066364f0de1252891f4` | 완료 | 유지 34 · 제거 6 — [passes/2026-12-15-ci-deploy-contract.md](passes/2026-12-15-ci-deploy-contract.md) |
| 2026-12-15 | `internal/mcp/mcp.go`, `internal/server/server.go`, `internal/version/version.go` | 18 | `sha256:a5d2f345d074c1cdec90d1afb2a05cd0bea389b859765b98940b551c14f27644` | — | 미판정 — 열린 PR #3(认证·패턴 레지스트리)이 같은 파일을 고쳐 이번 슬라이스에서 뺀다 |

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
- **주석을 추가하는 PR**: 자기 파일의 행을 더하거나 고치고 판정 칸을 `—` 로 둔다. 새 행은 범위(첫 파일 경로)의 사전순 자리에 놓는다.

