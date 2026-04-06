## ADDED Requirements

### Requirement: The system SHALL allow quickly updating the priority of a selected todo item
시스템은 메인 목록 흐름에서 현재 선택된 보이는 이슈 항목의 우선순위를 빠르게 변경할 수 있어야 한다. 우선순위 변경은 저장된 항목의 `Priority`와 `UpdatedAt`을 함께 갱신해야 하며, 변경 직후 기본 정렬 규칙을 다시 적용해야 한다. 현재 필터가 활성화된 경우에도 시스템은 같은 항목을 안정적으로 식별해 변경해야 한다. This behavior MUST be enforced.

#### Scenario: 선택한 이슈의 우선순위를 순환 변경하는 경우
- **WHEN** 사용자가 선택된 열린 또는 닫힌 이슈에 대해 우선순위 변경 동작을 실행하면
- **THEN** 시스템은 해당 이슈의 우선순위를 정의된 다음 값으로 변경하고 갱신된 정렬 결과에 반영한다

#### Scenario: 우선순위 변경 후 같은 항목을 다시 찾는 경우
- **WHEN** 우선순위 변경으로 인해 해당 이슈의 정렬 위치가 바뀌면
- **THEN** 시스템은 갱신된 컬렉션 안에서 같은 이슈를 안정적으로 식별할 수 있어야 한다

#### Scenario: 보이는 항목이 없을 때 우선순위 변경을 시도하는 경우
- **WHEN** 현재 보이는 이슈가 하나도 없는 상태에서 사용자가 우선순위 변경 동작을 실행하면
- **THEN** 시스템은 저장된 컬렉션을 변경하지 않고 계속 응답 상태를 유지한다
