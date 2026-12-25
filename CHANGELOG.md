# Changelog

All notable changes to this project are documented here.
Format: Keep a Changelog. Versioning: Semantic Versioning.
## [2.0.1] - 2026-12-25

### Fixed
- Update dependency gallery-dl to v1.32.23 (#198) (deps)

### Documentation
- Add the website with the documentation for 1.0 and 2.0
- Show the website's own error page

### CI
- Run the check once per commit
- Build, check and deploy the website
- Push patch releases with the release bot's deploy key
## [2.0.0] - 2026-12-13

### Fixed
- **BREAKING** Limit gallery-dl configs from the web to checked options (security)
- Only fetch source addresses with one possible host (security)
- Keep the Bluesky session on Bluesky (security)
- Keep logins out of stored error messages (security)
- Forbid framing, opaque origins and cross-site zip requests (security)

### Build
- Check option names of the pinned gallery-dl
## [1.0.9] - 2026-12-08

### Fixed
- Update dependency gallery-dl to v1.32.22 (#161) (deps)
## [1.0.8] - 2026-12-05

### Fixed
- Update module modernc.org/sqlite to v1.63.0 (#139) (deps)
- Update module github.com/pressly/goose/v3 to v3.30.2 (#143) (deps)
- Update module github.com/go-sql-driver/mysql to v1.11.0 (#147) (deps)
- Bump cross-spawn to 7.1.2 and minimatch to 11.0.10 (#155) (deps)
- Update module modernc.org/sqlite to v1.64.0 (#151) (deps)
- Update ffmpeg apk package to v8.1.4-r0 (#148) (deps)
## [1.0.7] - 2026-11-24

### Fixed
- Update module github.com/go-sql-driver/mysql to v1.10.2 (#127) (deps)
- Update dependency gallery-dl to v1.32.21 (#136) (deps)
## [1.0.6] - 2026-11-20

### Fixed
- Update module modernc.org/sqlite to v1.61.1 (#96) (deps)
- Update module modernc.org/sqlite to v1.62.0 (deps)
- Update module github.com/pressly/goose/v3 to v3.30.0 (#111) (deps)
- Update module github.com/jackc/pgx/v5 to v5.13.0 (#116) (deps)
- Update module github.com/pressly/goose/v3 to v3.30.1 (deps)
- Update dependency gallery-dl to v1.32.20 (#122) (deps)
## [1.0.5] - 2026-11-04

### Fixed
- Update module github.com/jackc/pgx/v5 to v5.12.0 (#94) (deps)
- Update dependency gallery-dl to v1.32.19 (#95) (deps)
## [1.0.4] - 2026-11-01

### Fixed
- Update dependency gallery-dl to v1.32.18 (#86) (deps)

### CI
- Release only after check and Docker pass on the commit
## [1.0.3] - 2026-11-01

### Fixed
- Finish the SvelteKit 3 migration (frontend)
- Update module modernc.org/sqlite to v1.61.0 (deps)

### Build
- Let Renovate bump gallery-dl and ffmpeg in the image

### CI
- Cut a patch release when gallery-dl or ffmpeg is bumped
## [1.0.2] - 2026-10-19

### Changed
- Make golangci-lint pass

### Documentation
- Architecture overview, contributing guide, updated dev commands

### Build
- Adopt fleetlint with a task-runner contract, hooks and hardened CI
- Tidy go.sum and keep node_modules out of the Go module
- Add eslint, prettier and svelte-check; format and fix findings (frontend)
- Pin the Go toolchain to the patched 1.26.x release
## [1.0.0] - 2026-07-09

### Guard
- Accept origins from allowed hosts (host-rewriting proxies)
