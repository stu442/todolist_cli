## MODIFIED Requirements

### Requirement: The system SHALL render a keyboard-driven todo list interface
시스템은 todo 목록, 현재 선택 상태, 사용 가능한 동작을 보여주는 터미널 인터페이스를 제공해야 합니다. 인터페이스는 제목 영역, 요약 정보, 목록 영역, 상태 메시지, 도움말을 시각적으로 구분된 섹션으로 표현해야 하며, 목록이 비어 있어도 계속 사용할 수 있어야 합니다. 완료된 항목과 미완료 항목은 서로 다른 스타일로 구분되어야 하고, 현재 선택 항목은 한눈에 식별될 만큼 강하게 강조되어야 합니다. This behavior MUST be enforced.

#### Scenario: 빈 목록 상태를 렌더링하는 경우
- **WHEN** 애플리케이션이 todo 항목 없이 시작하면
- **THEN** 인터페이스는 비어 있는 목록 대신 빈 상태 메시지와 생성 동작을 강조한 메인 패널을 표시하고, 상태 및 도움말 영역도 함께 유지한다

#### Scenario: 항목이 있는 목록을 렌더링하는 경우
- **WHEN** 애플리케이션이 하나 이상의 todo 항목과 함께 시작하면
- **THEN** 인터페이스는 제목 및 요약 정보와 함께 항목 목록을 표시하고, 현재 선택 항목을 강하게 강조하며 완료된 항목을 다른 스타일로 구분해서 보여준다

### Requirement: The system SHALL provide an input workflow for creating todos
시스템은 터미널 애플리케이션을 벗어나지 않고 새 todo 제목을 입력할 수 있는 전용 입력 패널을 제공해야 합니다. 생성 흐름은 메인 목록과 시각적으로 구분되어야 하며, 제출과 취소를 모두 지원해야 하고, 이후에는 다시 메인 목록 화면으로 돌아가야 합니다. This behavior MUST be enforced.

#### Scenario: 입력 모드에서 새 todo를 제출하는 경우
- **WHEN** 사용자가 생성 흐름을 열고 유효한 제목을 입력한 뒤 제출을 확정하면
- **THEN** 인터페이스는 입력 패널을 닫고 메인 목록으로 돌아가 새로 추가된 항목을 강조된 상태로 보여준다

#### Scenario: todo 생성을 취소하는 경우
- **WHEN** 사용자가 생성 흐름을 연 뒤 제출 전에 취소하면
- **THEN** 인터페이스는 저장된 작업을 변경하지 않고 입력 패널을 닫은 뒤 메인 목록으로 돌아간다

### Requirement: The system SHALL communicate errors and operation feedback in the interface
시스템은 설명 없이 조용히 실패하거나 종료되는 대신, 검증 실패와 저장 오류를 TUI 안에서 보여줘야 합니다. 사용자에게 보이는 피드백은 전용 상태 영역 또는 그와 동등한 시각적으로 구분된 표면에 렌더링되어야 하며, 직전 동작이 성공했는지 실패했다면 왜 실패했는지를 즉시 드러내야 합니다. This behavior MUST be enforced.

#### Scenario: 검증 피드백을 보여주는 경우
- **WHEN** 사용자가 유효하지 않은 todo 제목을 제출하면
- **THEN** 인터페이스는 오류로 인식 가능한 스타일의 상태 메시지를 표시하고 애플리케이션을 계속 실행한다

#### Scenario: 영속화 오류를 보여주는 경우
- **WHEN** 로컬 파일에 접근할 수 없거나 파싱할 수 없어 저장 또는 불러오기가 실패하면
- **THEN** 인터페이스는 사용자에게 실패 상태를 설명하는 오류 메시지를 시각적으로 구분된 상태 영역에 표시한다

## ADDED Requirements

### Requirement: The system SHALL adapt visual density to terminal width
시스템은 터미널 폭이 좁아져도 핵심 정보가 깨지지 않도록 시각 표현 밀도를 조절해야 합니다. 좁은 폭에서는 패딩, 장식, 요약 정보, 도움말 문구를 축약할 수 있어야 하지만, 현재 선택 상태와 핵심 조작 방법은 계속 식별 가능해야 합니다. This behavior MUST be enforced.

#### Scenario: 넓은 터미널에서 실행하는 경우
- **WHEN** 애플리케이션이 장식 요소와 보조 정보를 충분히 표시할 수 있는 폭에서 렌더링되면
- **THEN** 인터페이스는 제목, 요약, 목록, 상태, 도움말을 풍부한 스타일로 모두 보여준다

#### Scenario: 좁은 터미널에서 실행하는 경우
- **WHEN** 애플리케이션이 패널 장식과 긴 도움말을 모두 유지하기 어려운 좁은 폭에서 렌더링되면
- **THEN** 인터페이스는 장식과 보조 문구를 축약하더라도 목록, 선택 강조, 상태 메시지, 핵심 키 안내는 계속 표시한다
