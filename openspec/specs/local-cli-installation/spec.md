# local-cli-installation Specification

## Purpose
Makefile 기반 로컬 CLI 설치 및 업데이트 워크플로우를 제공한다.

## Requirements
### Requirement: The system SHALL provide a Makefile-based local CLI workflow
시스템은 프로젝트 루트에서 반복적인 로컬 사용 작업을 표준화할 수 있도록 `Makefile` 기반 명령 집합을 제공해야 한다. 최소한 `build`, `run`, `install`, `update`, `uninstall` 타깃이 있어야 하며, 각 타깃은 현재 Go 애플리케이션 구조(`./cmd/todo`)를 기준으로 일관되게 동작해야 한다. This behavior MUST be enforced.

#### Scenario: 로컬 빌드를 실행하는 경우
- **WHEN** 사용자가 프로젝트 루트에서 `make build`를 실행하면
- **THEN** 시스템은 `./cmd/todo`를 기준으로 `todo` 실행 파일을 빌드한다

#### Scenario: 개발용 실행을 수행하는 경우
- **WHEN** 사용자가 프로젝트 루트에서 `make run`을 실행하면
- **THEN** 시스템은 현재 소스 기준으로 애플리케이션을 즉시 실행한다

#### Scenario: 설치 후 명령어로 실행할 수 있도록 준비하는 경우
- **WHEN** 사용자가 프로젝트 루트에서 `make install`을 실행하면
- **THEN** 시스템은 로컬 설치 경로에 `todo` 실행 파일을 생성하고 실행 가능 상태로 둔다

#### Scenario: 업데이트를 수행하는 경우
- **WHEN** 사용자가 기존 설치 이후 최신 로컬 코드로 `make update`를 실행하면
- **THEN** 시스템은 별도 수동 정리 없이 설치된 `todo` 실행 파일을 최신 빌드 결과로 갱신한다

#### Scenario: 설치를 제거하는 경우
- **WHEN** 사용자가 프로젝트 루트에서 `make uninstall`을 실행하면
- **THEN** 시스템은 로컬 설치 경로의 `todo` 실행 파일을 제거한다

### Requirement: The system SHALL document the local installation and update workflow
시스템은 혼자 사용하는 로컬 환경에서도 `todo` 명령을 바로 사용할 수 있도록 설치, PATH 설정, 업데이트, 제거 절차를 README에 문서화해야 한다. 문서는 기본 설치 경로와 shell 설정 예시를 포함해야 하며, 사용자가 설치 성공 여부를 직접 확인할 수 있는 방법도 안내해야 한다. This behavior MUST be enforced.

#### Scenario: 처음 설치 절차를 확인하는 경우
- **WHEN** 사용자가 README의 설치 안내를 읽으면
- **THEN** 문서는 `make install` 실행 방법과 기본 설치 경로를 설명한다

#### Scenario: PATH 설정이 필요한 경우
- **WHEN** 사용자의 shell 환경에 설치 경로가 PATH에 포함되어 있지 않으면
- **THEN** 문서는 zsh 또는 bash에서 PATH를 추가하는 예시를 제공한다

#### Scenario: 설치 성공 여부를 확인하는 경우
- **WHEN** 사용자가 README의 설치 검증 단계를 따르면
- **THEN** 문서는 `which todo` 또는 `todo` 실행처럼 설치 결과를 확인할 수 있는 방법을 안내한다

#### Scenario: 업데이트 또는 제거 방법을 확인하는 경우
- **WHEN** 사용자가 설치 이후 README를 다시 확인하면
- **THEN** 문서는 `make update`와 `make uninstall` 사용 방법을 안내한다
