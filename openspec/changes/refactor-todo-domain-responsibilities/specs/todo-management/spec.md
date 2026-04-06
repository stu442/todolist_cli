## ADDED Requirements

### Requirement: The system SHALL keep todo domain responsibilities separable without changing behavior
시스템은 `internal/todo` 패키지의 도메인 구현이 입력 파싱, 값 정규화, 필터 계산, 컬렉션 정렬 및 선택 보정, 태그 표시 유틸리티 책임을 과도하게 하나의 소스 파일에 집중시키지 않고 책임별로 분리 가능한 구조를 유지해야 한다. 이러한 내부 구조 정리는 기존 todo 생성, 상태 전환, 우선순위 변경, 삭제, 필터링, 태그 정규화 동작과 공개 함수 시그니처를 바꾸지 않는 범위에서 이루어져야 한다. This behavior MUST be enforced.

#### Scenario: todo 도메인 파일 구조를 정리하는 경우
- **WHEN** 구현이 `internal/todo` 패키지의 책임을 역할별 파일로 분리하도록 리팩토링되면
- **THEN** 시스템은 입력 파싱, 정규화, 필터링, 컬렉션 조작, 태그 표시 보조 로직을 한 파일에 과도하게 집중시키지 않는 구조를 유지한다

#### Scenario: 내부 구조를 정리해도 기존 todo 동작을 유지하는 경우
- **WHEN** 구현이 책임 분리를 위해 도메인 코드를 여러 파일로 재구성하면
- **THEN** 시스템은 기존의 todo 생성, 상태 전환, 우선순위 순환, 삭제, 필터 계산, 태그 정규화 결과를 계속 동일하게 제공한다
