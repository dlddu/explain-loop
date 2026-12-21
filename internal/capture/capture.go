// Package capture stores the explanation requests and the context collected for
// them (PRD-2).
//
// 요청은 설명 생성이 시작되기 전에 저장된다(AC2.1). 요청과 함께 학습자 스냅샷을
// 복사해 둔다(AC2.3) — 그래서 프로필이 나중에 바뀌어도 과거 요청의 스냅샷은
// 그대로 남는다. 기록은 운영 볼륨(/data) 아래 JSON 으로 남는다.
package capture

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"
)

// ContextItem is one piece of material collected for a request.
//
// `used` 표시(AC2.4)와 `prior_explanation` 항목(AC2.6)은 선택 기록(PRD-3)과
// 점수 기록(PRD-4)이 있어야 닫히므로 PRD-3/PRD-4 와 함께 닫는다 — 이 조각은
// 수집과 출처 기록까지만 담당한다.
type ContextItem struct {
	ID                  string   `json:"id"`
	Kind                string   `json:"kind"`
	Source              string   `json:"source"`
	Excerpt             string   `json:"excerpt,omitempty"`
	CollectedAt         string   `json:"collected_at"`
	BackgroundKnowledge []string `json:"background_knowledge,omitempty"`
}

// Request is one explanation request.
type Request struct {
	ID              string          `json:"request_id"`
	LearnerID       string          `json:"learner_id"`
	RequestedAt     string          `json:"requested_at"`
	RawText         string          `json:"raw_text"`
	Topic           string          `json:"topic"`
	Intent          string          `json:"intent,omitempty"`
	ContextItems    []ContextItem   `json:"context_items"`
	LearnerSnapshot LearnerSnapshot `json:"learner_snapshot"`
}

// BackgroundKnowledge is one thing the learner stated they know.
type BackgroundKnowledge struct {
	Text        string `json:"text"`
	Source      string `json:"source"`
	CollectedAt string `json:"collected_at"`
}

// LearnerSnapshot is the learner state copied when a request was captured.
//
// 패턴별 이해 점수 집계(PRD-4 AC4.5)와 선호·비선호 패턴은 해당 AC 와 함께
// 추가된다 — 이 조각은 배경 지식만 담는다.
type LearnerSnapshot struct {
	LearnerID           string                `json:"learner_id"`
	BackgroundKnowledge []BackgroundKnowledge `json:"background_knowledge"`
}

// LearnerProfile is the learner's current state.
type LearnerProfile struct {
	LearnerID           string                `json:"learner_id"`
	BackgroundKnowledge []BackgroundKnowledge `json:"background_knowledge"`
}

// Store keeps the requests and the learner profiles.
type Store struct {
	mu       sync.RWMutex
	dir      string
	requests map[string]Request
	profiles map[string]LearnerProfile
	seq      int
}

type requestFile struct {
	Requests map[string]Request `json:"requests"`
}

type profileFile struct {
	Learners map[string]LearnerProfile `json:"learners"`
}

// Open loads the store kept in dir, creating it when it is missing.
func Open(dir string) (*Store, error) {
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return nil, fmt.Errorf("create %s: %w", dir, err)
	}
	s := &Store{
		dir:      dir,
		requests: map[string]Request{},
		profiles: map[string]LearnerProfile{},
	}
	raw, err := os.ReadFile(s.requestsPath())
	switch {
	case errors.Is(err, os.ErrNotExist):
	case err != nil:
		return nil, fmt.Errorf("read %s: %w", s.requestsPath(), err)
	default:
		var rf requestFile
		if err := json.Unmarshal(raw, &rf); err != nil {
			return nil, fmt.Errorf("read %s: %w", s.requestsPath(), err)
		}
		if rf.Requests != nil {
			s.requests = rf.Requests
		}
	}
	raw, err = os.ReadFile(s.profilesPath())
	switch {
	case errors.Is(err, os.ErrNotExist):
	case err != nil:
		return nil, fmt.Errorf("read %s: %w", s.profilesPath(), err)
	default:
		var pf profileFile
		if err := json.Unmarshal(raw, &pf); err != nil {
			return nil, fmt.Errorf("read %s: %w", s.profilesPath(), err)
		}
		if pf.Learners != nil {
			s.profiles = pf.Learners
		}
	}
	return s, nil
}

func (s *Store) requestsPath() string { return filepath.Join(s.dir, "requests.json") }

func (s *Store) profilesPath() string { return filepath.Join(s.dir, "learners.json") }

// Capture stores a request with its context items, fixes the learner snapshot
// and folds the background knowledge the request revealed into the profile.
func (s *Store) Capture(r Request) (Request, error) {
	s.mu.Lock()
	defer s.mu.Unlock()

	r.LearnerID = strings.TrimSpace(r.LearnerID)
	if r.LearnerID == "" {
		return Request{}, errors.New("learner_id 가 비었다")
	}
	if r.RawText == "" {
		return Request{}, errors.New("raw_text 가 비었다")
	}
	if strings.TrimSpace(r.Topic) == "" {
		return Request{}, errors.New("topic 이 비었다 — 원문과 별도 필드로 주어야 한다")
	}
	if r.ID == "" {
		s.seq++
		r.ID = fmt.Sprintf("req-%d-%d", time.Now().UTC().UnixMilli(), s.seq)
	}
	if r.RequestedAt == "" {
		r.RequestedAt = time.Now().UTC().Format(time.RFC3339)
	}

	items := make([]ContextItem, 0, len(r.ContextItems))
	for i, it := range r.ContextItems {
		it.Kind = strings.TrimSpace(it.Kind)
		if it.Kind == "" {
			return Request{}, fmt.Errorf("context_items[%d] 의 kind 가 비었다", i)
		}
		it.Source = strings.TrimSpace(it.Source)
		if it.Source == "" {
			// 출처를 알 수 없는 항목은 빈 값으로 남기지 않는다(AC2.2).
			it.Source = "unknown"
		}
		if it.CollectedAt == "" {
			it.CollectedAt = r.RequestedAt
		}
		if it.ID == "" {
			it.ID = fmt.Sprintf("%s-ctx-%d", r.ID, i+1)
		}
		items = append(items, it)
	}
	r.ContextItems = items

	// 사용자가 스스로 밝힌 배경 지식은 프로필에 쌓인다(AC2.5).
	for _, it := range items {
		if it.Kind != "user_statement" {
			continue
		}
		for _, text := range it.BackgroundKnowledge {
			s.addBackgroundLocked(r.LearnerID, text, r.ID, r.RequestedAt)
		}
	}

	// 스냅샷은 요청 시점의 복사본이다 — 프로필이 나중에 바뀌어도 이 값은 그대로다(AC2.3).
	r.LearnerSnapshot = s.snapshotLocked(r.LearnerID)

	s.requests[r.ID] = r
	if err := s.saveRequests(); err != nil {
		return Request{}, err
	}
	if err := s.saveProfiles(); err != nil {
		return Request{}, err
	}
	return r, nil
}

// Get returns the stored request.
func (s *Store) Get(id string) (Request, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	r, ok := s.requests[id]
	if !ok {
		return Request{}, fmt.Errorf("request %s 를 찾지 못함", id)
	}
	return r, nil
}

// Items returns the context items collected for a request.
func (s *Store) Items(id string) ([]ContextItem, error) {
	r, err := s.Get(id)
	if err != nil {
		return nil, err
	}
	return r.ContextItems, nil
}

// AddBackground records one thing the learner stated they know.
func (s *Store) AddBackground(learnerID, text string) (LearnerProfile, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	learnerID = strings.TrimSpace(learnerID)
	text = strings.TrimSpace(text)
	if learnerID == "" {
		return LearnerProfile{}, errors.New("learner_id 가 비었다")
	}
	if text == "" {
		return LearnerProfile{}, errors.New("text 가 비었다")
	}
	s.addBackgroundLocked(learnerID, text, "manual", time.Now().UTC().Format(time.RFC3339))
	if err := s.saveProfiles(); err != nil {
		return LearnerProfile{}, err
	}
	return s.profileLocked(learnerID), nil
}

// Snapshot returns the learner state as of now.
func (s *Store) Snapshot(learnerID string) LearnerSnapshot {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.snapshotLocked(learnerID)
}

// addBackgroundLocked appends one background knowledge entry to the profile.
func (s *Store) addBackgroundLocked(learnerID, text, source, collectedAt string) {
	p := s.profiles[learnerID]
	p.LearnerID = learnerID
	p.BackgroundKnowledge = append(p.BackgroundKnowledge, BackgroundKnowledge{
		Text:        text,
		Source:      source,
		CollectedAt: collectedAt,
	})
	s.profiles[learnerID] = p
}

// snapshotLocked copies the learner state into a snapshot.
func (s *Store) snapshotLocked(learnerID string) LearnerSnapshot {
	p := s.profiles[learnerID]
	bg := make([]BackgroundKnowledge, len(p.BackgroundKnowledge))
	copy(bg, p.BackgroundKnowledge)
	return LearnerSnapshot{LearnerID: learnerID, BackgroundKnowledge: bg}
}

// profileLocked copies the learner profile.
func (s *Store) profileLocked(learnerID string) LearnerProfile {
	p := s.profiles[learnerID]
	bg := make([]BackgroundKnowledge, len(p.BackgroundKnowledge))
	copy(bg, p.BackgroundKnowledge)
	return LearnerProfile{LearnerID: learnerID, BackgroundKnowledge: bg}
}

// saveRequests writes the request store to disk.
func (s *Store) saveRequests() error {
	raw, err := json.Marshal(requestFile{Requests: s.requests})
	if err != nil {
		return fmt.Errorf("encode requests: %w", err)
	}
	return writeFileAtomic(s.requestsPath(), raw)
}

// saveProfiles writes the learner profiles to disk.
func (s *Store) saveProfiles() error {
	raw, err := json.Marshal(profileFile{Learners: s.profiles})
	if err != nil {
		return fmt.Errorf("encode learners: %w", err)
	}
	return writeFileAtomic(s.profilesPath(), raw)
}

// writeFileAtomic replaces path with raw through a temporary file, so a crash
// never leaves half written records behind.
func writeFileAtomic(path string, raw []byte) error {
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, raw, 0o644); err != nil {
		return fmt.Errorf("write %s: %w", tmp, err)
	}
	if err := os.Rename(tmp, path); err != nil {
		return fmt.Errorf("replace %s: %w", path, err)
	}
	return nil
}
