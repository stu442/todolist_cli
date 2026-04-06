## Why

현재 애플리케이션은 `go run ./cmd/todo` 또는 수동 `go build` 중심으로 실행해야 해서, 혼자 로컬에서 자주 설치·재설치·업데이트하기에 반복 작업이 번거롭다. 간단한 명령으로 빌드, 설치, 실행, 제거를 일관되게 처리할 수 있는 로컬 개발/사용 워크플로우가 필요하다.

## What Changes

- 프로젝트 루트에 `Makefile`을 추가해 `build`, `run`, `install`, `update`, `uninstall` 같은 반복 작업을 단일 명령으로 실행할 수 있게 한다.
- 로컬 설치 대상 경로를 명확히 정의하고, 설치 시 `todo` 실행 파일이 해당 경로에 생성되도록 한다.
- 혼자 사용하는 환경에서 필요한 PATH 안내와 설치/업데이트 절차를 README에 문서화한다.
- 기존 TUI 동작과 데이터 저장 방식은 변경하지 않는다.

## Capabilities

### New Capabilities
- `local-cli-installation`: Makefile 기반으로 로컬에서 `todo` 바이너리를 빌드, 설치, 업데이트, 제거하는 워크플로우를 제공한다.

### Modified Capabilities
- None.

## Impact

- Affected code: `Makefile` 신규 추가, `README.md` 설치/업데이트 문서 보강
- Affected systems: 로컬 개발 및 실행 환경, 사용자 shell PATH 설정
- Dependencies: 기존 Go toolchain 사용, 새 런타임 의존성 추가 없음
