# ISSUE-0012: Expand dice grammar

- **Status:** open
- **Priority:** P3
- **Area:** engine
- **Depends on:** none
- **Blocks:** none

## Goal

Support mixed dice terms and common tabletop modifiers while keeping the parser deterministic and testable.

## Context

Playtest feedback asks for multiple dice types in one roll (for example `(1d4+1)+(1d10-1)`), implicit `dN` meaning `1dN`, and eventually roll-and-keep or advantage/disadvantage. The current parser handles bounded `NdS+M` and `NdS<=T` only.

## Acceptance

- `d6`, `1d6`, and whitespace-tolerant terms parse.
- Sums of multiple dice terms with independent modifiers parse and total correctly.
- Roll results keep per-term rolls so the log can show breakdowns.
- Invalid input fails with a clear error and never panics.
- Table-driven tests cover precedence, zero/negative bounds, and overflow limits.
- Any advantage/disadvantage syntax is documented in the cartridge and UI help text before implementation.

## Notes

Do not use `eval` or a general expression language. Extend the existing tokenizer with an explicit grammar and fuzz it.
