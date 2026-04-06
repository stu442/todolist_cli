## Context

이 프로젝트는 빈 저장소에서 시작하므로, 이번 변경은 제품 동작과 첫 애플리케이션 구조를 함께 정의합니다. 목표 제품은 Go로 구현한 키보드 중심 터미널 todo 리스트이며, 외부 서비스 없이 로컬에 데이터를 저장합니다.

초기 버전은 빠르게 구현할 수 있을 만큼 단순해야 하지만, 금방 버릴 구조가 되어서는 안 됩니다. 애플리케이션은 독립 실행형 CLI 프로그램으로 동작해야 하고, 실행 간 작업을 유지해야 하며, 일반적인 조작을 터미널을 벗어나지 않고 처리할 수 있어야 합니다.

## Goals / Non-Goals

**Goals:**
- Go로 작성된 1인용 터미널 todo 애플리케이션을 제공합니다.
- 하나의 상호작용 흐름 안에서 todo 조회, 생성, 완료 처리, 삭제를 지원합니다.
- 예측 가능한 시작 및 저장 동작으로 todo 데이터를 로컬에 영속 저장합니다.
- 빠른 반복 개발이 가능하고 이후 편집, 필터, 마감일 같은 확장도 수용할 수 있을 만큼 단순한 구조를 유지합니다.

**Non-Goals:**
- 다중 사용자 동기화, 클라우드 저장소, 원격 API는 범위에 포함하지 않습니다.
- 태그, 프로젝트, 리마인더, 마감일 같은 복잡한 작업 메타데이터는 포함하지 않습니다.
- 핵심 todo 흐름을 넘어서는 마우스 상호작용이나 다중 패널 전체 화면 대시보드는 포함하지 않습니다.
- 아직 배포된 앱이 없으므로 기존 저장 형식과의 하위 호환성은 고려하지 않습니다.

## Decisions

### Use Bubble Tea-based TUI architecture

애플리케이션은 update/render 루프를 중심으로 하는 Go TUI 프레임워크를 사용하며, 기본 선택지는 Bubble Tea로 하고 목록과 스타일링에는 필요 시 Charm 생태계 라이브러리를 함께 사용합니다.

Rationale:
- 키보드 중심 상호작용 모델과 직접 잘 맞습니다.
- 입력 처리, 상태 갱신, 렌더링을 하나의 일관된 구조 안에서 다룰 수 있습니다.
- 저수준 터미널 제어를 직접 구현하지 않고도 안정적으로 인터랙티브한 Go 터미널 앱을 만들 수 있습니다.

Alternatives considered:
- `tview`: 위젯 기반으로 빠르게 만들 수 있지만, 다듬어진 이벤트 중심 상호작용 모델을 만들기에는 유연성이 떨어집니다.
- Raw `termios`/ANSI handling: 의존성은 가장 적지만, 초기 버전에서 얻는 가치에 비해 구현과 유지보수 비용이 큽니다.

### Separate domain state, storage, and UI packages

코드는 다음처럼 분리합니다:
- `cmd/todo`: CLI entrypoint and startup wiring.
- `internal/todo`: task model and domain operations.
- `internal/storage`: file-backed repository for load/save behavior.
- `internal/tui`: Bubble Tea model, key handling, view rendering, and mode transitions.

Rationale:
- UI 결정이 영속화 로직으로 새어 나가는 것을 막습니다.
- 터미널 렌더링 없이도 도메인 동작을 테스트할 수 있습니다.
- 이후 저장 방식이나 UI가 바뀌더라도 전체 앱을 다시 쓰지 않도록 경계를 만듭니다.

Alternatives considered:
- Single-package application: 처음에는 단순하지만 상호작용 로직이 커지면 테스트와 확장이 빠르게 어려워집니다.

### Persist tasks as JSON in a user-local application file

작업은 Go 표준 라이브러리의 경로 헬퍼를 사용해 찾은 사용자별 config 또는 data 디렉터리 아래 애플리케이션 전용 파일에 JSON으로 저장합니다. 각 작업 레코드에는 안정적인 ID, 제목, 완료 여부, 정렬 및 영속화에 필요한 타임스탬프를 포함합니다.

Rationale:
- JSON은 사람이 직접 확인하고 디버깅하거나 테스트하기 쉽습니다.
- 로컬 파일 방식은 외부 의존성을 피하면서 1인용 범위에 잘 맞습니다.
- 사용자 애플리케이션 디렉터리를 사용하면 현재 작업 디렉터리에 앱이 묶이지 않습니다.

Alternatives considered:
- SQLite: 이후 복잡성이 커질 때는 더 강력하지만, 초기 범위에는 불필요합니다.
- Plain text or CSV: ID와 메타데이터가 필요해지는 시점부터 너무 제한적입니다.

### Use a single primary screen with transient input mode

기본 사용자 경험은 하나의 메인 목록 화면입니다. 사용자는 이동 키로 목록을 탐색하고, 입력 모드에 들어가 새 todo를 추가한 뒤, 생성 성공 또는 취소 후 다시 목록으로 돌아옵니다. 삭제 같은 파괴적 동작은 상태 영역에 분명한 피드백 메시지를 표시해야 합니다.

Rationale:
- 단일 화면 모델은 학습 비용이 낮습니다.
- 가장 자주 쓰는 동작에서 불필요한 화면 이동을 줄입니다.
- 초기 릴리스에서 상태 복잡도를 제한할 수 있습니다.

Alternatives considered:
- Multi-screen flows for list/create/detail: 역할 분리는 더 명확하지만 상호작용이 느려지고 화면 전환 복잡도가 커집니다.

### Save after each mutating action with atomic file replacement

생성, 완료 전환, 삭제 동작은 즉시 디스크 쓰기를 발생시켜야 합니다. 가능한 경우 임시 파일에 먼저 쓴 뒤 rename 하는 방식으로 부분 쓰기 때문에 저장소가 손상되지 않도록 합니다.

Rationale:
- 사용자가 저장 명령을 따로 하지 않았다는 이유로 데이터를 잃어서는 안 됩니다.
- 즉시 영속화는 사용자 입장에서도 이해하기 쉽고 검증 시나리오도 단순하게 만듭니다.

Alternatives considered:
- Save on exit only: 단순하지만 비정상 종료에 너무 취약합니다.
- Periodic autosave: 이 범위에서는 UX 이점 없이 타이머 복잡도만 추가합니다.

## Risks / Trade-offs

- [프레임워크 결합] Bubble Tea가 이벤트 모델과 렌더링 방식을 강하게 규정합니다. → Mitigation: 도메인과 저장소 패키지를 독립적으로 유지해 이후 UI 재작성 범위를 제한합니다.
- [터미널 호환성 차이] 터미널마다 폭 계산이나 키 시퀀스 해석이 다를 수 있습니다. → Mitigation: 레이아웃을 단순하게 유지하고, 널리 지원되는 키 바인딩만 사용하며, 취약한 커서 트릭은 피합니다.
- [로컬 파일 손상 또는 권한 문제] 파일 기반 저장은 시작 시나 저장 시 실패할 수 있습니다. → Mitigation: 누락된 파일은 깨끗하게 초기화하고, atomic write를 사용하며, 오류를 UI 상태 영역에 표시합니다.
- [기능 확장 압력] 이후 편집, 필터, 정렬 기능 요구가 빠르게 생길 수 있습니다. → Mitigation: 지금은 최소한의 작업 모델만 정의하고, 패키지 구조에 확장 지점을 남겨둡니다.

## Migration Plan

이번 변경은 신규 구축이므로 운영 마이그레이션 경로는 없습니다. 구현 시에는 다음을 수행합니다:

1. Go 모듈을 초기화하고 필요한 TUI 의존성을 추가합니다.
2. 첫 실행 시 저장 경로가 없으면 생성합니다.
3. 기존 데이터 파일이 없으면 빈 작업 컬렉션으로 시작합니다.
4. 업그레이드나 롤백용 데이터 마이그레이션 없이 CLI 바이너리를 배포합니다.

배포 전에 변경을 되돌린다면 바이너리 제거만으로 충분합니다. 로컬에서 생성된 작업 파일은 디스크에 남을 수 있지만 공유 시스템 상태에는 속하지 않습니다.

## Open Questions

- 첫 릴리스에서 Vim 스타일 키(`j`/`k`)와 방향키를 모두 지원할지, 아니면 방향키만 지원할지?
- 삭제는 즉시 수행할지, 아니면 확인 키 시퀀스를 요구할지?
- 완료된 작업은 현재 위치에 둘지, 완료 전환 후 목록 아래로 보낼지?
