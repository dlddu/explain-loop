package mcp

import (
	"encoding/json"
	"fmt"

	"github.com/dlddu/explain-loop/internal/registry"
)

// toolHandler answers one tools/call.
type toolHandler func(args json.RawMessage) (any, *rpcError)

// patternTools registers the pattern registry tools of PRD-1.
//
// AC1.1 은 「코드 수정 없이 패턴 추가」를 요구하므로 등록·수정·폐기가 모두 도구로
// 열린다. 물리 삭제는 도구가 없다 — 폐기는 deprecated 로만 한다(AC1.4).
func patternTools(reg *registry.Registry) ([]Tool, map[string]toolHandler) {
	tools := []Tool{}
	handlers := map[string]toolHandler{}

	add := func(t Tool, h toolHandler) {
		tools = append(tools, t)
		handlers[t.Name] = h
	}

	add(Tool{
		Name:        "register_pattern",
		Description: "설명 패턴을 레지스트리에 등록한다(코드 수정 없이). 등록 즉시 후보 목록에 반영된다.",
		InputSchema: objectSchema(map[string]any{
			"id":           stringProp("영문 소문자 slug. 한 번 정하면 바꾸지 않는다"),
			"name":         stringProp("표시 이름"),
			"layer":        stringProp("framing | development | representation 중 하나"),
			"summary":      stringProp("한 줄 설명"),
			"use_when":     stringProp("이 패턴이 효과적인 상황"),
			"avoid_when":   stringProp("피해야 할 상황"),
			"how_to_apply": stringProp("적용 절차"),
			"example":      stringProp("짧은 적용 예"),
			"relations":    relationsProp(),
		}, []string{"id", "name", "layer", "summary", "use_when", "how_to_apply"}),
	}, func(args json.RawMessage) (any, *rpcError) {
		var p registry.Pattern
		if err := json.Unmarshal(args, &p); err != nil {
			return nil, &rpcError{Code: codeInvalidParams, Message: "invalid arguments: " + err.Error()}
		}
		saved, err := reg.Register(p)
		if err != nil {
			return toolError(err), nil
		}
		return toolResult(map[string]any{"pattern": saved}), nil
	})

	add(Tool{
		Name:        "list_patterns",
		Description: "패턴 목록을 레이어·상태·키워드로 거른다.",
		InputSchema: objectSchema(map[string]any{
			"layer":   stringProp("framing | development | representation 중 하나"),
			"status":  stringProp("active | deprecated 중 하나"),
			"keyword": stringProp("id·이름·요약·use_when 에서 찾는 문자열"),
		}, nil),
	}, func(args json.RawMessage) (any, *rpcError) {
		var f registry.Filter
		if len(args) > 0 {
			if err := json.Unmarshal(args, &f); err != nil {
				return nil, &rpcError{Code: codeInvalidParams, Message: "invalid arguments: " + err.Error()}
			}
		}
		return toolResult(map[string]any{"patterns": patternViews(reg.List(f))}), nil
	})

	add(Tool{
		Name:        "list_pattern_candidates",
		Description: "다음 패턴 선택의 후보 목록을 준다 — active 상태 패턴만 담는다.",
		InputSchema: objectSchema(nil, nil),
	}, func(args json.RawMessage) (any, *rpcError) {
		return toolResult(map[string]any{"candidates": reg.List(registry.Filter{ActiveOnly: true})}), nil
	})

	add(Tool{
		Name:        "get_pattern",
		Description: "패턴 하나를 조회한다. version 을 주면 그 시점의 내용을 돌려준다.",
		InputSchema: objectSchema(map[string]any{
			"id":      stringProp("패턴 id"),
			"version": numberProp("조회할 버전. 생략하면 현재 버전"),
		}, []string{"id"}),
	}, func(args json.RawMessage) (any, *rpcError) {
		var q struct {
			ID      string `json:"id"`
			Version int    `json:"version"`
		}
		if err := json.Unmarshal(args, &q); err != nil {
			return nil, &rpcError{Code: codeInvalidParams, Message: "invalid arguments: " + err.Error()}
		}
		p, err := reg.Get(q.ID, q.Version)
		if err != nil {
			return toolError(err), nil
		}
		return toolResult(map[string]any{"pattern": p}), nil
	})

	add(Tool{
		Name:        "update_pattern",
		Description: "패턴 내용을 고친다. version 이 1 증가하고 이전 버전은 보존된다.",
		InputSchema: objectSchema(map[string]any{
			"id":           stringProp("고칠 패턴 id"),
			"name":         stringProp("표시 이름"),
			"layer":        stringProp("framing | development | representation 중 하나"),
			"summary":      stringProp("한 줄 설명"),
			"use_when":     stringProp("이 패턴이 효과적인 상황"),
			"avoid_when":   stringProp("피해야 할 상황"),
			"how_to_apply": stringProp("적용 절차"),
			"example":      stringProp("짧은 적용 예"),
			"relations":    relationsProp(),
		}, []string{"id"}),
	}, func(args json.RawMessage) (any, *rpcError) {
		var p registry.Pattern
		if err := json.Unmarshal(args, &p); err != nil {
			return nil, &rpcError{Code: codeInvalidParams, Message: "invalid arguments: " + err.Error()}
		}
		updated, err := reg.Update(p.ID, p)
		if err != nil {
			return toolError(err), nil
		}
		return toolResult(map[string]any{"pattern": updated}), nil
	})

	add(Tool{
		Name:        "deprecate_pattern",
		Description: "패턴을 폐기한다(deprecated). 새 선택 후보에서는 빠지지만 과거 기록에서는 계속 조회된다.",
		InputSchema: objectSchema(map[string]any{
			"id": stringProp("폐기할 패턴 id"),
		}, []string{"id"}),
	}, func(args json.RawMessage) (any, *rpcError) {
		var q struct {
			ID string `json:"id"`
		}
		if err := json.Unmarshal(args, &q); err != nil {
			return nil, &rpcError{Code: codeInvalidParams, Message: "invalid arguments: " + err.Error()}
		}
		p, err := reg.SetStatus(q.ID, registry.StatusDeprecated)
		if err != nil {
			return toolError(err), nil
		}
		return toolResult(map[string]any{"pattern": p}), nil
	})

	add(Tool{
		Name:        "reactivate_pattern",
		Description: "폐기된 패턴을 다시 active 로 되돌린다.",
		InputSchema: objectSchema(map[string]any{
			"id": stringProp("되살릴 패턴 id"),
		}, []string{"id"}),
	}, func(args json.RawMessage) (any, *rpcError) {
		var q struct {
			ID string `json:"id"`
		}
		if err := json.Unmarshal(args, &q); err != nil {
			return nil, &rpcError{Code: codeInvalidParams, Message: "invalid arguments: " + err.Error()}
		}
		p, err := reg.SetStatus(q.ID, registry.StatusActive)
		if err != nil {
			return toolError(err), nil
		}
		return toolResult(map[string]any{"pattern": p}), nil
	})

	add(Tool{
		Name:        "delete_pattern",
		Description: "패턴을 물리 삭제한다 — 항상 거부된다. 폐기는 deprecated 로만 한다.",
		InputSchema: objectSchema(map[string]any{
			"id": stringProp("삭제 시도할 패턴 id"),
		}, []string{"id"}),
	}, func(args json.RawMessage) (any, *rpcError) {
		var q struct {
			ID string `json:"id"`
		}
		if err := json.Unmarshal(args, &q); err != nil {
			return nil, &rpcError{Code: codeInvalidParams, Message: "invalid arguments: " + err.Error()}
		}
		return toolError(fmt.Errorf("패턴 %q 은(는) 물리 삭제할 수 없다 — deprecated 로 폐기한다", q.ID)), nil
	})

	return tools, handlers
}

// patternView is one pattern plus its performance summary.
//
// 사용 횟수와 평균 이해 점수는 PRD-4 가 모은 설명·점수 기록에서 나온다(AC1.5).
// 그 기록 저장소가 아직 없어 지금은 언제나 "데이터 없음" 이다 — 없는 값을 0 으로
// 속이지 않는다.
type patternView struct {
	registry.Pattern
	UsageCount   *int     `json:"usage_count"`
	AverageScore *float64 `json:"average_score"`
	Performance  string   `json:"performance"`
}

// patternViews wraps each pattern with its performance summary.
func patternViews(patterns []registry.Pattern) []patternView {
	views := make([]patternView, 0, len(patterns))
	for _, p := range patterns {
		views = append(views, patternView{
			Pattern:      p,
			UsageCount:   nil,
			AverageScore: nil,
			Performance:  "데이터 없음",
		})
	}
	return views
}

func relationsProp() map[string]any {
	return map[string]any{
		"type":        "object",
		"description": "requires | pairs_with | conflicts_with | specializes → 다른 패턴 id 목록",
		"additionalProperties": map[string]any{
			"type":  "array",
			"items": map[string]any{"type": "string"},
		},
	}
}

func objectSchema(props map[string]any, required []string) map[string]any {
	schema := map[string]any{"type": "object"}
	if len(props) > 0 {
		schema["properties"] = props
	} else {
		schema["properties"] = map[string]any{}
	}
	if len(required) > 0 {
		schema["required"] = required
	}
	return schema
}

func stringProp(description string) map[string]any {
	return map[string]any{"type": "string", "description": description}
}

func numberProp(description string) map[string]any {
	return map[string]any{"type": "integer", "description": description}
}

// toolResult wraps a value in the MCP tool result shape.
func toolResult(v any) map[string]any {
	raw, err := json.Marshal(v)
	if err != nil {
		raw = []byte(fmt.Sprintf("marshal error: %v", err))
	}
	return map[string]any{
		"content": []any{map[string]any{"type": "text", "text": string(raw)}},
		"isError": false,
	}
}

// toolError wraps a rejection in the MCP tool result shape — 사유가 그대로 닿는다.
func toolError(err error) map[string]any {
	return map[string]any{
		"content": []any{map[string]any{"type": "text", "text": err.Error()}},
		"isError": true,
	}
}
