Automated publishing to GitHub and Go proxy

Repo: `github.com/dhaval635/sport-shared` ([link](https://github.com/dhaval635/sport-shared.git))

Branch strategy
- Default branch: `master` (or `main`).
- Work in feature branches; merge via PR.

What happens on merge to default branch
- CI (`.github/workflows/ci.yml`) runs: tidy, lint, build, test.
- Release (`.github/workflows/release.yml`) creates or updates a GitHub Release and tag using release-please.
- The semantic tag (e.g., `v0.1.1`) is pushed to GitHub, which Go proxy indexes automatically.

How to cut a release
- Conventional commit messages recommended: `feat: ...`, `fix: ...`.
- On merge, release-please will open/merge a Release PR and create a tag.
- Alternatively, tag manually: `git tag v0.1.1 && git push origin v0.1.1`.

Consume in microservices
```bash
go get github.com/dhaval635/sport-shared@v0.1.1
```

Local development without publishing yet
```go
// in microservice go.mod
replace github.com/dhaval635/sport-shared => ../shared
```

Versioning policy
- PATCH: bugfixes (backward compatible)
- MINOR: new features (backward compatible)
- MAJOR: breaking changes (rename types/APIs)

Security
- For private repos, set GOPRIVATE and SSH auth.


