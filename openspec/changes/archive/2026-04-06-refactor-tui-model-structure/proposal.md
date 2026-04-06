## Why

`internal/tui/model.go`에 상태 모델, 테마 타입, 렌더링 로직, 포맷 유틸리티가 함께 모여 있어 파일 길이가 과도하게 커졌고 변경 영향 범위를 빠르게 파악하기 어렵다. 동작은 유지한 채 책임을 분리해 TUI 코드를 더 읽기 쉽고 유지보수하기 쉬운 구조로 정리할 필요가 있다.

## What Changes

- `internal/tui/model.go`에서 상태 관리, 테마, 렌더링, 포맷 유틸리티 책임을 분리한다.
- TUI 관련 타입 선언을 역할별 파일로 이동해 파일 크기와 탐색 비용을 줄인다.
- 기존 키보드 동작, 렌더링 결과, 입력 흐름, 상태 메시지 동작은 유지한다.
- 리팩토링 이후에도 테스트가 동일한 동작을 검증하도록 정리한다.

## Capabilities

### New Capabilities
- None.

### Modified Capabilities
- `terminal-user-interface`: 동일한 TUI 동작을 유지하면서 내부 구현을 책임별 모듈로 분리할 수 있도록 구조 요구사항을 명확히 한다.

## Impact

- Affected code: `internal/tui/model.go`, 신규 `internal/tui/*.go`, 관련 테스트 파일
- APIs: 외부 공개 API 변경 없음
- Dependencies: 추가 의존성 없음
- Systems: 터미널 UI 내부 구조와 테스트 유지보수성 개선
