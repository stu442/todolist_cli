# ai-friendly-issue-capture Specification

## Purpose
AI와 사람이 함께 쓰기 쉬운 한 줄 입력 형식으로 이슈를 빠르게 생성한다.

## Requirements
### Requirement: The system SHALL accept AI-friendly single-line issue input
시스템은 사용자가 직접 입력하거나 AI가 생성해 붙여 넣기 쉬운 한 줄 이슈 입력 형식을 지원해야 한다. 입력 문자열은 제목만 포함한 단순 형식과, 제목 앞에 우선순위 토큰을 포함한 경량 형식을 모두 허용해야 하며, 해석 결과는 생성될 이슈의 제목과 우선순위로 일관되게 변환되어야 한다. This behavior MUST be enforced.

#### Scenario: 우선순위 토큰이 포함된 입력을 해석하는 경우
- **WHEN** 사용자가 `high 로그인 버그 수정`, `p1 로그인 버그 수정`, `[low] 문서 정리`처럼 지원되는 우선순위 토큰으로 시작하는 한 줄 입력을 제출하면
- **THEN** 시스템은 토큰을 우선순위로 해석하고 나머지 문자열을 제목으로 저장한다

#### Scenario: 우선순위 토큰이 없는 입력을 해석하는 경우
- **WHEN** 사용자가 제목만 포함한 일반 한 줄 입력을 제출하면
- **THEN** 시스템은 기본 우선순위를 적용해 새 이슈를 생성한다

#### Scenario: 인식할 수 없는 접두어가 포함된 입력을 처리하는 경우
- **WHEN** 사용자가 지원되지 않는 접두어나 모호한 표현으로 시작하는 입력을 제출하면
- **THEN** 시스템은 알려진 우선순위 토큰만 해석하고, 그 외 텍스트는 제목의 일부로 보존한다

### Requirement: The system SHALL communicate parsed issue metadata after quick capture
시스템은 빠른 입력이 성공했을 때 실제로 적용된 제목과 우선순위를 사용자가 즉시 확인할 수 있도록 피드백을 제공해야 한다. 이 피드백은 입력이 규칙대로 해석되었는지 확인하는 용도로 사용 가능해야 한다. This behavior MUST be enforced.

#### Scenario: 빠른 입력으로 high 우선순위 이슈를 생성하는 경우
- **WHEN** 사용자가 우선순위 토큰을 포함한 한 줄 입력으로 이슈를 생성하면
- **THEN** 시스템은 성공 메시지나 상태 영역에 생성된 제목과 적용된 우선순위를 함께 표시한다

#### Scenario: 기본 우선순위가 적용되는 경우
- **WHEN** 사용자가 우선순위 토큰 없이 이슈를 생성하면
- **THEN** 시스템은 기본 우선순위가 적용되었음을 사용자가 확인할 수 있는 피드백을 제공한다
