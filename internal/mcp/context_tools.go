package mcp

import (
	"encoding/json"

	"github.com/dlddu/explain-loop/internal/capture"
)

// contextTools registers the request capture tools of PRD-2.
//
// AC2.1(원문 보존)·AC2.2(출처 기록)·AC2.3(스냅샷 고정)·AC2.5(배경 지식 축적)를
// 닫는다. `used` 표시(AC2.4)와 재요청 연결(AC2.6)은 선택 기록(PRD-3)·점수
// 기록(PRD-4)이 있어야 닫히므로 PRD-3/PRD-4 와 함께 닫는다.
//
// 배경 지식의 문장 추출은 호출자가 하고 도구는 수집·반영만 한다 — README
// 「아직 정하지 않은 것」 1번처럼 이 서버는 패턴·기록·점수를 관리하는 쪽이다.
func contextTools(store *capture.Store) ([]Tool, map[string]toolHandler) {
	tools := []Tool{}
	handlers := map[string]toolHandler{}

	add := func(t Tool, h toolHandler) {
		tools = append(tools, t)
		handlers[t.Name] = h
	}

	add(Tool{
		Name:        "capture_request",
		Description: "설명 요청과 컨텍스트를 저장한다 — 설명 생성 전에 호출한다. 원문은 가공 없이 보존되고 학습자 스냅샷이 함께 고정된다.",
		InputSchema: objectSchema(map[string]any{
			"learner_id":    stringProp("요청한 학습자 id"),
			"raw_text":      stringProp("요청 원문. 가공 없이 보존된다"),
			"topic":         stringProp("정규화한 주제. 원문과 별도 필드로 저장된다"),
			"intent":        stringProp("상대가 이해하고 싶은 것·목적"),
			"context_items": contextItemsProp(),
		}, []string{"learner_id", "raw_text", "topic"}),
	}, func(args json.RawMessage) (any, *rpcError) {
		var in struct {
			LearnerID    string                `json:"learner_id"`
			RawText      string                `json:"raw_text"`
			Topic        string                `json:"topic"`
			Intent       string                `json:"intent"`
			ContextItems []capture.ContextItem `json:"context_items"`
		}
		if err := json.Unmarshal(args, &in); err != nil {
			return nil, &rpcError{Code: codeInvalidParams, Message: "invalid arguments: " + err.Error()}
		}
		saved, err := store.Capture(capture.Request{
			LearnerID:    in.LearnerID,
			RawText:      in.RawText,
			Topic:        in.Topic,
			Intent:       in.Intent,
			ContextItems: in.ContextItems,
		})
		if err != nil {
			return toolError(err), nil
		}
		return toolResult(map[string]any{"request": saved}), nil
	})

	add(Tool{
		Name:        "get_request",
		Description: "저장된 요청을 request_id 로 조회한다 — 원문과 컨텍스트, 고정된 학습자 스냅샷이 그대로 나온다.",
		InputSchema: objectSchema(map[string]any{
			"request_id": stringProp("요청 id"),
		}, []string{"request_id"}),
	}, func(args json.RawMessage) (any, *rpcError) {
		var q struct {
			RequestID string `json:"request_id"`
		}
		if err := json.Unmarshal(args, &q); err != nil {
			return nil, &rpcError{Code: codeInvalidParams, Message: "invalid arguments: " + err.Error()}
		}
		r, err := store.Get(q.RequestID)
		if err != nil {
			return toolError(err), nil
		}
		return toolResult(map[string]any{"request": r}), nil
	})

	add(Tool{
		Name:        "list_context_items",
		Description: "요청에 수집된 컨텍스트 항목을 목록으로 준다 — 각 항목의 kind·source·collected_at 이 채워져 있다.",
		InputSchema: objectSchema(map[string]any{
			"request_id": stringProp("요청 id"),
		}, []string{"request_id"}),
	}, func(args json.RawMessage) (any, *rpcError) {
		var q struct {
			RequestID string `json:"request_id"`
		}
		if err := json.Unmarshal(args, &q); err != nil {
			return nil, &rpcError{Code: codeInvalidParams, Message: "invalid arguments: " + err.Error()}
		}
		items, err := store.Items(q.RequestID)
		if err != nil {
			return toolError(err), nil
		}
		return toolResult(map[string]any{"items": items}), nil
	})

	add(Tool{
		Name:        "add_background_knowledge",
		Description: "학습자가 스스로 밝힌 배경 지식을 프로필에 추가한다 — 다음 요청의 스냅샷에 들어간다.",
		InputSchema: objectSchema(map[string]any{
			"learner_id": stringProp("학습자 id"),
			"text":       stringProp("배경 지식 한 줄"),
		}, []string{"learner_id", "text"}),
	}, func(args json.RawMessage) (any, *rpcError) {
		var in struct {
			LearnerID string `json:"learner_id"`
			Text      string `json:"text"`
		}
		if err := json.Unmarshal(args, &in); err != nil {
			return nil, &rpcError{Code: codeInvalidParams, Message: "invalid arguments: " + err.Error()}
		}
		p, err := store.AddBackground(in.LearnerID, in.Text)
		if err != nil {
			return toolError(err), nil
		}
		return toolResult(map[string]any{"profile": p}), nil
	})

	add(Tool{
		Name:        "get_learner_snapshot",
		Description: "학습자 상태를 스냅샷으로 조회한다 — 요청이 저장될 때 복사된 값과 같은 형태다.",
		InputSchema: objectSchema(map[string]any{
			"learner_id": stringProp("학습자 id"),
		}, []string{"learner_id"}),
	}, func(args json.RawMessage) (any, *rpcError) {
		var q struct {
			LearnerID string `json:"learner_id"`
		}
		if err := json.Unmarshal(args, &q); err != nil {
			return nil, &rpcError{Code: codeInvalidParams, Message: "invalid arguments: " + err.Error()}
		}
		return toolResult(map[string]any{"snapshot": store.Snapshot(q.LearnerID)}), nil
	})

	return tools, handlers
}

// contextItemsProp is the schema of the collected context items.
func contextItemsProp() map[string]any {
	return map[string]any{
		"type":        "array",
		"description": "설명 요청에 모은 컨텍스트 항목 목록",
		"items": map[string]any{
			"type": "object",
			"properties": map[string]any{
				"kind":                 stringProp("conversation | document | code | user_statement"),
				"source":               stringProp("출처 위치 — 대화 턴·파일 경로 등. 비면 unknown 으로 기록된다"),
				"excerpt":              stringProp("내용 또는 발췌"),
				"background_knowledge": stringArrayProp("사용자가 스스로 밝힌 배경 지식. 프로필에 쌓여 다음 요청의 스냅샷에 들어간다"),
			},
			"required": []string{"kind"},
		},
	}
}

// stringArrayProp is the schema of a list of strings.
func stringArrayProp(description string) map[string]any {
	return map[string]any{"type": "array", "description": description, "items": map[string]any{"type": "string"}}
}
