# 판정 패스 — 2026-12-25 · 버전 정보 주석(internal/version/)

task `rct_20261224-0001` · model `tbm_explain-loop-comment-necessity` · 슬러그 `internal-version`

## 이 패스가 판정한 범위

| 범위(파일) | 판정 전 줄 수 | 판정 후 줄 수 | 유지 | 제거 |
|---|---|---|---|---|
| `internal/version/version.go` | 3 | 3 | 3 | 0 |

원장 `internal/` 행은 이 슬라이스에서 두 행으로 갈라졌다. `internal/mcp/mcp.go`·`internal/server/server.go`(15줄)는 열린 PR #3(인증·패턴 레지스트리)와 그 위에 적층된 PR #8(요청·컨텍스트 수집)이 같은 파일을 고쳐 이번 슬라이스에서 뺐고, 어느 열린 PR도 고치지 않는 `internal/version/version.go`(3줄)는 이번 슬라이스가 가져갔다. 각 범위의 상태와 사유는 [ledger.md](../ledger.md) 에 있다.

## 제거 목록

없음 — 이 슬라이스는 제거 0줄이다. 세 주석이 모두 유지 대상(아래 유지 목록)에 든다.

## 유지 목록

### `internal/version/version.go`

- 「Package version holds the service identity reported by /healthz and MCP initialize.」 — doc 주석 수준(패키지 주석이 이름으로 시작하는 한 줄 요약)에 해당하므로 별도 사유를 두지 않는다.
- 「Name is the service name.」 — doc 주석 수준(exported 식별자 주석이 이름으로 시작하는 한 줄 요약)에 해당하므로 별도 사유를 두지 않는다.
- 「Version is overridden at build time with -ldflags "-X .../version.Version=<sha>".」 — doc 주석 수준(exported 식별자 주석이 이름으로 시작하는 한 줄 요약)에 해당하므로 별도 사유를 두지 않는다.

## 이번 패스에서 다루지 않은 범위

- `.github/workflows/image.yml` · `pr.yml` · `test.yml` (91줄) — 판정은 끝났고 유지 사유 30건은 [2026-12-15-deploy-manifests.md](2026-12-15-deploy-manifests.md) 에 기록돼 있으나, 제거 판정 23줄이 `main` 에 그대로 남아 있다. 이 저장소 App installation 에 `workflows` 권한이 없어 워크플로 편집을 push 할 수 없다 — 2026-12-25 실측: `git push` 가 GitHub 에서 거부했다(`refusing to allow a GitHub App to create or update workflow '.github/workflows/image.yml' without 'workflows' permission`). 선행 조건: 저장소 소유자(`dlddu`)가 App installation 에 `workflows: write` 를 주거나 편집을 직접 반영. 이어받는 주체: 저장소 소유자(`dlddu`).
- `Dockerfile` · `main.go` (3줄) — 열린 PR #3 가 같은 파일을 고쳐 이번 슬라이스에서 뺀다. 이어받는 주체: 감지 단계.
- `internal/mcp/mcp.go` · `internal/server/server.go` (15줄) — 열린 PR #3 와 그 위에 적층된 PR #8 이 같은 파일을 고쳐 이번 슬라이스에서 뺀다. 이어받는 주체: 감지 단계.
