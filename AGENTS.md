# AGENTS.md

Instructions for coding agents working on this repository.

## Commands

- `just check`: gofmt, go vet, staticcheck, race tests, govulncheck. Run it
  before and after a change; a change is done when it passes.
- `just check-ci`: what CI runs (adds `go mod tidy -diff` and a 10s fuzz
  pass of `FuzzNormalize`).
- `just docs`: serve the documentation site; `just docs-build` builds it.
- `just fuzz <target> <time>`, `just bench`.

## Layout

- `suppression.go`: package doc, `Config`, `List`, `New`, `Check`,
  `Suppress` and its merge rule, `Revoke`, `Forget`, `Records`, `Status`,
  `Request`, `Decision`.
- `record.go`: `Record`, `Key`, `Reason`, the reserved scope values
  (`Global`, `AllMail`, `AllMarketing`) and their validation.
- `address.go`: `Normalize`, the recipient key.
- `store.go`: the `Store` contract.
- `errors.go`: the sentinel errors.
- `memory/`: the in-memory reference store.
- `storetest/`: contract tests for any `Store`; `memory` runs them.
- `docs/`: the documentation site, published to GitHub Pages by
  `.github/workflows/docs.yml`. It is a Hugo module with its own `go.mod`
  that imports `github.com/afluem/hugo-template`. The site holds only
  `hugo.yaml` and `content/`. Update the template with
  `go run github.com/gohugoio/hugo@v0.170.1 mod get -u` in `docs/`.
- `release-please-config.json`, `.release-please-manifest.json` and
  `CHANGELOG.md` (written by the first release): the release state.
- `research/`: local research notes and the design record, git-ignored.

## Rules

- Commit titles are Conventional Commits (`<type>(<scope>): <summary>`,
  lowercase summary, at most 80 characters) and choose the next release
  version through release-please; CI runs `just commit-check` and
  `just title-check`. Never edit `CHANGELOG.md` or
  `.release-please-manifest.json` by hand.
- Dependencies: `golang.org/x/net` (`idna`) and `golang.org/x/text`
  (`unicode/norm`) only. Add no other.
- `StatusNotSuppressed` is returned only with a nil error. A store error,
  a done context or an invalid stored record gives `StatusUnknown`, or
  `StatusSuppressed` when a valid record applies. `TestFailuresAreNeverNotSuppressed`
  enforces it.
- `Normalize` never changes the local part except quoting and NFC: no case
  folding, dot removal or `+` stripping. `TestNormalizeKeepsDistinctRecipientsApart`
  enforces it.
- A record applies only in its tenant or `Global`; `Global` is never
  implied by an empty tenant. `Revoke` changes exactly one key.
- The merge in `Suppress` only extends suppression and ignores facts at or
  before a revocation; `TestSuppressOrderIndependent` checks that every
  order of the same facts gives the same record.
- The package starts no goroutine, does no I/O except through the `Store`,
  and logs nothing. Error messages never contain a recipient address.
- Tests use a fixed clock (`Config.Now`), never sleep, and use reserved
  names (`example.com`, `example.org`, `.example`).
