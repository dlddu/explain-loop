package capture

import (
	"path/filepath"
	"testing"
)

func newStore(t *testing.T) *Store {
	t.Helper()
	s, err := Open(filepath.Join(t.TempDir(), "data"))
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	return s
}

// AC2.1 — 요청은 고유 id 로 저장되고 원문은 가공 없이 보존된다.
func TestCapturePreservesRawText(t *testing.T) {
	s := newStore(t)
	raw := "음… OAuth에서 code 받고 나서 뭐하는 거임??  token이랑 뭐가 달라"

	saved, err := s.Capture(Request{
		LearnerID: "L1",
		RawText:   raw,
		Topic:     "OAuth 인가 코드와 토큰 교환",
	})
	if err != nil {
		t.Fatalf("capture: %v", err)
	}
	if saved.ID == "" {
		t.Fatal("request_id 가 비었다")
	}
	got, err := s.Get(saved.ID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	if got.RawText != raw {
		t.Fatalf("raw_text 가 그대로 보존되지 않음: %q", got.RawText)
	}
	if got.Topic != "OAuth 인가 코드와 토큰 교환" {
		t.Fatalf("topic 이 따로 저장되지 않음: %q", got.Topic)
	}
	if got.Topic == got.RawText {
		t.Fatal("topic 과 raw_text 가 같은 값이다 — 별도 필드가 아니다")
	}
}

// AC2.2 — 모든 항목에 kind·source·collected_at 이 채워진다.
func TestContextItemsRecordSource(t *testing.T) {
	s := newStore(t)
	saved, err := s.Capture(Request{
		LearnerID: "L1",
		RawText:   "OAuth 설명해줘",
		Topic:     "OAuth 인가 코드 흐름",
		ContextItems: []ContextItem{
			{Kind: "conversation", Source: "대화 턴 3"},
			{Kind: "code", Source: "auth.ts"},
			{Kind: "user_statement"},
		},
	})
	if err != nil {
		t.Fatalf("capture: %v", err)
	}
	items, err := s.Items(saved.ID)
	if err != nil {
		t.Fatalf("items: %v", err)
	}
	if len(items) != 3 {
		t.Fatalf("항목 수 = %d, 기대 3", len(items))
	}
	want := []string{"대화 턴 3", "auth.ts", "unknown"}
	for i, it := range items {
		if it.Kind == "" {
			t.Fatalf("items[%d] 의 kind 가 비었다", i)
		}
		if it.Source != want[i] {
			t.Fatalf("items[%d] 의 source = %q, 기대 %q", i, it.Source, want[i])
		}
		if it.CollectedAt == "" {
			t.Fatalf("items[%d] 의 collected_at 가 비었다", i)
		}
	}
	if _, err := s.Capture(Request{
		LearnerID:    "L1",
		RawText:      "x",
		Topic:        "y",
		ContextItems: []ContextItem{{Source: "auth.ts"}},
	}); err == nil {
		t.Fatal("kind 가 빈 항목이 그대로 저장됐다")
	}
}

// AC2.3 — 요청 시점의 스냅샷은 이후 프로필이 바뀌어도 그대로다.
func TestLearnerSnapshotIsImmutable(t *testing.T) {
	s := newStore(t)
	if _, err := s.AddBackground("L1", "HTTP 기본"); err != nil {
		t.Fatalf("add background: %v", err)
	}
	saved, err := s.Capture(Request{
		LearnerID: "L1",
		RawText:   "JWT 구조 알려줘",
		Topic:     "JWT 구조",
	})
	if err != nil {
		t.Fatalf("capture: %v", err)
	}
	if _, err := s.AddBackground("L1", "JWT 구조"); err != nil {
		t.Fatalf("add background: %v", err)
	}
	got, err := s.Get(saved.ID)
	if err != nil {
		t.Fatalf("get: %v", err)
	}
	bg := got.LearnerSnapshot.BackgroundKnowledge
	if len(bg) != 1 {
		t.Fatalf("스냅샷의 배경 지식 수 = %d, 기대 1", len(bg))
	}
	if bg[0].Text != "HTTP 기본" {
		t.Fatalf("스냅샷의 배경 지식 = %q, 기대 %q", bg[0].Text, "HTTP 기본")
	}
}

// AC2.5 — 요청이 밝힌 배경 지식이 다음 요청의 스냅샷에 출처와 함께 들어간다.
func TestBackgroundKnowledgeReachesNextRequest(t *testing.T) {
	s := newStore(t)
	first, err := s.Capture(Request{
		LearnerID: "L1",
		RawText:   "나 백엔드 개발자고 SQL은 알아",
		Topic:     "백엔드 개발자 배경",
		ContextItems: []ContextItem{{
			Kind:                "user_statement",
			Excerpt:             "나 백엔드 개발자고 SQL은 알아",
			BackgroundKnowledge: []string{"백엔드 개발자", "SQL"},
		}},
	})
	if err != nil {
		t.Fatalf("capture: %v", err)
	}
	items, err := s.Items(first.ID)
	if err != nil {
		t.Fatalf("items: %v", err)
	}
	if len(items) != 1 || items[0].Kind != "user_statement" {
		t.Fatalf("R1 컨텍스트에 user_statement 항목이 없다: %+v", items)
	}
	second, err := s.Capture(Request{
		LearnerID: "L1",
		RawText:   "그럼 인증서는?",
		Topic:     "인증서",
	})
	if err != nil {
		t.Fatalf("capture: %v", err)
	}
	bg := second.LearnerSnapshot.BackgroundKnowledge
	if len(bg) != 2 {
		t.Fatalf("R2 스냅샷의 배경 지식 수 = %d, 기대 2", len(bg))
	}
	want := map[string]string{"백엔드 개발자": first.ID, "SQL": first.ID}
	for _, e := range bg {
		src, ok := want[e.Text]
		if !ok {
			t.Fatalf("R2 스냅샷에 예상 밖 배경 지식 %q", e.Text)
		}
		if e.Source != src {
			t.Fatalf("배경 지식 %q 의 출처 = %q, 기대 %q", e.Text, e.Source, src)
		}
	}
}

// 기록은 재시작 뒤에도 남는다.
func TestStorePersistsRequestsAndProfiles(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "data")
	s, err := Open(dir)
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	saved, err := s.Capture(Request{
		LearnerID:    "L1",
		RawText:      "OAuth 설명해줘",
		Topic:        "OAuth 인가 코드 흐름",
		ContextItems: []ContextItem{{Kind: "user_statement", BackgroundKnowledge: []string{"SQL"}}},
	})
	if err != nil {
		t.Fatalf("capture: %v", err)
	}
	again, err := Open(dir)
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	got, err := again.Get(saved.ID)
	if err != nil {
		t.Fatalf("get after reopen: %v", err)
	}
	if got.RawText != "OAuth 설명해줘" {
		t.Fatalf("재시작 뒤 raw_text = %q", got.RawText)
	}
	snap := again.Snapshot("L1")
	if len(snap.BackgroundKnowledge) != 1 {
		t.Fatalf("재시작 뒤 배경 지식 수 = %d, 기대 1", len(snap.BackgroundKnowledge))
	}
}
