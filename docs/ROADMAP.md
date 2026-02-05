# ROADMAP

## v0.1.0 (Foundation)
- wizard: create profile from baseURL
- auth: bearer token stored separately (chmod 600) + env override
- fetch/call: basic HTTP requests + pretty JSON output
- profile: list/show/set/rm/path
- doctor: environment checklist + fix hints
- explain: last run receipts
- ANSI tags + spinner (auto when TTY)

## v0.2.0 (Smarter)
- API type hints (OpenAPI/GraphQL heuristics)
- Better watch: capture + diff content
- Better error mapping (401/403/429) with actions

## v0.3.0 (Distribution)
- GoReleaser
- Homebrew tap + formula
