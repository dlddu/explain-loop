package registry

// seedPatterns returns the initial pattern set of PRD-1 (13 patterns).
//
// id·name·layer·요약·관계는 PRD-1 의 「초기 패턴 세트(시드)」 표를 그대로 따른다.
// AC1.2 가 요구하는 use_when·how_to_apply 는 같은 표의 한 줄 설명에서 유도했다 —
// 시드가 전부 AC1.2 검증을 통과하려면 필수 필드가 채워져야 한다(AC1.6).
func seedPatterns() []Pattern {
	return []Pattern{
		{
			ID:         "perspective",
			Name:       "관점 선택",
			Layer:      "framing",
			Summary:    "누구의 입장·어느 각도(사용자/구현자/운영자 등)에서 설명할지 정한다",
			UseWhen:    "상대의 관점이 정해지지 않았을 때",
			HowToApply: "누구의 관점에서 볼지 먼저 고르고, 그 관점의 용어로만 설명한다",
		},
		{
			ID:         "background-probe",
			Name:       "배경 지식 파악",
			Layer:      "framing",
			Summary:    "상대가 이미 아는 것과 모르는 것을 확인한다",
			UseWhen:    "상대의 배경 지식을 모를 때",
			HowToApply: "상대가 이미 아는 것과 모르는 것을 먼저 확인하고, 모르는 쪽만 설명 대상으로 삼는다",
		},
		{
			ID:         "level",
			Name:       "수준 선택",
			Layer:      "framing",
			Summary:    "추상도와 깊이를 상대의 수준에 맞춘다",
			UseWhen:    "상대의 수준이 다를 때",
			HowToApply: "상대가 이미 아는 깊이를 먼저 파악하고 그 위에서만 설명한다",
			Relations:  map[string][]string{"pairs_with": {"background-probe"}},
		},
		{
			ID:         "goal-setting",
			Name:       "목표 설정",
			Layer:      "framing",
			Summary:    "설명이 끝났을 때 상대가 할 수 있어야 할 것을 먼저 정한다",
			UseWhen:    "무엇을 설명해서 어떤 결과를 만들지 애매할 때",
			HowToApply: "설명이 끝난 뒤 상대가 할 수 있어야 할 행동을 먼저 한 문장으로 정한다",
		},
		{
			ID:         "analogy",
			Name:       "빗대기",
			Layer:      "development",
			Summary:    "상대가 이미 아는 것에 빗대어 새 개념을 설명한다",
			UseWhen:    "낯선 개념을 익숙한 것으로 옮겨 담을 때",
			HowToApply: "상대가 이미 아는 대상 하나를 골라 구조가 닮은 지점을 짚고, 다른 지점은 짧게 밝힌다",
			Relations:  map[string][]string{"requires": {"background-probe"}},
		},
		{
			ID:         "situational-example",
			Name:       "상황 기반 예시",
			Layer:      "development",
			Summary:    "상대가 겪을 법한 구체 상황 안에서 개념을 보여준다",
			UseWhen:    "개념이 실제로 쓰이는 맥락을 보여줘야 할 때",
			HowToApply: "상대가 겪을 수 있는 구체 상황을 골라 그 안에서 개념이 어떻게 쓰이는지 보여준다",
		},
		{
			ID:         "pros-cons",
			Name:       "장단점 비교",
			Layer:      "development",
			Summary:    "대안들을 같은 기준으로 놓고 장단점을 비교한다",
			UseWhen:    "선택지가 둘 이상이고 기준이 필요할 때",
			HowToApply: "모든 대안을 같은 기준으로 나란히 놓고, 각 대안이 유리한 상황과 불리한 상황을 함께 적는다",
		},
		{
			ID:         "storytelling",
			Name:       "이야기화",
			Layer:      "development",
			Summary:    "인물·사건·갈등의 흐름으로 개념을 풀어낸다",
			UseWhen:    "순서와 갈등이 있는 주제를 풀어낼 때",
			HowToApply: "인물과 목표를 세운 뒤 사건이 진행되며 문제가 풀어가는 흐름으로 개념을 배치한다",
		},
		{
			ID:         "structured-toc",
			Name:       "구조화된 목차",
			Layer:      "development",
			Summary:    "전체 지도를 먼저 보여주고 부분으로 들어간다",
			UseWhen:    "넓은 범위의 설명이 필요할 때",
			HowToApply: "먼저 다룰 항목의 목록을 보여주고 순서대로 들어가며, 각 항목의 역할을 한 줄씩 밝힌다",
		},
		{
			ID:         "visualization",
			Name:       "시각화",
			Layer:      "representation",
			Summary:    "구조·관계·크기를 그림으로 보여준다",
			UseWhen:    "텍스트로는 구조와 관계가 잘 보이지 않을 때",
			HowToApply: "요소와 그 사이의 관계를 그림으로 놓고, 그림에서 먼저 읽어야 할 순서를 밝힌다",
		},
		{
			ID:         "state-flow",
			Name:       "상태 변경의 흐름",
			Layer:      "representation",
			Summary:    "상태와 전이 조건을 순서대로 보여준다",
			UseWhen:    "상태가 바뀌는 과정을 설명할 때",
			HowToApply: "각 상태를 이름 붙은 박스로 놓고, 상태가 바뀌는 조건을 화살표로 연결한다",
			Relations:  map[string][]string{"specializes": {"visualization"}},
		},
		{
			ID:         "erd",
			Name:       "ERD",
			Layer:      "representation",
			Summary:    "엔티티와 관계를 그린다",
			UseWhen:    "데이터 모델을 설명할 때",
			HowToApply: "엔티티를 사각형으로 놓고 속성 이름과 키를 적고, 관계를 표기한 선으로 연결한다",
			Relations:  map[string][]string{"specializes": {"visualization"}},
		},
		{
			ID:         "sequence-diagram",
			Name:       "시퀀스 다이어그램",
			Layer:      "representation",
			Summary:    "참여자 간 메시지 순서를 그린다",
			UseWhen:    "시간 순서에 따른 상호작용을 설명할 때",
			HowToApply: "참여자를 위아래로 나란히 놓고, 메시지를 시간 순서대로 화살표로 그린다",
			Relations:  map[string][]string{"specializes": {"visualization"}},
		},
	}
}
