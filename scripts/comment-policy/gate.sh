#!/usr/bin/env bash
# 주석 판정 원장 게이트 — docs/comment-policy/ledger.md 의 불변식을 강제하고 집계를 출력한다.
#
# 강제하는 것(고정부 「원장 형식」):
#   1) 파일 소속 유일·전수  2) 행의 줄 수·지문 일치  3) 판정 칸 표기 유효
#   4) 표·「읽는 법」 밖 산문 없음
# 미판정(`—`)은 실패로 보지 않는다 — 다음 판정 슬라이스가 그 행을 가져간다.
set -euo pipefail
ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
exec python3 - "$ROOT" <<'PY'
import subprocess, sys, hashlib, os, re
root = sys.argv[1]
ledger = os.path.join(root, 'docs/comment-policy/ledger.md')
scope = os.path.join(root, 'scripts/comment-policy/scope.sh')
r = subprocess.run(['bash', scope], cwd=root, capture_output=True, text=True)
if r.returncode != 0:
    print('scope 실행 실패:', r.stderr.strip()); sys.exit(2)
S = {'L': {}, 'D': {}, 'E': {}}
U = []
for line in r.stdout.split('\n'):
    p = line.split('\t')
    if len(p) != 3: continue
    k, path, body = p
    if k == 'U': U.append(path); continue
    if k in S: S[k].setdefault(path, []).append(path + ':' + body)
errs = []
tables = {}
cur = None
for raw in open(ledger, encoding='utf-8').read().split('\n'):
    s = raw.strip()
    if s.startswith('#'):
        cur = s; continue
    if s.startswith('|'):
        cells = [c.strip() for c in s.strip('|').split('|')]
        if set(''.join(cells)) <= set('-: '): continue
        tables.setdefault(cur, []).append(cells); continue
    if s and cur and not cur.startswith('## 읽는 법'):
        errs.append('표·「읽는 법」 밖 산문: %s' % s[:60])
def surface_of(h):
    for k in ('L', 'D', 'E'):
        if h and h.startswith('## %s 표면' % k): return k
    return None
rows = {}
for h, tbl in tables.items():
    surf = surface_of(h)
    if surf is None: continue
    if not tbl: errs.append('%s 표에 헤더가 없다' % surf); continue
    if tbl[0][:6] != ['판정일', '범위(파일)', '주석 줄 수', '지문', '판정', '결과']:
        errs.append('%s 표 열이 고정부와 다르다: %s' % (surf, tbl[0])); continue
    for cells in tbl[1:]:
        if len(cells) != 6: errs.append('%s 행 열 수 %d' % (surf, len(cells))); continue
        files = [f.strip().strip('`') for f in cells[1].split(',') if f.strip()]
        cnt = cells[2].strip().strip('`'); fpv = cells[3].strip().strip('`'); verdict = cells[4].strip()
        if verdict not in ('완료', '—'): errs.append('판정 표기 무효: %r' % verdict)
        if not re.fullmatch(r'sha256:[0-9a-f]{64}', fpv): errs.append('지문 형식 무효: %r' % fpv)
        if not re.fullmatch(r'\d+', cnt): errs.append('줄 수 형식 무효: %r' % cnt)
        if not files: errs.append('범위가 비었다')
        rows.setdefault(surf, []).append((files, int(cnt) if cnt.isdigit() else -1, fpv, verdict))
for surf in ('L', 'D', 'E'):
    seen = {}
    for files, cnt, fpv, verdict in rows.get(surf, []):
        ls = []; n = 0
        for f in files:
            if f in seen: errs.append('파일 %s 가 여러 행에 속한다' % f)
            seen[f] = 1
            ls += S[surf].get(f, []); n += len(S[surf].get(f, []))
        if n != cnt: errs.append('%s 행 줄 수 불일치: 표 %d 실측 %d (%s)' % (surf, cnt, n, files[0]))
        h = 'sha256:' + hashlib.sha256(('\n'.join(sorted(ls))).encode()).hexdigest()
        if h != fpv: errs.append('%s 행 지문 불일치: %s' % (surf, files[0]))
    for f in S[surf]:
        if f not in seen: errs.append('%s 표면에 없는 파일: %s' % (surf, f))
print('=== 주석 판정 원장 게이트 ===')
for surf in ('L', 'D', 'E'):
    rs = rows.get(surf, [])
    done = sum(1 for x in rs if x[3] == '완료')
    print('%s 표면: 행 %d (완료 %d · — %d) · 주석 줄 %d' % (surf, len(rs), done, len(rs) - done, sum(x[1] for x in rs)))
print('실측 파일: L=%d D=%d E=%d · 미분류 %d' % (len(S['L']), len(S['D']), len(S['E']), len(U)))
if U: errs.append('미분류 파일이 있다(언어군 없음): %s' % U)
if errs:
    print('--- 위반 ---')
    for e in errs: print(' *', e)
    sys.exit(1)
print('불변식 OK: 파일 소속 유일·전수 / 줄 수·지문 일치 / 판정 표기 유효 / 산문 없음')
PY
