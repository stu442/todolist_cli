## Why

현재 README의 기본 조작 설명에는 `d` 키가 현재 선택 이슈를 삭제한다고만 적혀 있어, 실제 동작인 삭제 확인 단계와 취소 방법이 드러나지 않습니다. 사용자는 삭제가 즉시 실행되는지, 한 번 더 확인이 필요한지, 취소는 어떻게 하는지 문서만 보고는 알기 어렵기 때문에 삭제 관련 가이드를 보강할 필요가 있습니다.

## What Changes

- README의 기본 조작 항목에서 `d` 키가 삭제 확인을 연다는 점을 명시합니다.
- README에 삭제 확인 흐름과 확인/취소 키를 설명하는 안내를 추가합니다.
- 기존 구현과 동작은 변경하지 않고, 현재 TUI 동작과 문서 설명을 일치시킵니다.

## Capabilities

### New Capabilities
- `user-documentation`: README가 삭제 확인 기반의 삭제 흐름과 취소 방법을 사용자에게 안내한다.

### Modified Capabilities

## Impact

- 사용자 문서: `README.md`
- OpenSpec 변경 문서: `openspec/changes/document-delete-flow/`
- 코드, 저장 포맷, 런타임 동작 변화 없음
