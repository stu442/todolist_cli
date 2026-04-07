# sub-todo-management Specification

## Purpose
상위 todo 아래에 하위 작업을 계층적으로 추가하고 관리한다.

## Requirements
### Requirement: The system SHALL allow creating a sub todo under a selected parent todo
시스템은 사용자가 현재 선택한 루트 todo 아래에 하위 작업을 추가할 수 있는 방법을 제공해야 한다. sub todo는 일반 todo와 동일하게 앞뒤 공백이 제거된 비어 있지 않은 제목을 요구해야 하며, 우선순위가 명시되지 않으면 기본 우선순위를 사용해야 한다. 생성된 sub todo는 선택된 부모 todo의 안정적인 식별자와 연결되어 저장되어야 하고, 생성 직후 부모 아래의 보이는 목록에 반영되어야 한다. sub todo는 다른 sub todo의 자식으로 생성될 수 없어야 한다. This behavior MUST be enforced.

#### Scenario: 선택한 루트 todo 아래에 sub todo를 추가하는 경우
- **WHEN** 사용자가 루트 todo를 선택한 상태에서 유효한 제목 입력으로 sub todo 생성 동작을 완료하면
- **THEN** 시스템은 해당 루트 todo의 식별자에 연결된 새로운 열린 sub todo를 생성하고 부모 바로 아래의 보이는 목록에 반영한다

#### Scenario: 선택한 항목이 sub todo인 경우 하위 생성이 거부되는 경우
- **WHEN** 사용자가 이미 sub todo인 항목을 선택한 상태에서 sub todo 생성 동작을 시도하면
- **THEN** 시스템은 더 깊은 중첩 생성을 허용하지 않고 기존 저장 컬렉션을 변경하지 않는다

### Requirement: The system SHALL preserve parent-child relationships for sub todos
시스템은 sub todo를 로컬 저장소에 저장하고 다시 불러올 때 부모-자식 관계를 유지해야 한다. 기존 데이터 파일처럼 부모 정보가 없는 항목은 루트 todo로 해석되어야 하며, 잘못되었거나 존재하지 않는 부모 식별자를 참조하는 항목 때문에 전체 로드가 실패해서는 안 된다. 보정이 필요한 항목은 사용 가능한 안전한 기본 구조로 복구되어야 한다. This behavior MUST be enforced.

#### Scenario: 부모 관계가 포함된 데이터를 다시 불러오는 경우
- **WHEN** 사용자가 부모 식별자를 가진 sub todo가 저장된 상태에서 애플리케이션을 다시 실행하면
- **THEN** 시스템은 각 sub todo를 원래 부모 todo와 다시 연결해 계층 목록으로 표시한다

#### Scenario: 잘못된 부모 참조가 있는 데이터를 읽는 경우
- **WHEN** 저장 파일에 존재하지 않는 부모 식별자를 참조하는 sub todo가 포함되어 있으면
- **THEN** 시스템은 로드에 실패하지 않고 해당 항목을 안전한 기본 구조로 보정해 계속 사용한다

### Requirement: The system SHALL render sub todos as children of their parent todo in the visible list
시스템은 메인 목록에서 sub todo가 독립 루트 항목처럼 섞여 보이지 않도록, 연결된 부모 todo 바로 아래에 자식 항목으로 표현해야 한다. 부모와 자식은 시각적으로 구분 가능한 계층 단서를 가져야 하며, 사용자의 선택 이동은 이 평탄화된 보이는 순서를 따라 동작해야 한다. This behavior MUST be enforced.

#### Scenario: 부모와 sub todo가 함께 있는 목록을 표시하는 경우
- **WHEN** 시스템이 하나 이상의 sub todo를 가진 루트 todo를 렌더링하면
- **THEN** 각 sub todo는 해당 부모 todo 바로 아래에서 계층이 드러나는 형태로 표시된다

#### Scenario: 계층 목록에서 선택을 이동하는 경우
- **WHEN** 사용자가 부모 todo와 그 아래 sub todo들이 포함된 보이는 목록에서 위아래 이동 키를 누르면
- **THEN** 시스템은 부모와 자식을 포함한 현재 보이는 순서대로 선택을 이동한다
