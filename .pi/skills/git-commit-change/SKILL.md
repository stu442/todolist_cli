---
name: git-commit-change
description: Create a git commit for completed work. Use when the user wants to commit current changes, especially after an OpenSpec archive or implementation step. Enforces Korean commit messages with a conventional prefix such as feat, fix, or refactor.
license: MIT
compatibility: Requires git CLI.
metadata:
  author: project
  version: "1.0"
---

Create a git commit for completed work.

## Goals
- Use a Korean commit message
- Include a conventional prefix such as `feat`, `fix`, `refactor`, `docs`, `test`, `chore`
- Ask for user confirmation before creating the commit
- Be immediately reusable from other skills such as `openspec-archive-change`

## Steps

1. **Inspect git state**

   Run:
   ```bash
   git status --short
   ```

   Summarize what is staged and unstaged.

2. **Choose commit scope and prefix**

   Infer the most appropriate prefix from the change:
   - `feat`: user-facing feature or capability added
   - `fix`: bug fix or behavior correction
   - `refactor`: internal structure improvement without behavior change
   - `docs`: documentation changes
   - `test`: test additions or updates
   - `chore`: maintenance or housekeeping

   If the correct prefix is unclear, ask the user.

3. **Draft a Korean commit message**

   Draft a concise Korean commit message in this format:
   ```
   <prefix>: <한국어 요약>
   ```

   Examples:
   - `feat: 할 일 빠른 추가 기능을 도입한다`
   - `fix: 완료 토글 상태가 저장되지 않는 문제를 수정한다`
   - `refactor: todo 도메인 책임을 재구성한다`
   - `docs: OpenSpec 아카이브 절차를 문서화한다`

   Rules:
   - Message body is optional
   - The summary line must be in Korean
   - Always include one of the approved prefixes
   - Prefer project context over generic wording

4. **Confirm with the user**

   Present:
   - git status summary
   - proposed commit message

   Ask whether to:
   - use the proposed message
   - edit the message
   - cancel the commit

5. **Handle staging if needed**

   If nothing is staged:
   - ask whether to stage the relevant files automatically
   - if the user agrees, stage only the files relevant to the requested change
   - then re-check `git status --short`

6. **Create the commit**

   Run:
   ```bash
   git commit -m "<prefix>: <한국어 요약>"
   ```

   If the commit fails, report the reason clearly and do not hide the failure.

## Output Format

### Success
```markdown
## Commit Complete

**Message:** `<prefix>: <한국어 요약>`

Committed successfully.
```

### Skipped
```markdown
## Commit Skipped

No commit was created.
```

### Failed
```markdown
## Commit Failed

**Message:** `<prefix>: <한국어 요약>`

<failure reason>
```

## Guardrails
- Do not create a commit without explicit user confirmation
- Do not use an English-only summary line
- Do not omit the conventional prefix
- Prefer `refactor` for structural changes without behavior changes
- Prefer `feat` for newly added capabilities
- Prefer `fix` for user-visible defect corrections
- When invoked after OpenSpec archive, prefer archive-related wording in Korean and keep the prefix aligned with the actual nature of the change
