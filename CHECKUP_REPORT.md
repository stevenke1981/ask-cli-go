# Project Checkup Report

Date: 2026-07-10
Baseline: `origin/master` at `13b9b02` (`Harden ChatGPT web bridge`)

## 1. Executive Summary

`ask-cli-go` is the active multi-provider successor to the earlier ChatGPT-only snapshot. Its ChatGPT web bridge, direct API mode, Gemini OAuth client, Grok client, and OpenAI-compatible bridge are all present, and the baseline Windows test suite passes across 13 packages. The highest-priority gaps are repository hygiene (tracked local runtime/index/coverage artifacts) and the absence of reproducible CI/release builds. Module metadata is also not tidy, while legacy TODO and acceptance documents understate the implemented Rod backend and existing tests.

Initial issue count: **2 High / 5 Medium / 3 Low**.

## 2. Project Map

- `cmd/ask`: CLI entry point.
- `internal/cli`: Cobra commands, provider/backend dispatch, authentication, extension setup.
- `internal/app`: paths, output, prompt/session/token persistence, extension discovery.
- `internal/chatgpt`, `internal/gemini`, `internal/grok`, `internal/grokauth`: provider clients and authentication.
- `internal/webbridge`, `extension/chatgpt-bridge`: regular-Chrome ChatGPT bridge.
- `internal/apibridge`: OpenAI-compatible provider bridge.
- `internal/browser`: Rod implementation and Chromedp stub.
- `internal/profile`, `internal/platform`, `internal/webauth`: platform/profile/browser authorization support.
- Root planning and acceptance documents describe the original ChatGPT phases and later multi-provider work.

CBM inventory: 94 files, 502 extracted symbols, 1,679 relationships.

## 3. Context Audit

- No repository-local `AGENTS.md`, `CLAUDE.md`, or `TEAM.md` was found.
- `README.md` accurately describes the newer multi-provider architecture and must remain authoritative.
- `todos.md` and `acceptance_report.md` are stale: they still describe the Rod backend as a stub and tests as absent even though the implementation and test files exist.
- Local runtime/index data and generated coverage files are committed alongside source code.

## 4. Skill Audit

- No project-local skill bundle was found.
- The global `checkup` workflow applies to repository hygiene and verification.
- No new project-specific skill is needed for this focused integration.

## 5. MCP Audit

- No project MCP server configuration was found.
- The committed `.codebase-memory/graph.db.zst` restored as an empty graph (0 files / 0 symbols), while a clean full scan found 94 files and 502 symbols. The persisted artifact is therefore stale and misleading.
- `.opencode/` and the literal `${PROJECT_ROOT}/.opencode/` tree contain runtime databases/index state, not durable source configuration.

## 6. Hook / Script Audit

- No project hooks or GitHub Actions workflows were found.
- `Makefile` provides local format, vet, test, build, and cross-build targets.
- `build-all` does not force `CGO_ENABLED=0`, which makes cross-compilation less deterministic.
- The `clean` target uses Unix `rm` commands and is not PowerShell-native.

## 7. Permission Audit

- No Codex/OpenCode permission policy is committed.
- Authentication/token files are created at runtime and must remain outside Git.
- No secret values were read or printed during this audit.

## 8. Project Isolation Audit

Tracked generated/local state:

- `.codebase-memory/`
- `.opencode/`
- `${PROJECT_ROOT}/.opencode/`
- `coverage`, `app_cov`, `$covPath`

These files should be removed from the Git index while remaining untouched on disk, then covered by `.gitignore`.

## 9. Build/Test Audit

Baseline on Windows amd64 with Go 1.26.2:

- `go vet ./...`: pass.
- `go test ./... -count=1 -cover`: pass across 13 packages.
- `go mod tidy -diff`: fails because direct dependencies are marked indirect and required transitive checksums are missing.
- Existing high coverage areas include `internal/webauth` (92.0%), `internal/webbridge` (75.7%), and `internal/apibridge` (74.8%).
- `internal/browser` and `cmd/ask` remain at 0% statement coverage.

## 10. Recommended Actions

### High

1. Untrack local runtime/index/coverage artifacts and add durable ignore rules.
2. Add Windows/Linux CI plus deterministic Windows, Linux, and macOS release artifact builds with checksums.

### Medium

1. Run `go mod tidy` and verify the normalized module files in CI.
2. Add path helper and root CLI help tests without replacing newer provider tests.
3. Update legacy TODO/acceptance status to match implemented Rod and current automated tests.
4. Force `CGO_ENABLED=0` for cross-platform release builds.
5. Document developer verification and release artifacts without replacing the current multi-provider README.

### Low

1. Implement or explicitly retire the Chromedp stub.
2. Add browser helper tests and authenticated E2E coverage when a stable test account is available.
3. Revisit Windows token-at-rest protections separately from this repository-hygiene change.

## 11. Safe Patch Plan

1. Extend `.gitignore`, then use `git rm --cached` only for the exact tracked artifact paths; preserve all on-disk files.
2. Run `go mod tidy`.
3. Add path and CLI help tests adapted to the multi-provider root command.
4. Add CI/release workflow and make cross-build flags deterministic.
5. Append development/release guidance to the existing README and synchronize legacy status documents.
6. Run format, tidy diff, vet, full tests, three-platform release builds, and binary header/hash checks.
7. Review the explicit diff, commit on the PR branch, push, and open a draft PR against `master`.

## 12. Remediation Status

Completed on branch `agent/integrate-checkup-ci-release`:

- Added ignore rules and staged index-only removal of the tracked runtime/index/coverage artifacts; every local file remains on disk.
- Normalized `go.mod` and `go.sum` with `go mod tidy`.
- Added Windows/Linux CI and deterministic Windows amd64, Linux amd64, and macOS arm64 release builds with SHA-256 checksums.
- Added isolated path helper tests and multi-provider root help coverage without changing provider implementation files.
- Preserved the current README and appended development/release guidance; synchronized legacy TODO, test, and acceptance status.
- Verified `go mod tidy -diff`, `go vet ./...`, and `go test ./... -count=1 -cover`; all 13 packages pass and `internal/app` coverage increased to 59.5%.
- Built and validated PE, ELF, and Mach-O release binaries locally.

Remaining validation: authenticated browser E2E is intentionally outside this repository-only PR.
