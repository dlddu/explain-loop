# explain-loop

> 설명할 때 쓰는 **패턴**을 관리하고, 어떤 패턴으로 설명했고 **얼마나 이해됐는지**를 쌓아서,
> 다음 설명을 더 잘 이해되게 만드는 도구.

```
요청 ──▶ 컨텍스트 수집 ──▶ 패턴 선택(+근거) ──▶ 설명 생성 ──▶ 이해도 점수
  ▲                                                              │
  └───────────────────── 다음 선택에 반영 ◀──────────────────────┘
```

## 문서 지도

| 계층 | 문서 | 내용 |
|------|------|------|
| 가치 | [explain-loop-values.md](docs/explain-loop-values.md) | 최상위 판단 기준 (V1–V5) |
| PRD-1 | [explain-loop-prd-pattern-registry.md](docs/explain-loop-prd-pattern-registry.md) | 설명 패턴의 동적 관리 |
| PRD-2 | [explain-loop-prd-context-capture.md](docs/explain-loop-prd-context-capture.md) | 요청·컨텍스트 수집과 저장 |
| PRD-3 | [explain-loop-prd-pattern-selection.md](docs/explain-loop-prd-pattern-selection.md) | 패턴 선택·근거 저장·설명 생성 |
| PRD-4 | [explain-loop-prd-understanding-feedback.md](docs/explain-loop-prd-understanding-feedback.md) | 이해도 점수화와 다음 설명 반영 |
| 테스트 | `docs/explain-loop-test-*.md` | PRD별 AC 검증 시나리오 (T1–T4) |
| 상태 | [explain-loop-doc-tracker/](docs/explain-loop-doc-tracker/index.md) | 가치–PRD–AC–테스트 연결 상태 (월별) |

## 아직 정하지 않은 것 (구현 전 결정 필요)

PRD는 구현 형태와 무관하게 썼다. 아래는 구현을 시작하기 전에 정해야 한다.

1. **제품 형태** — Claude 스킬 / MCP 서버 / CLI / 웹앱 중 무엇으로 시작할지.
   설명 생성은 LLM이 하고, 이 도구는 패턴·기록·점수를 관리하는 쪽이 자연스럽다
   (예: MCP 서버가 `select_patterns`, `record_explanation`, `submit_score` 도구를 노출).
2. **저장소** — 패턴 레지스트리는 JSON 파일로 저장한다(결정 001, 아래 「결정 기록」).
   요청·점수 기록도 JSON 파일로 저장한다(결정 002, 아래 「결정 기록」).
3. **사용자 범위** — 단일 사용자(나 자신)용인지, 여러 학습자를 구분하는지.
   PRD는 학습자 구분이 가능하도록 썼다.
4. **컨텍스트 수집 범위** — 대화 전체를 남길지 발췌만 남길지, 민감 정보는 어떻게 다룰지.

## 결정 기록

사람이 소유한 구현 결정을 남긴다. 각 결정은 그 결정을 담은 PR 이 머지될 때 확정된다.

### 결정 001 — 패턴 레지스트리 저장 방식

- 상태: 제안 (제안 PR 머지 시 확정)
- 시점: 2026-12-12
- 결정 주체: 저장소 소유자 (dlddu)
- 관련 가치: V4 (진화하는 패턴 레퍼토리) · 관련 PRD: PRD-1 (설명 패턴 레지스트리)

#### 결정할 질문

패턴 레지스트리(PRD-1)의 데이터를 어떤 형태로 저장할 것인가?

#### 선택지

- **A. JSON 파일 (권장)** — 단일 JSON 파일에 패턴 정의를 저장하고, 패턴마다 version 필드로 갱신 이력을 보존한다.
- **B. SQLite** — 요청·점수 기록이 늘어날 때를 대비해 처음부터 SQL DB를 쓴다.
- **C. git 관리 YAML 파일** — 저장소를 git 의 버전 관리에 맡긴다.

#### 추천안

**A. JSON 파일.** 운영 볼륨이 이미 단일 writer(EFS RWX 1Gi, Deployment strategy Recreate)로 정해져 있고,
패턴 수와 변경 주기가 작아 DB 의 이점을 당장 얻기 어렵다. 다만 git 저장소가 아니라 런타임 파일에
저장하므로, 패턴 이력 보존은 git 대신 패턴의 version 필드와 이전 버전 보존으로 처리한다.
B 를 선택하면 저장 계층만 교체하면 되고, C 를 선택하면 런타임 쓰기 경로가 불필요해지므로
런타임 볼륨 사양과 어긋난다.

#### 근거 원문

- README 「아직 정하지 않은 것」 2번 — "**저장소** — git으로 관리하는 파일(JSON/YAML)인지, DB인지. 패턴 레지스트리는 파일+git이 버전 관리에 유리하고, 요청·점수 기록은 양이 늘면 DB가 유리하다."
- 모델 정의(tbm_explain-loop-docs-impl) — "운영 볼륨 `/data`(efs RWX 1Gi, 단일 writer — Deployment `strategy: Recreate`)만 정해져 있고 파일(JSON 등)인지 SQLite인지는 README 「아직 정하지 않은 것」에 남아 있다. **저장 방식을 정하는 것은 사람의 결정이므로 첫 구현 슬라이스가 그 결정을 요구하면 계획에 결정 요청으로 올린다.**"

#### 이 결정이 남기는 구현 결과

- 패턴 정의는 운영 볼륨의 단일 JSON 파일(data/patterns.json)에 저장한다.
- 갱신(update_pattern)은 버전 번호를 1 증가시키고 이전 버전 정의를 보존한다.
- 저장 계층은 registry 패키지 한 곳에만 두고, B 나 C 를 선택하면 그 계층만 교체한다.

### 결정 002 — 요청·컨텍스트 기록 저장 방식

- 상태: 제안 (제안 PR 머지 시 확정)
- 시점: 2026-12-21
- 결정 주체: 저장소 소유자 (dlddu)
- 관련 가치: V3 (설명 방식의 근거가 남는다) · 관련 PRD: PRD-2 (설명 요청·컨텍스트 수집)

#### 결정할 질문

설명 요청·컨텍스트 기록(PRD-2)을 어떤 형태로 저장할 것인가?

#### 선택지

- **A. JSON 파일 (권장)** — 요청은 `data/requests.json`, 학습자 프로필은 `data/learners.json` 에 저장하고, 기록은 원문 그대로 보존한다.
- **B. SQLite** — 요청·점수 기록이 늘어나는 것을 대비해 처음부터 SQL DB 를 쓴다.
- **C. git 관리 YAML 파일** — 저장소를 git 의 버전 관리에 맡긴다.

#### 추천안

**A. JSON 파일.** 운영 볼륨이 단일 writer(EFS RWX 1Gi, Deployment strategy Recreate)이고 기록은
요청 단위로 append 되지만 읽기는 최근 것 위주다. 그런데 PRD-2 는 요청 원문을 가공 없이 보존해야
하므로(AC2.1) 기록 단위의 스키마가 자주 바뀌기 쉬운 데이터다 — 그 변화가 잦은 스키마를 DB 마이그레이션으로
따라가는 비용이 크다. A 를 선택하면 저장 계층은 `capture` 패키지 한 곳에만 두므로 B 를 나중에 선택해도
그 계층만 교체하면 된다.

#### 근거 원문

- README 「아직 정하지 않은 것」 2번 — "**저장소** — 패턴 레지스트리는 파일+git이 버전 관리에 유리하고, 요청·점수 기록은 양이 늘면 DB가 유리하다." / 결정 001 이 남긴 상태 — "요청·점수 기록은 아직 정하지 않았다 — 양이 늘면 DB가 유리하다."
- 모델 정의(tbm_explain-loop-docs-impl) — "**저장 방식 미정(등록 시점)** … **저장 방식을 정하는 것은 사람의 결정이므로 첫 구현 슬라이스가 그 결정을 요구하면 계획에 결정 요청으로 올린다.**"

#### 이 결정이 남기는 구현 결과

- 요청은 운영 볼륨의 `data/requests.json`, 학습자 프로필은 `data/learners.json` 에 저장한다.
- 원문은 가공 없이 보존하고(AC2.1), 학습자 스냅샷은 요청과 함께 복사해 둔다(AC2.3).
- 저장 계층은 capture 패키지 한 곳에만 두고, B 나 C 를 선택하면 그 계층만 교체한다.
