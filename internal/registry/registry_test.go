package registry

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func open(t *testing.T) *Registry {
	t.Helper()
	reg, err := Open(t.TempDir())
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	return reg
}

// AC1.6 — 최초 설치 시 시드 13개가 active 로 등록되고 모두 AC1.2 검증을 통과한다.
func TestSeedSet(t *testing.T) {
	reg := open(t)
	all := reg.List(Filter{})
	if len(all) != 13 {
		t.Fatalf("seed patterns = %d, want 13", len(all))
	}
	counts := map[string]int{}
	for _, p := range all {
		if p.Status != StatusActive {
			t.Errorf("%s status = %q, want active", p.ID, p.Status)
		}
		if p.Version != 1 {
			t.Errorf("%s version = %d, want 1", p.ID, p.Version)
		}
		counts[p.Layer]++
		if err := reg.validate(p, false); err != nil {
			t.Errorf("%s fails AC1.2 validation: %v", p.ID, err)
		}
	}
	for layer, want := range map[string]int{"framing": 4, "development": 5, "representation": 4} {
		if counts[layer] != want {
			t.Errorf("%s patterns = %d, want %d", layer, counts[layer], want)
		}
	}
}

// AC1.2 — 위반 유형마다 사유를 낸다.
func TestRegisterRejections(t *testing.T) {
	reg := open(t)

	cases := []struct {
		name    string
		pattern Pattern
		want    string
	}{
		{
			name: "필수 필드 누락",
			pattern: Pattern{
				ID: "no-apply", Name: "이름", Layer: "framing",
				Summary: "요약", UseWhen: "상황",
			},
			want: "필수 필드 누락: how_to_apply",
		},
		{
			name: "id 중복",
			pattern: Pattern{
				ID: "erd", Name: "이름", Layer: "framing",
				Summary: "요약", UseWhen: "상황", HowToApply: "절차",
			},
			want: "id 중복",
		},
		{
			name: "정의되지 않은 layer",
			pattern: Pattern{
				ID: "bad-layer", Name: "이름", Layer: "format",
				Summary: "요약", UseWhen: "상황", HowToApply: "절차",
			},
			want: "정의되지 않은 layer",
		},
		{
			name: "존재하지 않는 패턴을 가리키는 relations",
			pattern: Pattern{
				ID: "bad-relation", Name: "이름", Layer: "framing",
				Summary: "요약", UseWhen: "상황", HowToApply: "절차",
				Relations: map[string][]string{"requires": {"not-exist"}},
			},
			want: "존재하지 않는 패턴을 가리키는 relations",
		},
		{
			name: "자기 자신을 requires",
			pattern: Pattern{
				ID: "self-requires", Name: "이름", Layer: "framing",
				Summary: "요약", UseWhen: "상황", HowToApply: "절차",
				Relations: map[string][]string{"requires": {"self-requires"}},
			},
			want: "자기 자신을 requires",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, err := reg.Register(tc.pattern)
			if err == nil {
				t.Fatalf("Register(%s) accepted, want rejection", tc.pattern.ID)
			}
			if !strings.Contains(err.Error(), tc.want) {
				t.Errorf("error = %q, want it to mention %q", err.Error(), tc.want)
			}
		})
	}
}

// AC1.2 — requires 순환은 거부된다.
func TestRegisterRejectsRequiresCycle(t *testing.T) {
	reg := open(t)

	if _, err := reg.Register(Pattern{
		ID: "cycle-a", Name: "A", Layer: "framing", Summary: "요약",
		UseWhen: "상황", HowToApply: "절차",
	}); err != nil {
		t.Fatalf("register cycle-a: %v", err)
	}
	if _, err := reg.Register(Pattern{
		ID: "cycle-b", Name: "B", Layer: "framing", Summary: "요약",
		UseWhen: "상황", HowToApply: "절차",
	}); err != nil {
		t.Fatalf("register cycle-b: %v", err)
	}

	if _, err := reg.Update("cycle-a", Pattern{
		ID: "cycle-a", Relations: map[string][]string{"requires": {"cycle-b"}},
	}); err != nil {
		t.Fatalf("update cycle-a: %v", err)
	}

	_, err := reg.Update("cycle-b", Pattern{
		ID: "cycle-b", Relations: map[string][]string{"requires": {"cycle-a"}},
	})
	if err == nil {
		t.Fatal("requires cycle accepted, want rejection")
	}
	if !strings.Contains(err.Error(), "requires 순환") {
		t.Errorf("error = %q, want it to mention requires 순환", err.Error())
	}
}

// AC1.1 — 코드 수정 없이 등록하면 후보 목록에 바로 들어간다.
func TestRegisterAppearsInCandidates(t *testing.T) {
	reg := open(t)

	before := len(reg.List(Filter{ActiveOnly: true}))
	saved, err := reg.Register(Pattern{
		ID: "socratic-questioning", Name: "소크라테스식 질문", Layer: "development",
		Summary: "질문으로 스스로 답에 이르게 한다", UseWhen: "직접 생각해 보며 이해하고 싶을 때",
		HowToApply: "답을 알려 주지 말고 답을 유도하는 질문만 한다",
	})
	if err != nil {
		t.Fatalf("Register: %v", err)
	}
	if saved.Status != StatusActive || saved.Version != 1 {
		t.Errorf("saved = %+v, want active v1", saved)
	}
	candidates := reg.List(Filter{ActiveOnly: true})
	if len(candidates) != before+1 {
		t.Fatalf("candidates = %d, want %d", len(candidates), before+1)
	}
	found := false
	for _, p := range candidates {
		if p.ID == "socratic-questioning" {
			found = true
		}
	}
	if !found {
		t.Error("socratic-questioning missing from candidates")
	}
}

// AC1.3 — 수정하면 version 이 1 증가하고 이전 버전이 조회된다.
func TestUpdateKeepsPreviousVersion(t *testing.T) {
	reg := open(t)

	original, err := reg.Get("analogy", 0)
	if err != nil {
		t.Fatalf("Get: %v", err)
	}

	updated, err := reg.Update("analogy", Pattern{
		ID: "analogy", HowToApply: "다른 적용 절차",
	})
	if err != nil {
		t.Fatalf("Update: %v", err)
	}
	if updated.Version != original.Version+1 {
		t.Errorf("version = %d, want %d", updated.Version, original.Version+1)
	}
	if updated.HowToApply != "다른 적용 절차" {
		t.Errorf("how_to_apply = %q, want the patched one", updated.HowToApply)
	}
	if updated.Name != original.Name {
		t.Errorf("name = %q, want the previous one kept", updated.Name)
	}

	old, err := reg.Get("analogy", original.Version)
	if err != nil {
		t.Fatalf("Get v%d: %v", original.Version, err)
	}
	if old.HowToApply != original.HowToApply {
		t.Errorf("v%d how_to_apply = %q, want %q", original.Version, old.HowToApply, original.HowToApply)
	}
}

// AC1.4 — 폐기하면 후보에서 빠지고, 재활성화하면 다시 들어간다.
func TestDeprecateAndReactivate(t *testing.T) {
	reg := open(t)

	deprecated, err := reg.SetStatus("storytelling", StatusDeprecated)
	if err != nil {
		t.Fatalf("SetStatus: %v", err)
	}
	if deprecated.Status != StatusDeprecated {
		t.Errorf("status = %q, want deprecated", deprecated.Status)
	}
	for _, p := range reg.List(Filter{ActiveOnly: true}) {
		if p.ID == "storytelling" {
			t.Error("deprecated pattern still in candidates")
		}
	}
	if _, err := reg.Get("storytelling", 0); err != nil {
		t.Errorf("deprecated pattern not queryable: %v", err)
	}

	back, err := reg.SetStatus("storytelling", StatusActive)
	if err != nil {
		t.Fatalf("reactivate: %v", err)
	}
	if back.Status != StatusActive {
		t.Errorf("status = %q, want active", back.Status)
	}
	found := false
	for _, p := range reg.List(Filter{ActiveOnly: true}) {
		if p.ID == "storytelling" {
			found = true
		}
	}
	if !found {
		t.Error("reactivated pattern missing from candidates")
	}
}

// AC1.5 — 레이어·상태·키워드로 거를 수 있다.
func TestListFilters(t *testing.T) {
	reg := open(t)

	byLayer := reg.List(Filter{Layer: "representation"})
	if len(byLayer) != 4 {
		t.Errorf("representation patterns = %d, want 4", len(byLayer))
	}
	for _, p := range byLayer {
		if p.Layer != "representation" {
			t.Errorf("%s layer = %q, want representation", p.ID, p.Layer)
		}
	}

	if _, err := reg.SetStatus("erd", StatusDeprecated); err != nil {
		t.Fatalf("SetStatus: %v", err)
	}
	deprecated := reg.List(Filter{Status: StatusDeprecated})
	if len(deprecated) != 1 || deprecated[0].ID != "erd" {
		t.Errorf("deprecated patterns = %+v, want just erd", deprecated)
	}

	keyword := reg.List(Filter{Keyword: "다이어그램"})
	if len(keyword) != 1 || keyword[0].ID != "sequence-diagram" {
		t.Errorf("keyword hits = %+v, want just sequence-diagram", keyword)
	}
}

// 등록한 내용은 재시작 뒤에도 남는다.
func TestPersistenceAcrossReopen(t *testing.T) {
	dir := t.TempDir()
	reg, err := Open(dir)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	if _, err := reg.Register(Pattern{
		ID: "kept", Name: "남는 패턴", Layer: "framing", Summary: "요약",
		UseWhen: "상황", HowToApply: "절차",
	}); err != nil {
		t.Fatalf("Register: %v", err)
	}

	reopened, err := Open(dir)
	if err != nil {
		t.Fatalf("reopen: %v", err)
	}
	if _, err := reopened.Get("kept", 0); err != nil {
		t.Errorf("pattern did not survive reopen: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "patterns.json")); err != nil {
		t.Errorf("patterns.json missing: %v", err)
	}
}
