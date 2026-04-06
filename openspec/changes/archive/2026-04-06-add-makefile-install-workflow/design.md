## Context

현재 프로젝트는 Go 애플리케이션을 `go run ./cmd/todo` 또는 수동 `go build`로 실행할 수 있지만, 반복되는 로컬 설치 작업을 표준화하는 엔트리포인트가 없다. 사용자는 Homebrew 같은 배포 체계보다 혼자 사용하는 환경에서 빠르게 설치·업데이트할 수 있는 단순한 워크플로우를 원한다. 따라서 기존 애플리케이션 구조를 건드리지 않고, 프로젝트 루트에서 실행 가능한 `Makefile`과 문서만으로 로컬 사용성을 개선하는 것이 적절하다.

## Goals / Non-Goals

**Goals:**
- `make build`, `make run`, `make install`, `make update`, `make uninstall` 명령으로 주요 로컬 작업을 일관되게 제공한다.
- 설치 결과물이 사용자가 PATH에 추가하기 쉬운 디렉터리(기본값 `$(HOME)/.local/bin`)에 `todo` 이름으로 배치되도록 한다.
- README에 최초 설치, PATH 설정, 업데이트, 제거 절차를 명확히 문서화한다.
- 기존 TUI 실행 방식과 데이터 저장 동작은 그대로 유지한다.

**Non-Goals:**
- Homebrew formula, tap, 릴리즈 자동화 같은 외부 배포 체계를 도입하지 않는다.
- 다중 플랫폼 패키징이나 버전 플래그 같은 배포 확장 기능은 이번 변경 범위에 포함하지 않는다.
- 애플리케이션 런타임 기능이나 TUI 상호작용은 수정하지 않는다.

## Decisions

### 1. 로컬 자동화 수단으로 Makefile을 채택한다
- 이유: 현재 요구는 혼자 사용하는 개발/실행 자동화이며, 배포 생태계 관리보다 반복 명령 단순화가 중요하다.
- 대안 검토:
  - shell script: 가능하지만 표준 타깃 구조와 `make <target>` 사용성이 떨어진다.
  - Homebrew: 설치 경험은 좋지만 혼자 쓰기엔 formula/tap 관리 비용이 과하다.

### 2. `install`은 곧바로 설치 경로에 빌드한다
- 이유: 중간 산출물을 옮기는 단계 없이 `go build -o $(INSTALL_DIR)/todo ./cmd/todo`로 처리하면 구현이 단순하고 `update`도 `install` 재사용으로 해결된다.
- 대안 검토:
  - 루트에 먼저 빌드 후 이동: 파일 이동과 정리 책임이 추가된다.
  - `go install`: GOPATH/GOBIN 환경에 의존해 문서 설명이 분산될 수 있다.

### 3. 설치 경로는 기본적으로 `$(HOME)/.local/bin`을 사용한다
- 이유: 사용자 로컬 바이너리 경로로 널리 쓰이며, 프로젝트 전용 설치 위치를 README에서 쉽게 설명할 수 있다.
- 대안 검토:
  - `/usr/local/bin`: 관리자 권한이 필요할 수 있다.
  - `$(HOME)/go/bin`: Go 사용자에게는 익숙하지만 일반적인 로컬 명령 경로로 문서화하기엔 프로젝트 의존성이 더 강하다.

### 4. README에 PATH 설정과 업데이트 절차를 함께 문서화한다
- 이유: `make install`만 추가하면 끝나는 것이 아니라, 실제로 `todo` 명령으로 실행하려면 PATH 설정이 필요하다. 혼자 쓰는 환경에서는 문서가 곧 운영 절차다.
- 대안 검토:
  - Makefile만 제공: 첫 실행 성공률이 낮아질 수 있다.
  - 별도 설치 문서 추가: 규모 대비 문서가 분산된다.

## Risks / Trade-offs

- [사용자 shell PATH에 `~/.local/bin`이 없을 수 있음] → README에 zsh/bash 예시와 확인 명령(`which todo`)을 함께 제공한다.
- [설치 경로를 하드코딩하면 사용자 환경별 커스터마이징이 어려울 수 있음] → Makefile 변수(`INSTALL_DIR`)를 노출해 필요 시 오버라이드 가능하게 설계한다.
- [Makefile 명령이 macOS/Linux shell 차이에 민감할 수 있음] → POSIX 범위의 단순한 `mkdir`, `rm`, `go build`, `chmod`만 사용한다.
- [런타임 기능이 아니어서 spec 범위가 과해 보일 수 있음] → 로컬 CLI 설치 워크플로우를 별도 capability로 정의해 변경 의도를 명확히 분리한다.
