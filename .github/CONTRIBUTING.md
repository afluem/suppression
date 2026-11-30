# Contributing

The most useful report is a decision that does not match the documented
rules: a check that returned `not_suppressed` while a record should have
applied, a record that applied outside its tenant or topic, an address that
normalized to someone else's key, or a revocation that touched another
record. Please include the records (`json.Marshal` of each, with the
address replaced by a reserved one such as `ana@example.com`), the request,
the decision, and what you expected.

## Scope

suppression stores suppression records through a caller's store and
decides whether they apply to a message. Bounce parsing, webhook handling,
event counting, provider synchronization, caching and database adapters
belong to the systems that use it. New public API needs a concrete use case
in the pull request.

## Development

Requirements: Go 1.26 or later and [just](https://github.com/casey/just).

```
just           # list recipes
just check     # gofmt, go vet, staticcheck, race tests, govulncheck
just check-ci  # check plus go mod tidy and a fuzz pass, as CI runs it
just fuzz      # fuzz Normalize (default 60s)
just bench     # benchmarks
just docs      # serve the documentation site at http://localhost:1313/suppression/
```

The documentation site lives in `docs/`, built on
[hugo-template](https://afluem.github.io/hugo-template/). Pages are
Markdown under `docs/content/`, and merging to `main` publishes them to
GitHub Pages.

Coding agents: see [AGENTS.md](../AGENTS.md).

## Pull requests

- One change per pull request.
- A title in [Conventional Commits](https://www.conventionalcommits.org/en/v1.0.0/)
  form, for example `fix: keep the later expiry when merging records`.
- A test that fails without the change.
- The README, the docs or the godoc updated in the same pull request when
  behavior changes.

## Releases

Releases are automated with [release-please](https://github.com/googleapis/release-please).
Every push to `main` updates a release pull request that holds the next
version and its `CHANGELOG.md` section, both computed from the commit
titles since the last release:

- `feat` raises the minor version, `fix` and `perf` the patch version;
- before 1.0, a breaking change (`!` after the type) raises the minor
  version and is listed under Breaking changes;
- `docs`, `build`, `ci`, `chore`, `refactor` and `test` release nothing and
  stay out of the changelog.

Merging the release pull request tags the version and publishes its GitHub
release. The tag is the release: suppression is a library and ships no
binaries. A tagged version cannot be changed afterwards, because the Go
module proxy keeps it; a mistake is fixed by a new version, and a broken
one is marked with a `retract` directive in `go.mod`.

Until v1.0, a minor version may change the API.
