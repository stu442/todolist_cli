# AGENTS.md

## Development Principles
- This project is developed using **SDD (Spec-Driven Development)**.
- All changes should follow an **OpenSpec-based** workflow, including proposal, specification, task breakdown, and implementation.
- Design and implementation should prioritize the following principles:
  - **SOLID**
  - **KISS**
  - **DRY**

## Working Process
- Clarify the spec and change intent before implementation.
- Implement in small, spec-aligned increments.
- Avoid unnecessary abstraction, duplicated code, and excessive complexity.
- Preserve clear structure and separation of responsibilities when making changes.

## Response Language
- Please respond in **Korean whenever possible**.
- However, code, identifiers, library names, and standard technical terms may remain in English when appropriate.

## Implementation Checklist
- Does the implementation match the spec?
- Are responsibilities and dependency directions appropriate?
- Is any logic unnecessarily duplicated?
- Is this the simplest solution that works?
- Is the result easy to maintain and extend?
- If a single file exceeds 600 lines, treat it as likely having too many responsibilities and consider refactoring.
- Before performing such a refactor, ask the user for their opinion and confirmation.
