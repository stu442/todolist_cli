## Why

`internal/todo/todo.go`가 입력 파싱, 정규화, 필터링, 정렬, 태그 포맷, 항목 생성/수정 같은 여러 책임을 한 파일에서 함께 다루고 있어 파일 길이가 600라인을 넘는다. 현재 동작은 유지하면서 도메인 책임을 분리해 변경 영향 범위를 줄이고 `internal/todo` 패키지를 더 읽기 쉽고 유지보수하기 쉬운 구조로 정리할 필요가 있다.

## What Changes

- `internal/todo/todo.go`에서 도메인 타입, 입력 파싱, 필터 처리, 정렬/선택 유틸리티, 태그 포맷 유틸리티를 책임별 파일로 분리한다.
- `internal/todo` 패키지의 공개 함수 시그니처와 현재 todo 동작은 유지한다.
- 리팩토링 이후에도 생성, 상태 전환, 우선순위 변경, 삭제, 필터링, 태그 정규화 동작이 동일하게 검증되도록 테스트를 정리한다.

## Capabilities

### New Capabilities
- None.

### Modified Capabilities
- `todo-management`: 동일한 todo 관리 동작을 유지하면서 내부 도메인 구현을 책임별 모듈로 분리할 수 있도록 구조 요구사항을 명확히 한다.

## Impact

- Affected code: `internal/todo/todo.go`, 신규 `internal/todo/*.go`, 관련 테스트 파일
- APIs: 외부 공개 API 변경 없음
- Dependencies: 추가 의존성 없음
- Systems: todo 도메인 내부 구조와 테스트 유지보수성 개선
