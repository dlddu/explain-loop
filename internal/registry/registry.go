// Package registry stores the explanation patterns (PRD-1).
//
// 패턴은 데이터 디렉터리 아래 JSON 으로 저장해 재시작 뒤에도 남긴다. 수정은
// version 을 1 올리고 이전 버전을 남겨, 그 패턴으로 만든 설명이 당시 정의를
// 그대로 가리키게 한다(AC1.3).
package registry

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"sync"
)

// Pattern is one entry of the pattern registry.
type Pattern struct {
	ID         string              `json:"id"`
	Name       string              `json:"name"`
	Layer      string              `json:"layer"`
	Summary    string              `json:"summary"`
	UseWhen    string              `json:"use_when"`
	AvoidWhen  string              `json:"avoid_when,omitempty"`
	HowToApply string              `json:"how_to_apply"`
	Example    string              `json:"example,omitempty"`
	Relations  map[string][]string `json:"relations,omitempty"`
	Status     string              `json:"status"`
	Version    int                 `json:"version"`
}

// Status values a pattern can have.
const (
	StatusActive     = "active"
	StatusDeprecated = "deprecated"
)

// Layers a pattern can belong to.
var Layers = []string{"framing", "development", "representation"}

// RelationKinds a pattern can declare.
var RelationKinds = []string{"requires", "pairs_with", "conflicts_with", "specializes"}

// requiredFields are the fields a pattern must carry (AC1.2).
var requiredFields = []string{"id", "name", "layer", "summary", "use_when", "how_to_apply"}

var idPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*$`)

type file struct {
	Current map[string]Pattern   `json:"current"`
	History map[string][]Pattern `json:"history"`
}

// Registry holds the patterns and their version history.
type Registry struct {
	mu      sync.RWMutex
	path    string
	current map[string]Pattern
	history map[string][]Pattern
}

// Open loads the registry stored in dir, seeding the seed patterns when the
// store is empty(최초 설치 — AC1.6).
func Open(dir string) (*Registry, error) {
	r := &Registry{
		path:    filepath.Join(dir, "patterns.json"),
		current: map[string]Pattern{},
		history: map[string][]Pattern{},
	}

	raw, err := os.ReadFile(r.path)
	if errors.Is(err, os.ErrNotExist) {
		if err := r.seed(); err != nil {
			return nil, err
		}
		return r, nil
	}
	if err != nil {
		return nil, fmt.Errorf("read %s: %w", r.path, err)
	}

	var f file
	if err := json.Unmarshal(raw, &f); err != nil {
		return nil, fmt.Errorf("read %s: %w", r.path, err)
	}
	if f.Current != nil {
		r.current = f.Current
	}
	if f.History != nil {
		r.history = f.History
	}
	if len(r.current) == 0 {
		if err := r.seed(); err != nil {
			return nil, err
		}
	}
	return r, nil
}

// Register adds a pattern. The id must be new and the definition must pass
// every AC1.2 rule.
func (r *Registry) Register(p Pattern) (Pattern, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	p.ID = strings.TrimSpace(p.ID)
	p.Status = StatusActive
	p.Version = 1
	if err := r.validate(p, true); err != nil {
		return Pattern{}, err
	}

	newCurrent := clonePatterns(r.current)
	newCurrent[p.ID] = p
	if err := r.persist(newCurrent, r.history); err != nil {
		return Pattern{}, err
	}
	r.current = newCurrent
	return p, nil
}

// Update rewrites parts of a pattern: version is raised by one and the previous
// version is kept (AC1.3).
func (r *Registry) Update(id string, patch Pattern) (Pattern, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	prev, ok := r.current[id]
	if !ok {
		return Pattern{}, fmt.Errorf("존재하지 않는 패턴: %q", id)
	}
	next := mergePattern(prev, patch)
	next.Version = prev.Version + 1
	if err := r.validate(next, false); err != nil {
		return Pattern{}, err
	}

	newCurrent := clonePatterns(r.current)
	newCurrent[id] = next
	newHistory := cloneHistory(r.history)
	newHistory[id] = append(newHistory[id], prev)
	if err := r.persist(newCurrent, newHistory); err != nil {
		return Pattern{}, err
	}
	r.current, r.history = newCurrent, newHistory
	return next, nil
}

// SetStatus moves a pattern between active and deprecated (AC1.4).
func (r *Registry) SetStatus(id, status string) (Pattern, error) {
	if status != StatusActive && status != StatusDeprecated {
		return Pattern{}, fmt.Errorf("정의되지 않은 status: %q", status)
	}
	r.mu.Lock()
	defer r.mu.Unlock()

	prev, ok := r.current[id]
	if !ok {
		return Pattern{}, fmt.Errorf("존재하지 않는 패턴: %q", id)
	}
	next := prev
	next.Status = status
	next.Version = prev.Version + 1
	if err := r.validate(next, false); err != nil {
		return Pattern{}, err
	}

	newCurrent := clonePatterns(r.current)
	newCurrent[id] = next
	newHistory := cloneHistory(r.history)
	newHistory[id] = append(newHistory[id], prev)
	if err := r.persist(newCurrent, newHistory); err != nil {
		return Pattern{}, err
	}
	r.current, r.history = newCurrent, newHistory
	return next, nil
}

// Get returns the current pattern, or the given version when version is above 0.
func (r *Registry) Get(id string, version int) (Pattern, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	if version <= 0 {
		p, ok := r.current[id]
		if !ok {
			return Pattern{}, fmt.Errorf("존재하지 않는 패턴: %q", id)
		}
		return p, nil
	}
	for _, p := range r.history[id] {
		if p.Version == version {
			return p, nil
		}
	}
	return Pattern{}, fmt.Errorf("존재하지 않는 패턴 버전: %q v%d", id, version)
}

// Filter narrows a list query.
type Filter struct {
	Layer      string `json:"layer"`
	Status     string `json:"status"`
	Keyword    string `json:"keyword"`
	ActiveOnly bool   `json:"-"`
}

// List returns the patterns matching the filter, ordered by id.
func (r *Registry) List(f Filter) []Pattern {
	r.mu.RLock()
	defer r.mu.RUnlock()

	out := []Pattern{}
	for _, p := range r.current {
		if f.Layer != "" && p.Layer != f.Layer {
			continue
		}
		if f.Status != "" && p.Status != f.Status {
			continue
		}
		if f.ActiveOnly && p.Status != StatusActive {
			continue
		}
		if f.Keyword != "" && !matchesKeyword(p, f.Keyword) {
			continue
		}
		out = append(out, p)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out
}

func matchesKeyword(p Pattern, keyword string) bool {
	needle := strings.ToLower(keyword)
	for _, field := range []string{p.ID, p.Name, p.Summary, p.UseWhen} {
		if strings.Contains(strings.ToLower(field), needle) {
			return true
		}
	}
	return false
}

// mergePattern applies the non-empty fields of patch onto base.
func mergePattern(base, patch Pattern) Pattern {
	next := base
	if strings.TrimSpace(patch.Name) != "" {
		next.Name = patch.Name
	}
	if strings.TrimSpace(patch.Layer) != "" {
		next.Layer = patch.Layer
	}
	if strings.TrimSpace(patch.Summary) != "" {
		next.Summary = patch.Summary
	}
	if strings.TrimSpace(patch.UseWhen) != "" {
		next.UseWhen = patch.UseWhen
	}
	if strings.TrimSpace(patch.AvoidWhen) != "" {
		next.AvoidWhen = patch.AvoidWhen
	}
	if strings.TrimSpace(patch.HowToApply) != "" {
		next.HowToApply = patch.HowToApply
	}
	if strings.TrimSpace(patch.Example) != "" {
		next.Example = patch.Example
	}
	if patch.Relations != nil {
		next.Relations = patch.Relations
	}
	return next
}

func fieldValue(p Pattern, name string) string {
	switch name {
	case "id":
		return p.ID
	case "name":
		return p.Name
	case "layer":
		return p.Layer
	case "summary":
		return p.Summary
	case "use_when":
		return p.UseWhen
	case "how_to_apply":
		return p.HowToApply
	}
	return ""
}

// validate applies every AC1.2 rule. requireNew turns the duplicate-id check on.
func (r *Registry) validate(p Pattern, requireNew bool) error {
	for _, f := range requiredFields {
		if strings.TrimSpace(fieldValue(p, f)) == "" {
			return fmt.Errorf("필수 필드 누락: %s", f)
		}
	}
	if !idPattern.MatchString(p.ID) {
		return fmt.Errorf("id 형식 오류: %q (영문 소문자·숫자·하이픈만)", p.ID)
	}
	if requireNew {
		if _, ok := r.current[p.ID]; ok {
			return fmt.Errorf("id 중복: %q", p.ID)
		}
	}
	if !contains(Layers, p.Layer) {
		return fmt.Errorf("정의되지 않은 layer: %q", p.Layer)
	}
	for kind := range p.Relations {
		if !contains(RelationKinds, kind) {
			return fmt.Errorf("정의되지 않은 relations 종류: %q", kind)
		}
	}
	for _, kind := range RelationKinds {
		for _, target := range p.Relations[kind] {
			// 자기 자신을 requires 하는 사유를 먼저 낸다 — 존재하지 않는다는 사유로
			// 가려지면 위반 유형이 구분되지 않는다(AC1.2 는 위반 유형별 사유를 요구한다).
			if kind == "requires" && target == p.ID {
				return fmt.Errorf("자기 자신을 requires: %q", p.ID)
			}
			if _, ok := r.current[target]; !ok {
				return fmt.Errorf("존재하지 않는 패턴을 가리키는 relations: %s:%s", kind, target)
			}
		}
	}
	if cycle := r.requiresCycle(p); len(cycle) > 0 {
		return fmt.Errorf("requires 순환: %s", strings.Join(cycle, " -> "))
	}
	return nil
}

// requiresCycle reports the cycle the candidate would create among requires edges.
func (r *Registry) requiresCycle(p Pattern) []string {
	graph := map[string][]string{}
	for id, pat := range r.current {
		graph[id] = append(graph[id], pat.Relations["requires"]...)
	}
	graph[p.ID] = append(graph[p.ID], p.Relations["requires"]...)

	for _, dep := range p.Relations["requires"] {
		if path := findPath(graph, dep, p.ID); len(path) > 0 {
			return append([]string{p.ID}, path...)
		}
	}
	return nil
}

// findPath returns the shortest path from to that reaches target, or nil.
func findPath(graph map[string][]string, from, target string) []string {
	if from == target {
		return []string{from}
	}
	seen := map[string]bool{from: true}
	queue := [][]string{{from}}
	for len(queue) > 0 {
		path := queue[0]
		queue = queue[1:]
		for _, next := range graph[path[len(path)-1]] {
			if seen[next] {
				continue
			}
			nextPath := append(append([]string{}, path...), next)
			if next == target {
				return nextPath
			}
			seen[next] = true
			queue = append(queue, nextPath)
		}
	}
	return nil
}

func contains(list []string, value string) bool {
	for _, v := range list {
		if v == value {
			return true
		}
	}
	return false
}

func clonePatterns(in map[string]Pattern) map[string]Pattern {
	out := make(map[string]Pattern, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}

func cloneHistory(in map[string][]Pattern) map[string][]Pattern {
	out := make(map[string][]Pattern, len(in))
	for k, v := range in {
		out[k] = append([]Pattern{}, v...)
	}
	return out
}

func (r *Registry) persist(current map[string]Pattern, history map[string][]Pattern) error {
	if err := os.MkdirAll(filepath.Dir(r.path), 0o755); err != nil {
		return fmt.Errorf("create %s: %w", filepath.Dir(r.path), err)
	}
	raw, err := json.MarshalIndent(file{Current: current, History: history}, "", "  ")
	if err != nil {
		return fmt.Errorf("encode registry: %w", err)
	}
	tmp := r.path + ".tmp"
	if err := os.WriteFile(tmp, raw, 0o644); err != nil {
		return fmt.Errorf("write %s: %w", tmp, err)
	}
	if err := os.Rename(tmp, r.path); err != nil {
		return fmt.Errorf("replace %s: %w", r.path, err)
	}
	return nil
}

// seed installs the initial pattern set (AC1.6).
func (r *Registry) seed() error {
	current := map[string]Pattern{}
	for _, p := range seedPatterns() {
		if _, ok := current[p.ID]; ok {
			return fmt.Errorf("seed pattern %q: duplicated id", p.ID)
		}
		p.Status = StatusActive
		p.Version = 1
		current[p.ID] = p
	}

	// 시드 전체가 서로를 가리키므로 시드 집합을 기준으로 검증한다.
	prev := r.current
	r.current = current
	for _, p := range current {
		if err := r.validate(p, false); err != nil {
			r.current = prev
			return fmt.Errorf("seed pattern %q: %w", p.ID, err)
		}
	}
	r.current = prev

	if err := r.persist(current, map[string][]Pattern{}); err != nil {
		return err
	}
	r.current = current
	return nil
}
