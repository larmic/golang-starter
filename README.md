# golang-starter

[![License](https://img.shields.io/badge/License-Apache%202.0-blue.svg)](https://opensource.org/licenses/Apache-2.0)
[![CI](https://github.com/larmic/golang-starter/actions/workflows/ci.yml/badge.svg)](https://github.com/larmic/golang-starter/actions/workflows/ci.yml)
[![Docker Hub image size](https://img.shields.io/docker/image-size/larmic/golang-starter-example?label=dockerhub)](https://hub.docker.com/r/larmic/golang-starter-example)
[![Docker Hub version](https://img.shields.io/docker/v/larmic/golang-starter-example?sort=semver)](https://hub.docker.com/r/larmic/golang-starter-example/tags)

A small, dependency-free Go HTTP service meant as a blueprint for new Go tools. It shows how
[Go](https://go.dev/), [Docker](https://www.docker.com/), [GitHub Actions](https://github.com/features/actions)
and [Renovate](https://docs.renovatebot.com/) work together: every change is linted, tested and scanned, and a
small multi-arch image is pushed to [Docker Hub](https://hub.docker.com/).

## What's inside

* Go standard library only: `net/http` routing, `log/slog` JSON logging, graceful shutdown, server and client timeouts
* Example endpoints with table-driven `httptest` tests
* Multi-stage [Dockerfile](Dockerfile): cross-compiles natively for `linux/amd64`, `linux/arm64` and `linux/arm/v7`,
  runs on [distroless](https://github.com/GoogleContainerTools/distroless) `static:nonroot` (~16 MB)
* One [CI workflow](.github/workflows/ci.yml): golangci-lint, `go test -race`, govulncheck, Docker build on every PR,
  push with SBOM and provenance on `main` and on version tags
* [Renovate](renovate.json): grouped updates, non-major updates are merged automatically once CI is green

## Endpoints

| Method | Path                    | Description                                                         |
|--------|-------------------------|---------------------------------------------------------------------|
| GET    | `/api` (also `/`, `/api/`) | The [OpenAPI spec](api/open-api-3.yaml) with the build version   |
| GET    | `/api/external`         | Calls `EXTERNAL_URL` and returns its JSON (`502` if it fails)       |
| GET    | `/healthz`              | Liveness probe, returns `204`                                       |

## Configuration

| Variable              | Default | Description                                   |
|-----------------------|---------|-----------------------------------------------|
| `EXTERNAL_URL`        | –       | **Required.** URL called by `/api/external`   |
| `ADDR`                | `:8080` | Listen address                                |
| `HTTP_CLIENT_TIMEOUT` | `5s`    | Timeout for calls to `EXTERNAL_URL`           |
| `LOG_LEVEL`           | `info`  | `debug`, `info`, `warn` or `error`            |

## Local development

Requirements: [Go](https://go.dev/doc/install) (version from [go.mod](go.mod)), optionally
[Docker](https://docs.docker.com/engine/install/) and [golangci-lint](https://golangci-lint.run/welcome/install/).

```sh
make              # list all targets
make go-test      # run tests with the race detector
make lint         # run golangci-lint
make go-run       # run locally against https://catfact.ninja/fact
make docker-build docker-run

curl localhost:8080/api/external
curl localhost:8080/api
curl -i localhost:8080/healthz
```

## Use as a template

1. Create your repository with **Use this template** on GitHub, or with
   [gonew](https://go.dev/blog/gonew):
   `go run golang.org/x/tools/cmd/gonew@latest github.com/larmic/golang-starter github.com/<you>/<app>`
2. Change the module path in [go.mod](go.mod) and the imports (gonew does this for you).
3. Change `IMAGE_NAME` in [ci.yml](.github/workflows/ci.yml) and the [Makefile](Makefile), the title and
   contact in the [OpenAPI spec](api/open-api-3.yaml), `assignees` in [renovate.json](renovate.json) and the badges above.
4. Add the repository secrets `DOCKER_USERNAME` and `DOCKER_PASSWORD` (Settings → Secrets and variables → Actions).
   Use a [Docker Hub access token](https://docs.docker.com/security/for-developers/access-tokens/) as password.
5. Install the [Renovate GitHub App](https://github.com/apps/renovate) for the repository.
6. Protect `main` with a ruleset and enable Settings → General → **Allow auto-merge**
   (see [Guardrails](#guardrails-for-humans-and-ai-agents)).
7. Replace `@larmic` in [CODEOWNERS](.github/CODEOWNERS) with your GitHub user.
8. Replace the example endpoints with your own code.

## Guardrails for humans and AI agents

The repository is set up so that neither a person nor an AI agent can break `main` unnoticed:

| Guard                         | Where                                     | Catches                                              |
|-------------------------------|-------------------------------------------|------------------------------------------------------|
| `go mod tidy -diff`           | CI `test`, `make check`                   | Untidy or manually edited `go.mod`                   |
| golangci-lint v2              | CI `test`, `make check`                   | Bugs, unhandled errors, insecure code, formatting    |
| Race tests + coverage ≥ 80 %  | CI `test`, `make check`                   | Regressions, data races, untested code               |
| Spec contract test            | `spec_test.go`                            | Spec documents an operation that is not routed       |
| govulncheck                   | CI `test`                                 | Known vulnerabilities in reachable code              |
| Container smoke test          | CI `docker`                               | Image does not start, wrong version, crash on errors |
| Multi-arch build on every PR  | CI `docker`                               | Broken Dockerfile or cross-compile                   |
| CODEOWNERS                    | [.github/CODEOWNERS](.github/CODEOWNERS)  | Weakening tests, lint rules, CI or agent rules       |
| [AGENTS.md](AGENTS.md)        | read by AI agents (`CLAUDE.md` imports it) | Tells agents how to verify and what not to touch     |

CI alone does not stop anything from reaching `main`. Configure a ruleset for `main`
(Settings → Rules → Rulesets → New branch ruleset):

- **Require a pull request before merging**, with **Require review from Code Owners**
- **Require status checks to pass**: `test` and `docker`, with **Require branches to be up to date**
- **Block force pushes** and **Restrict deletions**
- Bypass list: *Repository admin*, mode *For pull requests only*. As a single maintainer you cannot approve your
  own PRs, so this lets you merge your own changes to protected paths through a PR while an agent working with its
  own account (for example a GitHub App) still needs your review.

Renovate PRs that only touch `go.mod`, `Dockerfile` or digests are merged automatically when green. GitHub Actions
updates touch `.github/` and therefore wait for your review.

No guard proves that a change is *correct*. Review what an agent built, especially new tests.

## Releases and image tags

The version comes from git, there is no version file:

| Event               | Image tags                       | Version in `/api` |
|---------------------|----------------------------------|-------------------|
| Pull request        | built, not pushed                | –                 |
| Push to `main`      | `latest`, `sha-<short>`          | `latest`          |
| Tag `v1.2.3`        | `1.2.3`, `1.2`, `sha-<short>`    | `1.2.3`           |

Create a release with `git tag v1.2.3 && git push origin v1.2.3`.

## Dependency updates

Renovate opens grouped PRs (Go modules, Go toolchain + `golang` image, GitHub Actions + golangci-lint), waits 3 days after a release
(`minimumReleaseAge`) and merges `minor`, `patch` and digest updates automatically once CI is green. Major updates
and GitHub Actions updates wait for review. Open updates are listed in the Dependency Dashboard issue.

## Upgrade paths

Deliberately not included to keep the starter lean: OpenTelemetry, OpenAPI code generation
([oapi-codegen](https://github.com/oapi-codegen/oapi-codegen)), Testcontainers, devcontainer,
[GoReleaser](https://goreleaser.com/) for CLI binaries. See [Organizing a Go module](https://go.dev/doc/modules/layout)
for layout guidance.
