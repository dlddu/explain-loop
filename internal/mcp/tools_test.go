package mcp

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/dlddu/explain-loop/internal/registry"
)

// callTool invokes one tool and returns the raw result payload.
func callTool(t *testing.T, reg *registry.Registry, name string, args any) map[string]any {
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
	NewHandler(reg, nil).ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/mcp", strings.NewReader(string(body))))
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

// toolText returns the text payload of a tool result.
func toolText(t *testing.T, result map[string]any) string {
	t.Helper()
	content, ok := result["content"].([]any)
	if !ok || len(content) == 0 {
		t.Fatalf("no content: %v", result)
	}
	first, ok := content[0].(map[string]any)
	if !ok {
		t.Fatalf("bad content: %v", content)
	}
	text, _ := first["text"].(string)
	return text
}

// tools/list 는 등록된 도구를 모두 알려 준다.
func TestToolsListHasPatternTools(t *testing.T) {
	reg, err := registry.Open(t.TempDir())
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	rec := httptest.NewRecorder()
	body := `{"jsonrpc":"2.0","id":"a","method":"tools/list"}`
	NewHandler(reg, nil).ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/mcp", strings.NewReader(body)))

	var out map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("response is not JSON: %v", err)
	}
	tools, ok := out["result"].(map[string]any)["tools"].([]any)
	if !ok {
		t.Fatalf("no tools: %v", out)
	}
	want := map[string]bool{
		"register_pattern":        false,
		"list_patterns":           false,
		"list_pattern_candidates": false,
		"get_pattern":             false,
		"update_pattern":          false,
		"deprecate_pattern":       false,
		"reactivate_pattern":      false,
		"delete_pattern":          false,
	}
	for _, raw := range tools {
		tl, ok := raw.(map[string]any)
		if !ok {
			t.Fatalf("bad tool: %v", raw)
		}
		name, _ := tl["name"].(string)
		if _, ok := want[name]; ok {
			want[name] = true
		}
		if _, ok := tl["inputSchema"]; !ok {
			t.Errorf("%s has no inputSchema", name)
		}
	}
	for name, found := range want {
		if !found {
			t.Errorf("tool %s missing from tools/list", name)
		}
	}
}

// AC1.1 — register_pattern 은 새 패턴을 후보 목록에 즉시 넣는다.
func TestRegisterPatternTool(t *testing.T) {
	reg, err := registry.Open(t.TempDir())
	if err != nil {
		t.Fatalf("Open: %v", err)
	}

	result := callTool(t, reg, "register_pattern", map[string]any{
		"id": "socratic-questioning", "name": "소크라테스식 질문",
		"layer": "development", "summary": "질문으로 스스로 답에 이르게 한다",
		"use_when":     "직접 생각해 보며 이해하고 싶을 때",
		"how_to_apply": "답을 알려 주지 말고 답을 유도하는 질문만 한다",
	})
	if result["isError"] == true {
		t.Fatalf("register failed: %s", toolText(t, result))
	}

	candidates := callTool(t, reg, "list_pattern_candidates", map[string]any{})
	if candidates["isError"] == true {
		t.Fatalf("candidates failed: %s", toolText(t, candidates))
	}
	var payload struct {
		Candidates []registry.Pattern `json:"candidates"`
	}
	if err := json.Unmarshal([]byte(toolText(t, candidates)), &payload); err != nil {
		t.Fatalf("candidates payload: %v", err)
	}
	found := false
	for _, p := range payload.Candidates {
		if p.ID == "socratic-questioning" {
			found = true
		}
	}
	if !found {
		t.Error("registered pattern missing from candidates")
	}
}

// AC1.2 — 잘못된 정의는 사유와 함께 거부된다.
func TestRegisterPatternToolRejects(t *testing.T) {
	reg, err := registry.Open(t.TempDir())
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	result := callTool(t, reg, "register_pattern", map[string]any{
		"id": "bad", "name": "이름", "layer": "format",
		"summary": "요약", "use_when": "상황", "how_to_apply": "절차",
	})
	if result["isError"] != true {
		t.Fatalf("invalid pattern accepted: %s", toolText(t, result))
	}
	if !strings.Contains(toolText(t, result), "정의되지 않은 layer") {
		t.Errorf("reason = %q, want it to name the violated rule", toolText(t, result))
	}
}

// AC1.4 — 물리 삭제는 항상 거부된다.
func TestDeletePatternToolRefuses(t *testing.T) {
	reg, err := registry.Open(t.TempDir())
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	result := callTool(t, reg, "delete_pattern", map[string]any{"id": "erd"})
	if result["isError"] != true {
		t.Fatal("delete accepted, want refusal")
	}
	if !strings.Contains(toolText(t, result), "물리 삭제할 수 없다") {
		t.Errorf("reason = %q, want the refusal reason", toolText(t, result))
	}
	if _, err := reg.Get("erd", 0); err != nil {
		t.Errorf("pattern was removed: %v", err)
	}
}

// AC1.3 — update_pattern 은 version 을 올리고 과거 버전을 남긴다.
func TestUpdatePatternToolKeepsVersion(t *testing.T) {
	reg, err := registry.Open(t.TempDir())
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	before, err := reg.Get("analogy", 0)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}

	result := callTool(t, reg, "update_pattern", map[string]any{
		"id": "analogy", "how_to_apply": "다른 적용 절차",
	})
	if result["isError"] == true {
		t.Fatalf("update failed: %s", toolText(t, result))
	}
	after, err := reg.Get("analogy", 0)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}
	if after.Version != before.Version+1 {
		t.Errorf("version = %d, want %d", after.Version, before.Version+1)
	}
	old, err := reg.Get("analogy", before.Version)
	if err != nil {
		t.Fatalf("Get v%d: %v", before.Version, err)
	}
	if old.HowToApply != before.HowToApply {
		t.Errorf("v%d how_to_apply = %q, want %q", before.Version, old.HowToApply, before.HowToApply)
	}
}

// AC1.5 — list_patterns 는 레이어·상태·키워드로 거른다.
func TestListPatternsToolFilters(t *testing.T) {
	reg, err := registry.Open(t.TempDir())
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	result := callTool(t, reg, "list_patterns", map[string]any{"layer": "representation"})
	if result["isError"] == true {
		t.Fatalf("list failed: %s", toolText(t, result))
	}
	var payload struct {
		Patterns []registry.Pattern `json:"patterns"`
	}
	if err := json.Unmarshal([]byte(toolText(t, result)), &payload); err != nil {
		t.Fatalf("list payload: %v", err)
	}
	if len(payload.Patterns) != 4 {
		t.Errorf("representation patterns = %d, want 4", len(payload.Patterns))
	}
}

// AC1.5 — 점수 기록이 없으면 "데이터 없음" 으로 보인다(0 으로 속이지 않는다).
func TestListPatternsToolReportsNoPerformanceData(t *testing.T) {
	reg, err := registry.Open(t.TempDir())
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	result := callTool(t, reg, "list_patterns", map[string]any{"layer": "representation"})
	if result["isError"] == true {
		t.Fatalf("list failed: %s", toolText(t, result))
	}
	var payload struct {
		Patterns []struct {
			ID           string   `json:"id"`
			UsageCount   *int     `json:"usage_count"`
			AverageScore *float64 `json:"average_score"`
			Performance  string   `json:"performance"`
		} `json:"patterns"`
	}
	if err := json.Unmarshal([]byte(toolText(t, result)), &payload); err != nil {
		t.Fatalf("list payload: %v", err)
	}
	if len(payload.Patterns) != 4 {
		t.Fatalf("representation patterns = %d, want 4", len(payload.Patterns))
	}
	for _, p := range payload.Patterns {
		if p.Performance != "데이터 없음" {
			t.Errorf("%s performance = %q, want 데이터 없음", p.ID, p.Performance)
		}
		if p.UsageCount != nil || p.AverageScore != nil {
			t.Errorf("%s got score numbers without score records: %v %v", p.ID, p.UsageCount, p.AverageScore)
		}
	}
}

// 없는 도구 이름은 프로토콜 오류다.
func TestUnknownTool(t *testing.T) {
	rec := httptest.NewRecorder()
	body := `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"nope"}}`
	NewHandler(nil, nil).ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/mcp", strings.NewReader(body)))
	var out map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatalf("response is not JSON: %v", err)
	}
	e, ok := out["error"].(map[string]any)
	if !ok || e["code"] != float64(codeInvalidParams) {
		t.Errorf("got %v, want invalid params error", out)
	}
}
