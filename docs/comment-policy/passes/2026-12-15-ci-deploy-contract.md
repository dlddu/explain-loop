# 판정 패스 — 2026-12-15 · CI·배포 계약(워크플로·deploy 매니페스트)

task `rct_20261127-0001` · model `tbm_explain-loop-comment-necessity` · 슬러그 `ci-deploy-contract`

## 이 패스가 판정한 범위

| 범위(파일) | 판정 전 줄 수 | 판정 후 줄 수 | 유지 | 제거 |
|---|---|---|---|---|
| `.github/workflows/image.yml` · `.github/workflows/pr.yml` · `.github/workflows/test.yml` | 91 | 68 | 68 | 23 |
| `deploy/base/deployment.yaml` · `deploy/base/kustomization.yaml` · `deploy/overlays/e2e/kustomization.yaml` · `deploy/overlays/prod/kustomization.yaml` · `deploy/overlays/prod/pvc.yaml` | 40 | 34 | 34 | 6 |

미판정으로 남긴 범위(`Dockerfile`·`main.go`·`internal/`)와 사유는 [ledger.md](../ledger.md) 와 PR 본문에 적었다.

## 제거 목록

### `.github/workflows/image.yml` (11줄)

- 「# 이미지 발행(ghcr) → 운영 매니페스트 pin(`deploy` 브랜치로 발행).」 — 코드 재진술(워크플로 이름과 `tags:` 줄이 이미 말한다)
- 바로 뒤 빈 구분선 「#」 — 장식·구분선
- 「#   ghcr.io/dlddu/explain-loop:<sha>  (Dockerfile)」 — 코드 재진술(`tags:` 줄이 말한다)
- 앞뒤 빈 구분선 「#」 ×2 — 장식·구분선
- 「# TODO(k3s-app-bootstrap): 이미지에 들어가지 않는 앱 고유 경로(테스트·스크립트 디렉터리, …」 + 다음 줄 — 작업 흔적(누가·무엇을)
- 「# 이 job 만 `deploy` 브랜치에 push 한다. 워크플로 기본값은 contents: read 유지.」 — 코드 재진술(`permissions:` 블록이 말한다)
- 「# main 의 HEAD 가 아니라 방금 빌드한 커밋 그대로를 deploy 의 부모로 삼는다.」 — 코드 재진술(`ref: ${{ github.sha }}` 가 말한다)
- 「# 첫 항목이 Deployment 이미지다. 나머지는 참조하는 매니페스트가 생기면 고정된다.」 — 코드 재진술(`images=(...)` 배열이 말한다)
- 「# ── deploy 브랜치로 발행 ──」 — 장식·구분선

### `.github/workflows/pr.yml` (7줄)

- 「#   image -> image.yml  PR head SHA 로 이미지 발행 (pin 은 main push 에서만)」 / 「#   test  -> test.yml …」 — 코드 재진술(`uses:`·`needs:` 가 말한다)
- 위 두 줄 뒤 빈 구분선 「#」 — 장식·구분선
- 「# PR 에 새 push 가 오면 이전 실행을 취소한다.」 — 코드 재진술(`concurrency.cancel-in-progress` 가 말한다)
- 「# 체크 추가: job 을 만들고(또는 workflow_call 파일을 불러) `pr-gate.needs` 에 넣는다.」 — 작업 흔적(누가·무엇을)
- 「# 브랜치 보호의 required status check 로 거는 **유일한** 이름이다.」 — 코드 재진술(job 이름 `pr-gate` 가 말한다)
- 바로 뒤 빈 구분선 「#」 — 장식·구분선

### `.github/workflows/test.yml` (5줄)

- 「# ── unit ──」 / 「# ── kind e2e ──」 — 장식·구분선
- 「# 발행된 이미지로 deploy/overlays/e2e 를 올리고 기동·헬스체크까지 본다(스모크).」 — 코드 재진술(job 의 step 이 말한다)
- 「# 기능 e2e 는 아래 TODO 자리에 붙인다.」 — 작업 흔적
- 「# TODO: PRD 기능이 붙으면 테스트 문서(T1–T4) 시나리오를 여기 e2e 로 옮긴다.」 — 작업 흔적

### `deploy/base/kustomization.yaml` (1줄)

- 빈 구분선 「#」 — 장식·구분선

### `deploy/overlays/e2e/kustomization.yaml` (3줄)

- 빈 구분선 「#」 — 장식·구분선
- 「# 로컬에서 돌릴 때: 같은 방식으로 images 를 덧붙이거나」 — 코드 재진술(CI 가 덧붙인다는 사실이 이미 위에 있다)
- 「#   kubectl kustomize deploy/overlays/e2e | sed 's#:bootstrap#:<sha>#' | kubectl apply -f -」 — 코드 재진술(retag 은 CI 가 이미 덧붙인다)

### `deploy/overlays/prod/pvc.yaml` (2줄)

- 빈 구분선 「#」 ×2 — 장식·구분선

## 유지 목록

### `.github/workflows/image.yml`

- 「이미지는 **커밋 SHA 태그 하나로만** 발행한다… imagePullPolicy 기본값(IfNotPresent)이 그대로 옳다」 — rolling 태그를 늘리면 운영이 도는 커밋의 단일 출처(deploy 끝 커밋의 Source-Commit 트레일러)가 사라지고 imagePullPolicy 기본값도 틀린다.
- 「트리거: … workflow_dispatch … 호출된 워크플로도 호출자의 github 컨텍스트를 보므로」 — main push 만 단독 실행하고 PR 은 pr.yml 이 workflow_call 로 부르며, 호출된 워크플로는 호출자의 컨텍스트를 상속하므로 event/ref 조건이 PR 과 main 에서 같게 동작한다.
- 「PR 쪽(workflow_call)에는 필터가 없다 — 모든 PR 이 head SHA 이미지를 발행하고 그것으로 테스트한다」 — PR 은 필터 없이 head SHA 이미지만 발행해야 e2e 가 검증한 바이트와 배포되는 바이트가 일치한다.
- 「경로 필터는 main push 에만 건다… `**` 의 dotfile 매칭에 기대지 않는다」 — 경로 필터가 없으면 문서 머지마다 새 SHA 태그 → deploy pin → 파드 재시작이 일어나고, `**` 는 dotfile 을 걸지 않으므로 이 파일과 .dockerignore 를 명시적으로 다시 넣어야 한다.
- 「호출될 때는 pr.yml 의 동시성 그룹 안에서 돈다… 접두사를 달리한다」 — 호출된 워크플로는 호출자의 동시성 그룹 안에서 돌기 때문에 같은 그룹 이름을 쓰면 서로를 취소한다.
- 「PR 에서는 기본 체크아웃이 refs/pull/N/merge(임시 머지 커밋)라 … 태그가 가리키는 커밋을 그대로 빌드한다」 — PR 의 기본 체크아웃은 임시 머지 커밋이라 이미지 내용이 태그와 어긋나고 e2e 는 태그로 pull 하므로 태그의 커밋을 그대로 빌드해야 한다.
- 「PR 은 이미지를 <head sha> 로 올려두기만 하고(e2e가 그 태그를 쓴다) 운영 매니페스트는 건드리지 않는다」 — PR 경로의 이미지가 e2e 가 pull 하는 태그와 같아야 테스트한 바이트와 배포되는 바이트가 일치한다.
- 「matrix 의 모든 leg 를 기다린다: 모든 이미지가 존재해야 어느 하나라도 고정한다」 — matrix leg 를 순차로 돌리면 일부 이미지만 존재한 상태에서 pin 이 돌아 배포 브랜치가 어긋난다.
- 「전체 히스토리는 아래 「더 새 커밋이 이미 발행됐는가」 조상 판정에 쓴다」 — `fetch-depth: 0` 이 없으면 deploy 끝 커밋의 조상 판정을 못 해 늦게 끝난 옛 실행이 새 배포를 덮는다.
- 「sed 가 조용히 빗나가지 않았는지… 「고정되지 않은 참조 0개」를 본다」 — sed 가 한 줄만 빗나가면 배포 pin 이 조용히 낡아 운영이 옛 이미지를 돌게 되므로 남은 참조 0개를 확인한다.
- 「파일을 나열하지 않고 deploy/ 전체에서 참조를 찾는다… `app:` 이 `app-worker:` 를 잡지 않는다」 — 이미지 참조는 deploy/ 전체에서 찾아야 새 매니페스트가 빠지지 않고, 콜론 뒤 태그만 매칭해야 접두어가 겹치는 이미지를 잘못 건드리지 않는다.
- 「main 은 ruleset(required status check `pr-gate`)으로 보호되어 … Flux 는 deploy 를 추적한다」 — main 은 ruleset 으로 보호되어 봇이 커밋할 수 없고 Flux 는 deploy 만 추적하므로 고정 커밋 하나를 deploy 에 force-push 하는 경로가 유일하다.
- 「기본 GITHUB_TOKEN 의 push 는 새 워크플로를 트리거하지 않고 … 재귀가 없다」 — deploy 푸시가 워크플로를 다시 띄우면 pin 이 재귀한다.
- 「늦게 끝난 옛 실행이 더 새 배포를 덮지 않게 한다… 후손이면 이미 앞서 있으니 건너뛴다」 — 늦게 끝난 실행이 더 새 배포를 덮지 않게 하려면 deploy 끝 커밋의 Source-Commit 트레일러가 이 SHA 의 후손인지 판정해야 한다.
- 「lease 로 「읽은 뒤 누가 먼저 밀었으면」 실패시킨다(old 가 비면 = 브랜치가 없어야 함 …)」 — force-with-lease 로 읽은 뒤 먼저 밀린 사람이 있으면 실패시켜 deploy 브랜치를 조용히 덮어쓰지 않는다.
- 「(롤백은 main 에 revert PR 을 올리는 것 — 그 머지가 새 SHA 로 다시 여기를 탄다.)」 — deploy 커밋을 되돌리는 유일한 경로가 main 에 revert PR 을 올리는 것이고 그 머지가 새 SHA 로 pin 을 다시 만든다.
- 「단일 플랫폼(arm64) 이미지를 그대로 발행한다… manifest list 가 붙어 `kind load docker-image` 와 노드 pull 경로가 갈린다」 — provenance 를 켜면 manifest list 가 붙어 kind load 와 노드 pull 경로가 갈라 e2e 가 실패한다.
- 「순서가 의미를 갖는다: 마지막으로 매칭된 패턴이 이긴다」 — paths 는 마지막으로 매칭된 패턴이 이기므로 `!` 제외 규칙 뒤에 재포함 규칙을 두어야 이 워크플로 파일이 다시 포함된다.

### `.github/workflows/pr.yml`

- 「PR 체크의 단일 진입점. 브랜치 보호(main ruleset)는 체크 하나만 요구한다: `pr-gate`」 — 브랜치 보호 ruleset 이 요구하는 체크 이름은 `pr-gate` 하나이므로 이름을 달리하면 PR 이 통과할 수 없다.
- 「순서가 image → test 인 이유: kind e2e 가 레지스트리에 올라간 *바로 그 이미지*를 pull 해 … 같은 바이트다」 — e2e 가 pull 하는 것이 방금 발행한 바로 그 이미지여야 테스트한 바이트와 배포되는 바이트가 같다.
- 「PR 에서만 돈다. main push 에서는 테스트를 다시 돌리지 않는다 … 발행 + pin 만 한다」 — main push 에서 테스트를 다시 돌리면 이미 pr-gate 를 통과한 커밋을 두 번 검증해 pin 이 늦어진다.
- 「브랜치 보호 설정은 건드리지 않는다」 — required check 목록은 저장소 밖 ruleset 설정이라 여기서 고칠 수 없고, 워크플로만 고쳐서는 통과가 되지 않는다.
- 「GitHub 는 실행 전에 호출되는 워크플로의 *모든* job 권한을 검증한다… 호출하는 쪽 상한도 그만큼 열어야 한다」 — 호출한 쪽(PR)의 권한 상한이 호출되는 워크플로의 모든 job 권한을 검사하므로 pin job 의 contents: write 때문에 호출하는 쪽도 열어야 한다.
- 「`if: always()` 는 빼면 안 된다: … skipped 인 required check 를 통과로 친다」 — 선행 job 이 실패하면 skipped 인 required check 를 GitHub 가 통과로 친다; 그래서 always + needs 결과 검사 조합이 게이트를 닫는다.
- 「그래서 항상 돌리고, needs 결과가 전부 success 가 아니면(failure·cancelled·skipped) 실패한다」 — 호출되는 워크플로의 success 는 그 안의 모든 job 이 성공해야 성립하므로 job 을 더 쪼개도 pr.yml 을 고칠 필요가 없다.

### `.github/workflows/test.yml`

- 「pr.yml 에서만 호출된다(단독 트리거 없음). 트리거와 단일 필수 체크(`pr-gate`)는 pr.yml 에 있다」 — 단독 트리거가 없어서 체크 이름은 pr.yml 이 결정한다.
- 「`sha` 는 PR head SHA 다 … 여기서 다시 빌드하지 않는다」 — 테스트와 배포가 같은 바이트여야 하므로 PR head SHA 태그의 발행된 이미지를 pull 하고 여기서 다시 빌드하지 않는다.
- 「job 을 더 쪼개면 pr.yml 은 고칠 필요가 없다 — 이 파일의 job 이 모두 성공해야 `test` 가 success 가 된다」 — 호출되는 워크플로의 success 는 그 안의 모든 job 이 성공해야 성립한다.
- 「노드가 ghcr 에서 직접 pull 하지 않는다: 러너가 받아서 `kind load` 한다 … 비공개 패키지도 같은 경로로 동작한다」 — 노드에 레지스트리 인증을 주지 않으려면 러너가 pull 한 이미지를 kind load 로 넘겨야 한다.
- 「이름은 그대로 두고 태그만 PR head SHA 로 바꾼다(overlay 파일 끝에 덧붙임 — 러너의 일회성 체크아웃이라 커밋되지 않는다)」 — e2e overlay 는 PR head SHA 로 retag 되지만 러너 체크아웃은 일회성이므로 덧붙임이 커밋되지 않는다.

### `deploy/base/deployment.yaml`

- 「/data 의 파일 저장소 … RollingUpdate 면 교체 중 옛 파드와 새 파드가 같은 파일을 동시에 쓴다」 — 파일 저장소는 쓰기 프로세스가 하나여야 하므로 `strategy: Recreate` 가 필요하다.
- 「이미지가 distroless:nonroot(uid 65532)로 돈다」 — 이미지가 uid 65532 로 뜨기 때문에 kubelet 이 숫자 UID 를 요구하는 `runAsNonRoot` 를 만족한다.
- 「태그의 단일 출처. main push 마다 CI 의 `pin` job 이 … `bootstrap` 포함)은 운영과 무관하다 … imagePullPolicy 는 기본값(IfNotPresent)이 옳다」 — 이미지 태그의 단일 출처는 CI pin job 이 고치는 자리이며 태그가 불변이라 IfNotPresent 가 옳다.
- 「emptyDir 는 seam 이다: overlays/prod 가 PVC 로 바꾸고, e2e 는 그대로 둔다」 — 볼륨을 base 에서 고정하면 e2e 가 PVC 를 요구하게 된다.
- 「인덱스 0 을 overlays/prod 의 patch 가 잡고 있으니 볼륨 순서를 바꾸면 함께 고칠 것」 — prod patch 가 볼륨 인덱스 0 을 잡으므로 base 의 볼륨 순서를 바꾸면 prod patch 를 같이 고쳐야 한다.

### `deploy/base/kustomization.yaml`

- 「운영 base. 환경 중립 기본값만 둔다 … PR 프리뷰는 두지 않는다」 — 이 base 를 소비하는 곳이 운영 overlays/prod(Flux 가 deploy 브랜치에서 적용)와 e2e overlays/e2e(CI) 둘뿐이라 base 를 건드리면 두 경로가 함께 바뀐다.
- 「`images:` 변환을 여기(와 어떤 overlay 에도) 두지 않는다 … 같은 이미지에 대한 변환이 두 곳에 있으면 서로 겹친다」 — 태그의 단일 출처는 deployment.yaml 의 image 줄이고 CI pin 이 쓰는 자리라 `images:` 변환을 overlay 에 두면 pin 과 겹친다.

### `deploy/overlays/e2e/kustomization.yaml`

- 「kind e2e overlay. CI … pull → `kind load` … PR head SHA 로 retag 하고 적용한다 … 운영에 배포될 바로 그 이미지를 테스트한다」 — e2e 는 PR head SHA 로 retag 된 이미지를 그대로 테스트하므로 운영에 배포될 바이트와 테스트한 바이트가 일치한다.
- 「kind 노드에 load 된 이미지를 쓰게 한다. 레지스트리 인증을 노드에 주지 않기 위해서다」 — 노드가 직접 pull 하면 레지스트리 인증을 노드에 줘야 한다.
- 「(CI 가 여기에 images: 를 덧붙인다 — 이 줄 아래에 다른 키를 두지 말 것)」 — CI 가 이 파일 끝에 `images:` 를 덧붙이므로 그 아래에 다른 키를 두면 덧붙인 키를 덮어써 retag 이 사라진다.

### `deploy/overlays/prod/kustomization.yaml`

- 「운영 overlay. Flux(flux-cd-apps/cluster/explain-loop.yaml 의 explain-loop-app)가 `deploy` … Namespace 객체는 flux-cd-apps 쪽이 소유하므로 여기엔 없다」 — Namespace 객체는 flux-cd-apps 가 소유하므로 이 overlay 에 두면 두 소유자가 같은 리소스를 붙잡는다.
- 「운영 전용 차이만 둔다 — 이미지 pull secret·Sablier 처럼 … flux-cd-apps 의 patches 에 있다」 — 운영 전용 차이는 Flux 쪽 patches 에 있으므로 여기 두면 이중 관리가 된다.
- 「base 의 emptyDir seam 을 운영 PVC 로 바꾼다」 — prod overlay 가 base 의 emptyDir seam 을 운영 PVC 로 바꾸므로 base 볼륨 인덱스나 이름이 바뀌면 이 patch 가 깨진다.

### `deploy/overlays/prod/pvc.yaml`

- 「클러스터에는 기본 StorageClass 가 없다(k3s --disable=local-storage). efs 가 유일한 클래스다」 — 클러스터에 기본 StorageClass 가 없어 efs 가 유일한 선택지라 `storageClassName` 을 바꾸면 PVC 가 Pending 이 된다.
- 「주의: efs 클래스는 액세스 포인트를 PVC *이름*만으로 재사용한다(네임스페이스 무관)」 — 이름이 바뀌면 기존 데이터가 아니라 새 볼륨이 붙는다.
- 「EFS 는 attach 단계가 없어 RWO 가 실질적 배타성을 주지 못하고 … RWX 로 둔다」 — Sablier 0→1 스케일 시 다른 노드에서 다시 붙어야 하므로 RWX 가 필요하다.
- 「이 이름이 곧 데이터 위치다 … 한쪽을 지우면 양쪽이 지워진다」 — 같은 이름의 PVC 를 다른 앱이 쓰면 디렉터리를 공유하고 한쪽을 지우면 양쪽 데이터가 지워진다.
- 「prune 비활성: Flux 가 경로 변경·Kustomization 정리 같은 실수로 이 PVC 를 지우지 않게 … 정말 지우려면 이 주석을 빼고 머지한 뒤 직접 삭제한다」 — PVC 를 지울 때 prune 비활성화를 유지해야 하므로 직접 지워야 한다.
