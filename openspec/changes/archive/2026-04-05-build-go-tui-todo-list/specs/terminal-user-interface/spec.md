## ADDED Requirements

### Requirement: The system SHALL render a keyboard-driven todo list interface
시스템은 todo 목록, 현재 선택 상태, 사용 가능한 동작을 보여주는 터미널 인터페이스를 제공해야 합니다. 목록이 비어 있어도 인터페이스는 계속 사용할 수 있어야 하며, 완료된 항목과 미완료 항목은 시각적으로 구분되어야 합니다. This behavior MUST be enforced.

#### Scenario: 빈 목록 상태를 렌더링하는 경우
- **WHEN** 애플리케이션이 todo 항목 없이 시작하면
- **THEN** 인터페이스는 빈 상태 메시지와 생성 및 종료 동작을 표시한다

#### Scenario: 항목이 있는 목록을 렌더링하는 경우
- **WHEN** 애플리케이션이 하나 이상의 todo 항목과 함께 시작하면
- **THEN** 인터페이스는 항목을 표시하고 현재 선택 항목을 강조하며 완료된 항목을 구분해서 보여준다

### Requirement: The system SHALL support keyboard navigation and actions from the main screen
시스템은 메인 목록 화면에서 사용자가 키보드 단축키로 활성 선택을 이동하고 핵심 todo 동작을 실행할 수 있어야 합니다. 지원되는 상호작용 모델에는 이동, 추가, 완료 전환, 삭제, 종료가 포함되어야 합니다. This behavior MUST be enforced.

#### Scenario: 활성 선택을 이동하는 경우
- **WHEN** 여러 항목이 있는 상태에서 사용자가 지원되는 이동 키를 누르면
- **THEN** 인터페이스는 메인 화면을 벗어나지 않고 다음 유효한 항목으로 선택을 이동한다

#### Scenario: 목록 동작을 실행하는 경우
- **WHEN** 사용자가 추가, 완료 전환, 삭제, 종료에 해당하는 지원 키를 누르면
- **THEN** 인터페이스는 해당 작업 흐름을 실행하거나 애플리케이션을 종료한다

### Requirement: The system SHALL provide an input workflow for creating todos
시스템은 터미널 애플리케이션을 벗어나지 않고 새 todo 제목을 입력할 수 있는 전용 입력 모드 또는 프롬프트를 제공해야 합니다. 생성 흐름은 제출과 취소를 모두 지원해야 하며, 이후에는 다시 메인 목록 화면으로 돌아가야 합니다. This behavior MUST be enforced.

#### Scenario: 입력 모드에서 새 todo를 제출하는 경우
- **WHEN** 사용자가 생성 흐름을 열고 유효한 제목을 입력한 뒤 제출을 확정하면
- **THEN** 인터페이스는 메인 목록으로 돌아가 새로 추가된 항목을 보여준다

#### Scenario: todo 생성을 취소하는 경우
- **WHEN** 사용자가 생성 흐름을 연 뒤 제출 전에 취소하면
- **THEN** 인터페이스는 저장된 작업을 변경하지 않고 메인 목록으로 돌아간다

### Requirement: The system SHALL communicate errors and operation feedback in the interface
시스템은 설명 없이 조용히 실패하거나 종료되는 대신, 검증 실패와 저장 오류를 TUI 안에서 보여줘야 합니다. 사용자에게 보이는 피드백은 직전 동작이 성공했는지, 실패했다면 왜 실패했는지를 드러내야 합니다. This behavior MUST be enforced.

#### Scenario: 검증 피드백을 보여주는 경우
- **WHEN** 사용자가 유효하지 않은 todo 제목을 제출하면
- **THEN** 인터페이스는 인라인 검증 메시지를 표시하고 애플리케이션을 계속 실행한다

#### Scenario: 영속화 오류를 보여주는 경우
- **WHEN** 로컬 파일에 접근할 수 없거나 파싱할 수 없어 저장 또는 불러오기가 실패하면
- **THEN** 인터페이스는 사용자에게 실패 상태를 설명하는 오류 메시지를 표시한다
