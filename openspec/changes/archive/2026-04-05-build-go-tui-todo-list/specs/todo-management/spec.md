## ADDED Requirements

### Requirement: The system SHALL persist todo items locally
시스템은 시작 시 로컬 애플리케이션 데이터 파일에서 todo 항목을 불러와야 하며, 변경이 발생하는 동작 이후에는 현재 작업 컬렉션을 해당 파일에 다시 저장해야 합니다. 각 todo 항목에는 세션 간 동일성을 유지하기 위한 안정적인 식별자, 제목, 완료 여부, 그리고 필요한 타임스탬프가 포함되어야 합니다. This behavior MUST be enforced.

#### Scenario: 기존 데이터 파일 없이 시작하는 경우
- **WHEN** 사용자가 todo 데이터 파일이 없는 상태에서 애플리케이션을 처음 실행하면
- **THEN** 시스템은 시작에 실패하지 않고 빈 작업 컬렉션으로 초기화한다

#### Scenario: 기존 todo 데이터가 있는 상태로 시작하는 경우
- **WHEN** 사용자가 유효한 todo 데이터 파일이 있는 상태에서 애플리케이션을 실행하면
- **THEN** 시스템은 저장된 todo 항목을 불러와 TUI에 표시한다

#### Scenario: 변경 동작 이후 저장하는 경우
- **WHEN** 사용자가 todo 항목을 생성하거나 완료 상태를 전환하거나 삭제하면
- **THEN** 시스템은 성공을 알리기 전에 갱신된 작업 컬렉션을 로컬 저장소에 저장한다

### Requirement: The system SHALL allow creating todo items with validated titles
시스템은 터미널 작업 흐름 안에서 새 todo 항목을 생성할 수 있는 방법을 제공해야 합니다. 새 항목은 앞뒤 공백을 제거한 뒤 비어 있지 않은 제목을 요구해야 하며, 생성이 성공하면 저장된 컬렉션에 추가되어야 합니다. This behavior MUST be enforced.

#### Scenario: 유효한 todo 항목을 생성하는 경우
- **WHEN** 사용자가 공백이 아닌 문자를 포함한 제목을 제출하면
- **THEN** 시스템은 새로운 미완료 todo 항목을 생성해 목록에 추가한다

#### Scenario: 빈 todo 제목을 거부하는 경우
- **WHEN** 사용자가 빈 제목이나 공백만 포함한 제목을 제출하면
- **THEN** 시스템은 항목 생성을 거부하고 인터페이스에 검증 피드백을 표시한다

### Requirement: The system SHALL allow updating todo completion state
시스템은 메인 목록 흐름에서 현재 선택된 todo 항목의 완료 상태를 전환할 수 있어야 합니다. 완료 상태 전환은 화면에 보이는 상태와 해당 항목의 저장된 기록을 모두 갱신해야 합니다. This behavior MUST be enforced.

#### Scenario: todo 항목을 완료 처리하는 경우
- **WHEN** 사용자가 미완료 상태의 선택된 항목에 대해 완료 동작을 실행하면
- **THEN** 시스템은 해당 항목을 완료 상태로 표시하고 목록에 갱신된 상태를 반영한다

#### Scenario: 완료된 todo 항목을 다시 미완료로 바꾸는 경우
- **WHEN** 사용자가 완료된 선택 항목에 대해 완료 동작을 실행하면
- **THEN** 시스템은 해당 항목을 미완료 상태로 바꾸고 목록에 갱신된 상태를 반영한다

### Requirement: The system SHALL allow deleting a selected todo item
시스템은 TUI 작업 흐름 안에서 현재 선택된 todo 항목을 컬렉션에서 제거할 수 있어야 합니다. 삭제 후에는 제거된 항목이 목록과 저장소 어디에도 남아 있으면 안 됩니다. This behavior MUST be enforced.

#### Scenario: 선택된 todo를 삭제하는 경우
- **WHEN** 사용자가 todo 항목이 선택된 상태에서 삭제 동작을 실행하면
- **THEN** 시스템은 해당 항목을 제거하고 남아 있는 유효한 목록 위치로 선택 상태를 갱신한다

#### Scenario: 항목이 없을 때 삭제를 시도하는 경우
- **WHEN** 작업 컬렉션이 비어 있는 상태에서 사용자가 삭제 동작을 실행하면
- **THEN** 시스템은 파괴적인 변경을 수행하지 않고 계속 응답 상태를 유지한다
