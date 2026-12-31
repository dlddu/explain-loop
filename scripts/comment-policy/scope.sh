#!/usr/bin/env bash
# DO NOT EDIT — reconciler control plane 의 as-is versionScript 사본이다.
# scripts/comment-policy/scope.sh 는 그 사본이며, 원본은 data/to-be-models.json 의
# tbm_explain-loop-comment-necessity.asIs.versionScript.code 다(손으로 고치지 말고 거기서 복사한다).
# 머리 5줄의 DO NOT EDIT 표식 때문에 이 파일은 ② 편집 불가 부류로 범위에서 빠진다.
# as-is = 판정 대상 주석의 지문. 주석이 추가·수정·삭제되거나, 어느 언어군에도 들지 않는 텍스트 파일이
# 생기고 사라질 때만 값이 변한다. 트리 해시를 쓰지 않으므로 주석과 무관한 코드 변경에는 반응하지 않는다.
# 범위는 포함 목록이 아니라 「레포 전체 − 제외」다 — 새 디렉터리는 등록 없이 자동으로 스캔된다.
# 표면은 셋이다: L 줄머리 주석(언어군 패턴 — 원장이 세는 표면, 첫 진단 줄이 이것만 센다),
# D Python docstring 본문(ast), E 코드 뒤에 오는 줄 끝·줄 중간 주석(Python은 tokenize, 나머지는 줄 스캐너).
# 세 표면 모두 줄 번호·식별자 이름을 담지 않는다 — 주석이 파일 안에서 옮겨 가거나 함수 이름이 바뀌어도 값은 그대로다.
# 런타임이 dataSource.repository(dlddu/explain-loop)@ref(main)를 체크아웃한 상태를 가정한다.
set -euo pipefail
export LC_ALL=C

# ── 제외 (템플릿 고정부) ── 세 부류만 제외한다.
#  ① 문서: 저장소 문서는 코드 사이의 주석이 아니라 별도 매체이고, 정책 디렉터리도 여기 있다.
#  ② 편집 불가: 벤더·의존성·빌드 산출물·락 파일, 그리고 생성 표식(DO NOT EDIT · @generated)이 머리에 있는 파일.
#  ③ 주석 문법이 없는 데이터·자산: 아래 NONE 언어군과 바이너리(grep -I).
FIXED_EXCLUDE='^docs/|\.md$|(^|/)(vendor|node_modules|dist|build|target|\.venv|venv|__pycache__|\.next|coverage)/|(^|/)(package-lock\.json|yarn\.lock|pnpm-lock\.yaml|go\.sum|uv\.lock|poetry\.lock|Cargo\.lock|Pipfile\.lock)$'
# ── 제외 (대상 레포 소유) ── docs/comment-policy/README.md 의 ```comment-scope-exclude 블록(한 줄에 ERE 하나).
# 레포 고유의 ①②③(예: codegen 출력 경로, 테스트 픽스처 데이터)은 모델이 아니라 이 블록에 적는다 —
# 정책 문서를 고치는 대상 레포 PR만으로 범위가 수렴하게 하기 위해서다. 블록이 없으면 고정부만 적용한다.
REPO_EXCLUDE=$(git show HEAD:docs/comment-policy/README.md 2>/dev/null \
  | awk '/^```comment-scope-exclude[[:space:]]*$/{f=1;next} f&&/^```/{f=0} f&&NF' | paste -sd'|' - || true)
EXCLUDE="$FIXED_EXCLUDE${REPO_EXCLUDE:+|$REPO_EXCLUDE}"
# 블록의 ERE가 깨졌으면 빈 범위로 조용히 뭉개지 않고 실패한다(감지 오류로 드러나게).
rc=0; printf '' | grep -E -- "$EXCLUDE" >/dev/null 2>&1 || rc=$?
[ "$rc" -ne 2 ] || { echo "invalid ERE in comment-scope-exclude block" >&2; exit 1; }

# ── 기계가 읽는 주석 ── 지문·판정 모두에서 제외. 앞부분은 도구 공통(고정부), 뒤는 레포 고유(슬롯).
DIRECTIVE=':#!|//go:|nolint|eslint-|@ts-|prettier-ignore|/// <reference|istanbul ignore|c8 ignore|# ?noqa|# ?type:|# ?pragma|# ?pylint:|# ?fmt:|shellcheck |# ?syntax=|yaml-language-server:|mock-exception:|검증 시나리오:|검증 대상:'

# ── 언어군 (템플릿 고정부) ── 파일명 ERE → 주석 줄 ERE. 한 파일은 위에서부터 처음 맞는 군 하나에 든다.
# 견본 접미사(.example 등)는 떼고 본 확장자로 가른다(secret.yaml.example → # 언어군).
SUF='(\.(example|sample|template|tmpl|tpl|dist|in|j2))?$'
C_FILES='\.(go|rs|java|kt|kts|scala|groovy|gradle|swift|c|h|cc|cpp|hpp|cs|m|js|jsx|mjs|cjs|ts|tsx|mts|cts|css|scss|less|proto|jsonc)'"$SUF"'|(^|/)(go\.mod|go\.work|tsconfig[^/]*\.json|jsconfig[^/]*\.json|\.devcontainer/[^/]*\.json)$'
C_PATTERN='^[[:space:]]*(//|/\*|\*([[:space:]]|$)|\{/\*)'
HASH_FILES='\.(py|pyi|rb|sh|bash|zsh|fish|pl|r|ya?ml|toml|tf|tfvars|hcl|cfg|conf|ini|properties|pro|mk|dockerfile|nix|awk|sed)'"$SUF"'|(^|/)(Makefile|GNUmakefile|Dockerfile[^/]*|Containerfile|Caddyfile|\.gitignore|\.dockerignore|\.gitattributes|\.helmignore|\.editorconfig|\.env[^/]*|CODEOWNERS|requirements[^/]*\.txt|Gemfile|Podfile|Rakefile|Brewfile|Fastfile|Appfile|Matchfile|Pluginfile)$'
HASH_PATTERN='^[[:space:]]*#'
DASH_FILES='\.(sql|lua|hs|elm|ada|adb)'"$SUF"
DASH_PATTERN='^[[:space:]]*--'
MIXED_FILES='\.(html?|vue|svelte|astro)'"$SUF"
MIXED_PATTERN='^[[:space:]]*(<!--|//|/\*|\*([[:space:]]|$)|\{/\*)'
MARKUP_FILES='\.(xml|svg|xhtml|plist|entitlements|xsd|xsl)'"$SUF"
MARKUP_PATTERN='^[[:space:]]*<!--'
NONE_FILES='\.(json|jsonl|ndjson|csv|tsv|txt|avsc|snap|golden|pem|crt|key|pub|patch|diff|log|lock|sum|mod|map|http)'"$SUF"'|(^|/)(LICENSE[^/]*|NOTICE|AUTHORS|\.nvmrc|\.node-version|\.python-version|\.tool-versions|\.gitkeep|py\.typed)$'

LIST=$(git ls-files | grep -vE "$EXCLUDE" | sort | xargs -r -d '\n' grep -Il '' 2>/dev/null | sort || true)
GENERATED=$(printf '%s\n' "$LIST" | sed '/^$/d' | while IFS= read -r f; do
  head -n5 -- "$f" | grep -qE 'DO NOT EDIT|@generated' && printf '%s\n' "$f"; done || true)
[ -n "$GENERATED" ] && LIST=$(comm -23 <(printf '%s\n' "$LIST") <(printf '%s\n' "$GENERATED"))

REST="$LIST"; OUT=""; TAGGED=""
scan() {  # $1 = 파일명 ERE, $2 = 주석 줄 ERE(비면 스캔 없이 소거만), $3 = D·E 표면 스캐너 태그(비면 L만)
  local take; take=$(printf '%s\n' "$REST" | grep -E "$1" || true)
  REST=$(printf '%s\n' "$REST" | grep -vE "$1" || true)
  [ -n "$2" ] && [ -n "$take" ] && OUT+=$(printf '%s\n' "$take" | xargs -r -d '\n' grep -EH -e "$2" || true)$'\n'
  [ -n "${3:-}" ] && [ -n "$take" ] && TAGGED+=$(printf '%s\n' "$take" | sed "s/^/$3\t/")$'\n'
  return 0
}
scan "$C_FILES" "$C_PATTERN" C
scan "$HASH_FILES" "$HASH_PATTERN" HASH
scan "$DASH_FILES" "$DASH_PATTERN" DASH
scan "$MIXED_FILES" "$MIXED_PATTERN"
scan "$MARKUP_FILES" "$MARKUP_PATTERN"
scan "$NONE_FILES" ""
# 확장자로 못 가른 텍스트 파일: shebang이 있으면 # 언어군, 없으면 미분류.
SHEBANG=$(printf '%s\n' "$REST" | sed '/^$/d' | while IFS= read -r f; do
  head -c2 -- "$f" | grep -q '^#!' && printf '%s\n' "$f"; done || true)
if [ -n "$SHEBANG" ]; then
  OUT+=$(printf '%s\n' "$SHEBANG" | xargs -r -d '\n' grep -EH -e "$HASH_PATTERN" || true)$'\n'
  TAGGED+=$(printf '%s\n' "$SHEBANG" | sed 's/^/SHEBANG\t/')$'\n'
  REST=$(comm -23 <(printf '%s\n' "$REST" | sed '/^$/d') <(printf '%s\n' "$SHEBANG"))
fi
# 미분류는 지문에 경로로 넣는다 — 범위가 레포 성장을 따라가지 못하면 조용히 새지 않고 감지가 돈다.
# 해소는 두 갈래: 데이터·자산이면 대상 레포의 comment-scope-exclude 블록에, 새 언어면 템플릿 언어군에.
UNCLASSIFIED=$(printf '%s\n' "$REST" | sed '/^$/d')

# ── D·E 표면 (템플릿 고정부) ── L이 줄머리 패턴이라 못 보는 주석. MIXED·MARKUP 언어군과 줄 끝 `#`이 주석이
# 아닌 HASH 파일(Dockerfile·.gitignore류·.env·ini/cfg)은 E를 보지 않는다. 기계가 읽는 주석은 여기서도 뺀다.
# 파싱에 실패한 파일은 `X:` 줄로 남아 unparsed로 세진다 — 조용히 표면에서 빠지지 않게 하기 위해서다.
DE_PY=$(cat <<'PY'
import ast, io, os, re, sys, tokenize
DIR = re.compile(os.environ["DIRECTIVE"].replace(":#!|", "", 1))
SUF = re.compile(r"\.(example|sample|template|tmpl|tpl|dist|in|j2)$")
HASH_E_EXT = {"sh", "bash", "zsh", "fish", "rb", "pl", "r", "yaml", "yml", "toml", "tf", "tfvars", "hcl", "mk", "nix", "awk"}
MAKE = re.compile(r"^(Makefile|GNUmakefile)$|\.mk$")
RUBY_DSL = re.compile(r"^(Gemfile|Podfile|Rakefile|Brewfile|Fastfile|Appfile|Matchfile|Pluginfile)$")
OPEN_OK = set(" \t=([{,:")
out = []

def emit(kind, path, text):
    t = re.sub(r"\s+", " ", text).strip()
    # D(docstring)는 지시자가 줄머리에 오는 줄만 뺀다 — `검증 시나리오:` 같은 docstring 선언은 기계가 읽고,
    # 문장 중간에 지시자 낱말이 나오는 사람의 문장은 그대로 센다.
    if t and not ((kind == "E" and DIR.search(t)) or (kind == "D" and DIR.match(t))):
        out.append(f"{kind}:{path}:{t}")

def rescue(path, comment, tail):
    # 지시자 줄 뒤에 붙은 사유(`# shellcheck disable=X # 이유`, `// eslint-disable-line r -- 이유`)는
    # L이 지시자와 함께 버리므로 E로 남긴다 — 사유는 기계가 읽지 않는 사람의 문장이다.
    if DIR.search(comment):
        m = re.search(tail, comment[1:])
        if m:
            emit("E", path, comment[1 + m.start():])

def py(path, src):
    try:
        tree = ast.parse(src)
    except (SyntaxError, ValueError):
        out.append(f"X:{path}:ast"); tree = None
    if tree is not None:
        for n in ast.walk(tree):
            if isinstance(n, (ast.Module, ast.ClassDef, ast.FunctionDef, ast.AsyncFunctionDef)):
                for line in (ast.get_docstring(n, clean=True) or "").splitlines():
                    emit("D", path, line)
    lines = src.splitlines()
    try:
        for tok in tokenize.generate_tokens(io.StringIO(src).readline):
            if tok.type == tokenize.COMMENT:
                r, c = tok.start
                if lines[r - 1][:c].strip():
                    emit("E", path, tok.string)
                else:
                    rescue(path, tok.string, r"\s#\s")
    except (tokenize.TokenError, IndentationError, SyntaxError):
        out.append(f"X:{path}:tokenize")

def marker_lang(path, src, marker, quotes, make=False):
    # `#`·`--` 계열 줄 스캐너. 줄머리 주석은 L 몫이라 건너뛰고, 코드 뒤 주석만 E로 낸다.
    for line in src.splitlines():
        s = line.lstrip()
        if s.startswith(marker):
            rescue(path, s, r"\s" + re.escape(marker) + r"\s")
            continue
        q = None; i = 0
        while i < len(line):
            ch = line[i]
            if q:
                if ch == "\\" and q == '"':
                    i += 2; continue
                if ch == q:
                    q = None
            elif ch in quotes and (i == 0 or line[i - 1] in OPEN_OK):
                q = ch
            elif line.startswith(marker, i) and (marker != "#" or line[i - 1] in " \t"):
                c = line[i:]
                if not (make and re.match(r"^##( |$)", c)):
                    emit("E", path, c)
                break
            i += 1

def slash_lang(path, src, line_comments):
    # C 언어군 줄 스캐너. 문자열(" ' `)과 블록 주석 상태를 줄을 넘어 따라간다. ' "는 줄 끝에서 닫는다.
    q = None; block = False
    for line in src.splitlines():
        s = line.lstrip()
        if q in ('"', "'"):
            q = None
        lead = not block and q is None and s.startswith(("//", "/*", "*", "{/*"))
        if lead and s.startswith("//"):
            rescue(path, s[1:], r"\s(--|//)\s")
        i = 0; code = False
        while i < len(line):
            ch = line[i]; nx = line[i + 1] if i + 1 < len(line) else ""
            if block:
                if ch == "*" and nx == "/":
                    block = False; i += 2; continue
                i += 1; continue
            if q:
                if ch == "\\":
                    i += 2; continue
                if ch == q:
                    q = None
                i += 1; continue
            if ch == "\\":
                i += 2; code = True; continue
            if line_comments and ch == "/" and nx == "/":
                if code and not lead:
                    emit("E", path, line[i:])
                break
            if ch == "/" and nx == "*":
                end = line.find("*/", i + 2)
                if code and not lead:
                    emit("E", path, line[i:] if end < 0 else line[i:end + 2])
                if end < 0:
                    block = True; break
                i = end + 2; continue
            if ch in "\"'`":
                q = ch
            if not ch.isspace() and ch != "{":
                code = True
            i += 1

for rec in sys.stdin.read().splitlines():
    if "\t" not in rec:
        continue
    tag, path = rec.split("\t", 1)
    try:
        src = open(path, encoding="utf-8").read()
    except (UnicodeDecodeError, OSError):
        out.append(f"X:{path}:read"); continue
    name = SUF.sub("", os.path.basename(path))
    ext = name.rsplit(".", 1)[1].lower() if "." in name else ""
    if tag == "C":
        n = len(out)
        slash_lang(path, src, ext != "css")
        if name in ("go.mod", "go.work"):
            # `// indirect`는 go mod tidy가 쓰고 읽는 표식이다(기계가 읽는 주석).
            out[n:] = [o for o in out[n:] if not o.endswith(":// indirect")]
    elif tag == "DASH":
        marker_lang(path, src, "--", "'\"")
    elif tag in ("HASH", "SHEBANG"):
        if ext in ("py", "pyi") or (tag == "SHEBANG" and "python" in src.split("\n", 1)[0]):
            py(path, src)
        elif tag == "SHEBANG" or ext in HASH_E_EXT or MAKE.search(name) or RUBY_DSL.search(name) or name.startswith("requirements"):
            marker_lang(path, src, "#", "'\"", make=bool(MAKE.search(name)))
print("\n".join(out))
PY
)
DE=$(printf '%s' "$TAGGED" | sed '/^$/d' | DIRECTIVE="$DIRECTIVE" python3 -c "$DE_PY" | sed '/^$/d' | sort)

HITS=$({ printf '%s' "$OUT" | sed '/^$/d' | grep -vE "$DIRECTIVE" || true; } \
  | sed 's/[[:space:]]\+/ /g' | sed 's/^ //; s/ $//' | sort)
UNCL_LINES=$(printf '%s\n' "$UNCLASSIFIED" | sed '/^$/d; s/^/unclassified:/')
echo "lines=$(printf '%s' "$HITS" | grep -c . || true) files=$(printf '%s' "$HITS" | cut -d: -f1 | sort -u | grep -c . || true) unclassified=$(printf '%s' "$UNCLASSIFIED" | grep -c . || true)"
surf() { local s; s=$(printf '%s\n' "$DE" | grep "^$1:" || true)
  printf '%s/%s' "$(printf '%s' "$s" | grep -c . || true)" "$(printf '%s' "$s" | cut -d: -f2 | sort -u | grep -c . || true)"; }
echo "docstring=$(surf D) eol=$(surf E) unparsed=$(printf '%s\n' "$DE" | grep -c '^X:' || true)"

# ── 게이트용 상세 출력 ───────────────────────────────────────────────
# 원장 게이트(ledger.md)가 행별 줄 수·지문·소속을 실측하려면 파일 단위로
# 쪼개진 주석 줄이 필요하다. 지문 계산은 위와 동일하게 두고 출력만 더한다.
printf '%s\n' "$HITS" | sed '/^$/d' | awk -F: '{print "L\t" $1 "\t" substr($0, length($1)+2)}'
printf '%s\n' "$DE" | sed '/^$/d' | awk -F: '{print $1 "\t" $2 "\t" substr($0, length($1)+length($2)+3)}'
printf '%s\n' "$UNCLASSIFIED" | sed '/^$/d' | awk '{print "U\t" $0 "\t"}'
{ printf '%s\n' "$HITS"; printf '%s\n' "$UNCL_LINES"; printf '%s\n' "$DE"; } | sed '/^$/d' | sort | sha256sum | cut -d' ' -f1
