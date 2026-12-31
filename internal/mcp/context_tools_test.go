package mcp

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"

	"github.com/dlddu/explain-loop/internal/capture"
)

// callContextTool invokes one capture tool and returns the raw result payload.
func callContextTool(t *testing.T, store *capture.Store, name string, args any) map[string]any {
	t.Helper()
	body, err := json.Marshal(map[string]any{
		"jsonrpc": "2.0",
		"id":      1,
		"method":  "tools/call",
		"params":  map[string]any{"name": name, "arguments": args},
	})
	if err != nil {
		t.Fatalf("marshal: %v", err)
	}
	rec := httptest.NewRecorder()
	NewHandler(nil, store).ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/mcp", strings.NewReader(string(body))))
	var out map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("response is not JSON: %v: %s", err, rec.Body.String())
	}
	if e, ok := out["error"]; ok {
		t.Fatalf("tools/call returned a protocol error: %v", e)
	}
	result, ok := out["result"].(map[string]any)
	if !ok {
		t.Fatalf("no result: %v", out)
	}
	return result
}

func newCaptureStore(t *testing.T) *capture.Store {
	t.Helper()
	store, err := capture.Open(filepath.Join(t.TempDir(), "data"))
	if err != nil {
		t.Fatalf("open capture store: %v", err)
	}
	return store
}

// 수집 도구 5개가 등록된다.
func TestContextToolsAreRegistered(t *testing.T) {
	h := NewHandler(nil, newCaptureStore(t))
	names := map[string]bool{}
	for _, tl := range h.tools {
		names[tl.Name] = true
	}
	for _, want := range []string{
		"capture_request",
		"get_request",
		"list_context_items",
		"add_background_knowledge",
		"get_learner_snapshot",
	} {
		if !names[want] {
			t.Fatalf("도구 %s 가 등록되지 않았다", want)
		}
	}
}

// AC2.1·AC2.2·AC2.5 — 요청이 저장되고 원문·출처·배경 지식이 그대로 나온다.
func TestCaptureRequestToolKeepsRawTextAndSources(t *testing.T) {
	store := newCaptureStore(t)
	raw := "음… OAuth에서 code 받고 나서 뭐하는 거임??  token이랑 뭐가 달라"

	result := callContextTool(t, store, "capture_request", map[string]any{
		"learner_id": "L1",
		"raw_text":   raw,
		"topic":      "OAuth 인가 코드와 토큰 교환",
		"context_items": []any{
			map[string]any{"kind": "conversation", "source": "대화 턴 3"},
			map[string]any{"kind": "user_statement", "background_knowledge": []string{"백엔드 개발자"}},
		},
	})
	text := toolText(t, result)
	if !strings.Contains(text, raw) {
		t.Fatalf("도구 결과에 원문이 없다: %s", text)
	}
	if !strings.Contains(text, "request_id") {
		t.Fatalf("도구 결과에 request_id 가 없다: %s", text)
	}

	var saved map[string]any
	if err := json.Unmarshal([]byte(text), &saved); err != nil {
		t.Fatalf("결과가 JSON 이 아님: %v", err)
	}
	req, ok := saved["request"].(map[string]any)
	if !ok {
		t.Fatalf("request 가 없다: %s", text)
	}
	id, _ := req["request_id"].(string)
	if id == "" {
		t.Fatalf("request_id 가 비었다: %s", text)
	}
	if req["raw_text"] != raw {
		t.Fatalf("raw_text 가 그대로 보존되지 않음: %v", req["raw_text"])
	}

	items := toolText(t, callContextTool(t, store, "list_context_items", map[string]any{"request_id": id}))
	if !strings.Contains(items, "unknown") {
		t.Fatalf("출처를 모르는 항목이 unknown 으로 남지 않았다: %s", items)
	}
	if !strings.Contains(items, "대화 턴 3") {
		t.Fatalf("대화 항목의 출처가 없다: %s", items)
	}

	got := toolText(t, callContextTool(t, store, "get_request", map[string]any{"request_id": id}))
	if !strings.Contains(got, raw) {
		t.Fatalf("get_request 결과에 원문이 없다: %s", got)
	}

	// 다음 요청의 스냅샷에 방금 밝힌 배경 지식이 들어간다(AC2.5).
	next := toolText(t, callContextTool(t, store, "capture_request", map[string]any{
		"learner_id": "L1",
		"raw_text":   "그럼 인증서는?",
		"topic":      "인증서",
	}))
	if !strings.Contains(next, "백엔드 개발자") {
		t.Fatalf("다음 요청의 스냅샷에 배경 지식이 없다: %s", next)
	}
	if !strings.Contains(next, id) {
		t.Fatalf("배경 지식의 출처가 이전 요청 id 가 아니다: %s", next)
	}
}

// AC2.3 — 프로필이 바뀌어도 저장된 요청의 스냅샷은 그대로다.
func TestLearnerSnapshotToolKeepsRequestSnapshot(t *testing.T) {
	store := newCaptureStore(t)
	if res := toolText(t, callContextTool(t, store, "add_background_knowledge", map[string]any{
		"learner_id": "L1",
		"text":       "HTTP 기본",
	})); !strings.Contains(res, "HTTP 기본") {
		t.Fatalf("프로필에 배경 지식이 없다: %s", res)
	}
	saved := toolText(t, callContextTool(t, store, "capture_request", map[string]any{
		"learner_id": "L1",
		"raw_text":   "JWT 구조 알려줘",
		"topic":      "JWT 구조",
	}))
	if !strings.Contains(saved, "HTTP 기본") {
		t.Fatalf("요청 스냅샷에 이전 배경 지식이 없다: %s", saved)
	}
	if res := toolText(t, callContextTool(t, store, "add_background_knowledge", map[string]any{
		"learner_id": "L1",
		"text":       "JWT 구조",
	})); !strings.Contains(res, "JWT 구조") {
		t.Fatalf("프로필 갱신에 실패했다: %s", res)
	}
	items := toolText(t, callContextTool(t, store, "get_learner_snapshot", map[string]any{"learner_id": "L1"}))
	if !strings.Contains(items, "JWT 구조") {
		t.Fatalf("스냅샷 조회에 새 배경 지식이 없다: %s", items)
	}
}
