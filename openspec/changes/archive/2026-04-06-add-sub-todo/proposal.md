## Why

현재 이슈는 한 단계 목록만 지원해서 큰 작업을 더 작은 실행 단위로 나누어 관리하기 어렵습니다. 상위 todo 아래에 sub todo를 둘 수 있으면 작업 분해와 진행 상황 확인이 쉬워져, 실제 사용 흐름에 더 잘 맞는 로컬 이슈 트래커가 됩니다.

## What Changes

- 선택한 todo 아래에 sub todo를 생성할 수 있는 기능을 추가합니다.
- sub todo가 상위 todo와 연결된 구조로 저장되고, 앱 재시작 후에도 유지되도록 데이터 모델과 저장 포맷을 확장합니다.
- 메인 TUI 목록에서 상위 todo와 sub todo의 관계가 드러나도록 계층 표현을 추가합니다.
- sub todo도 제목 검증, 상태 전환, 선택 이동 같은 기본 상호작용 안에서 일관되게 다룰 수 있도록 동작 규칙을 정의합니다.
- 상위 todo와 sub todo의 삭제/표시 규칙을 명확히 정의해 예기치 않은 데이터 손실이나 탐색 혼란을 줄입니다.

## Capabilities

### New Capabilities
- `sub-todo-management`: 상위 todo 아래에 sub todo를 생성, 저장, 표시, 탐색, 상태 관리하는 동작을 정의합니다.

### Modified Capabilities
- `todo-management`: todo 컬렉션 저장 구조와 선택/삭제/상태 전환 규칙이 sub todo를 포함하도록 요구사항을 확장합니다.
- `terminal-user-interface`: 메인 목록과 입력 흐름이 sub todo의 계층 구조와 관련 동작을 표현하도록 요구사항을 확장합니다.

## Impact

- `internal/todo`: Task 모델, 생성/정렬/선택/삭제/상태 전환 로직에 부모-자식 관계 처리가 추가됩니다.
- `internal/storage`: JSON 저장/복원 시 sub todo 구조를 읽고 쓰는 호환성 처리가 필요합니다.
- `internal/tui`: 목록 렌더링, 키 입력 처리, 상태 메시지, 입력 흐름에 sub todo UX가 반영됩니다.
- `README.md`: sub todo 사용 방법과 키 조작 안내가 업데이트됩니다.
