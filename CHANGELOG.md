# Changelog

All notable changes are recorded here. The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and the project uses [Semantic Versioning](https://semver.org/) once a first version is tagged (see `CONTRIBUTING.md`).

## [Unreleased]

### Added
- MCP tool `memory_scope_create`: a principal with a cascading maintainer grant on a scope can create a child scope under it, so an agent can give a new project or channel its own scope without the operator CLI. An existing scope is returned with `created: false`, and the tool is rate-limited per principal ([decision](docs/decisions/mcp-scope-creation.md)).
- Sequenced search performance implementation prompts (`prompts/08`–`11`) for provider reliability and measurement, query embedding caching, overlapping keyword retrieval, and a query-provider circuit breaker. Enhancements are planned, not implemented.
- Experience loop roadmap (`docs/roadmap/experience-loop/`): a proposal and staged build prompts for session capture, curator proposals, skills, CLI and wiki views, and standards-api integration, all behind the existing scope, RLS and approval guarantees. Nothing is implemented yet.
- Stash added to the landscape review.
- Screenshot walkthrough of a synthetic MCP and portal test drive, illustrated README and portal guide, and `make docs-screenshots` to regenerate captures against a disposable test database.
- Per-revision MCP client attribution, OAuth application and PAT audit references, and a maintainer audit page with actor, client, action, outcome, target, and date filters.
- Branded public homepage with agent setup instructions for Codex and Claude Code, deployment-aware authentication guidance, and portal links.

### Changed
- Go toolchain and build image bumped from 1.27.3 to 1.27.4.
- Dependencies updated for security advisories: `go-jose/v4` 4.1.4 → 4.1.6 (GHSA-mgcc-cww5-fp2q JWK RSA DoS, GHSA-vvm8-gf78-28g4 and GHSA-4w3g-jfj2-cw2q panics), `go-chi/chi/v5` 5.3.2 → 5.4.0 (GHSA-j6qf-3m9c-vwj3; indirect through `zitadel/oidc`, and Team Memory does not call `ClientIPFromXFF`), and the e2e `@playwright/test` 1.55.0 → 1.55.1 (GHSA-7mvr-c777-76hp, unverified browser downloads; development only).
- Refreshed portal and OAuth consent styling with responsive layouts and shared branding.

### Fixed
- OAuth sign-in: an authorization request is now bound to the browser that opened `/oauth/authorize`, by a cookie whose hash is stored with the request and checked on the consent page, on its submission, on the upstream callback and before a code is issued. Before, anyone who started a request and had a signed-in user approve its login link could collect the code from `/oauth/authorize/callback?id=…` and sign in as that user. A request also yields one code only, including after that code was redeemed or burned, and the authorize callback accepts only `GET` and is rate-limited like the other sign-in endpoints. Migration `00009` adds two columns; sign-ins in flight during the upgrade must be restarted.
- The MCP endpoint refuses JSON-RPC batches (an array body) with 400. The request limit counts HTTP requests, and the SDK still runs a batch for clients on a protocol version older than 2025-06-18, so one request could carry hundreds of tool calls past the per-principal limit.
- A refused call can no longer write an audit row of the caller's choosing in size. A scope reference that is longer than the longest possible path (1,023 characters), or that is neither a scope id nor a path of slugs separated by `/`, is now `invalid_argument` before it is looked up, and the audit writer caps the target it stores at 1,023 bytes. Before, `memory_create` or `memory_scope_create` with a very long `scope` or `parent` left an append-only row holding all of it, and a reference containing a NUL byte returned `internal`.
- Client attribution now falls back to the HTTP `User-Agent` (labelled "HTTP user agent") when an MCP client sends no `clientInfo`, which stateless serving otherwise loses for 2025-11-25 clients.
- Helm ingress now routes the public homepage and welcome page assets, using an exact root route to avoid exposing operational endpoints.
- Search now preserves the Include overridden checkbox after submitting filters.
- Release workflow: the image is now also tagged with the version without the `v` (for example `0.1.1`), which is the tag the Helm chart deploys by default.
- Release workflow: the image is built with `VERSION`, so `team-memory version` reports the release instead of `0.0.0-dev`.
- Release workflow: the image is built for `linux/amd64` and `linux/arm64` (0.1.0 was amd64 only).

## [0.1.0] - 2026-10-23

First tagged release of a personal proof of concept. Built in stages; see `docs/handoff/` for what each stage delivered.

### Known issues
- The chart's default image tag, `0.1.0`, was not published; install with `--set image.tag=v0.1.0`. The image reports version `0.0.0-dev` and is amd64 only. Fixed in the next release.

### Security
- Built with Go 1.27.3, which fixes GO-2026-6809 in `crypto/x509`.

### Changed
- Positioned as a personal proof of concept: no external security review or real-project pilot is planned (README, SECURITY.md, release checklist).
- README reorganized; setup docs corrected against the code.

### Added
- Per-revision MCP client attribution, OAuth application and PAT audit references, and a maintainer audit page with actor, client, action, outcome, target, and date filters.
- Isolated local Docker app/database stack and reproducible setup, Codex connection, testing and shutdown instructions.
- Helm chart schema, icon and metadata; tag-triggered release workflow for the image and chart.
- CONTRIBUTING, CODE_OF_CONDUCT, SECURITY, NOTICE, issue and PR templates, client setup docs, release checklist (stage 07).
- Memory engine with immutable revisions, hierarchical scopes and downward-only inheritance (stage 01).
- Hybrid full-text and vector retrieval with durable embedding jobs (stage 02).
- OAuth 2.1 authorization-server facade with upstream OIDC, plus personal access tokens (stage 03).
- Row-level security, revision-bound review and promotion, audit log (stage 04).
- Web portal for browsing, searching, reviewing and promoting memories (stage 05).
- One-way git mirror, Helm chart, pgBackRest backups, metrics and tracing, runbooks (stage 06).
