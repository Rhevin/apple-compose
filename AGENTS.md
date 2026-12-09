# AGENTS.md — apple-compose

Docker Compose CLI for Apple container CLI. macOS 26+, arm64. Shells out to `container` (like docker compose → dockerd); requires `container system start`.

## Scope
- CLI only: no daemon of its own, no Docker socket shim, no Kubernetes
- Pull-only: `build:` is warned and skipped

## Architecture
```
cmd/ → internal/compose (Load, TopologicalOrder) → internal/backend → container CLI
```

## Key files
| File | Purpose |
|---|---|
| `cmd/root.go` | Global flags, `loadProject()`, CLI version check, completions |
| `cmd/up.go` | `depends_on` waits, `--force-recreate`, `--remove-orphans` |
| `cmd/util.go` | `serviceNotFound`, `topologicalOrder`, `stopOptionsForService` |
| `internal/compose/loader.go` | Multi-file `-f` merge via compose-go |
| `internal/backend/apple.go` | `RunArgs`, `Up`, `Down`, `PS`, container JSON |
| `internal/backend/config.go` | Config-hash labels for drift detection |
| `internal/backend/healthcheck.go` | `healthcheck` + `depends_on` condition polling |
| `internal/backend/hosts.go` | Peer `/etc/hosts`: writable mount at boot, `SyncHosts` updates in place |
| `internal/backend/volumes.go` | Postgres/mysql virtiofs workarounds (`PrepareService`) |
| `internal/backend/unsupported.go` | Warn on unsupported compose keys |
| `internal/backend/version.go` | Warn if container CLI < 1.0.0 |

## Conventions
- Container: `{project}-{service}` · Network: `{project}_default`
- Volumes: `~/.apple-compose/volumes/{project}/{volume}/`
- Hosts files: `~/.apple-compose/hosts/{project}/{service}/hosts`
- Labels: `com.apple-compose.project`, `com.apple-compose.service`, `com.apple-compose.config-hash`, `com.apple-compose.oneoff` (run containers)
- Always `loadProject()` in cmd/ — never `compose.Load()` directly
- Commands not needing compose file: `resolveProjectName()` + `resolveTargets()`
- `RunArgs` expects `PrepareService()` first for DB volume workarounds

## Adding a command
1. Create `cmd/<name>.go`
2. Needs compose → `loadProject()` · Only project name → `resolveProjectName()`
3. Command with its own flags (exec/run) → `SetInterspersed(false)`
4. Register in `cmd/root.go` `init()`
5. Add tests

## Constraints
- `build:` key → warn + skip (pull-only)
- `restart:` → unsupported key warning (no `--restart` in Apple CLI)
- Named volumes + virtiofs → `chown` fails → `PrepareService` auto-sets `PGDATA` for postgres
- `up` idempotent: skip running; recreate on config-hash drift or `--force-recreate`
- DNS: rw mount of `~/.apple-compose/hosts/<project>/<service>/hosts` on `/etc/hosts`; `SyncHosts` rewrites it via `container exec` after up/start/restart (IPs change on every start). Never recreate to refresh hosts
- JSON (container 1.0.0+): `status.state`, `status.networks`, `configuration.publishedPorts`
- Compose mapped in `RunArgs`: env (env_file is merged by compose-go; `up`/`run` pass values via a 0600 temp `--env-file`), entrypoint, user, workdir, caps, tmpfs, read_only, ulimits, init, shm_size, deploy.resources.limits, platform, dns, dns_search, dns_opt
- Registry `--scheme`: `http` or `https` only (container CLI 1.3.0 removed `auto`; default is https)
- Stop: `stop_signal` / `stop_grace_period` → `container stop --signal` / `--time`
- Network create: errors returned with CLI output; callers warn and continue

## Apple container CLI
**Use:** `run`, `stop`, `start`, `delete`, `list`, `logs`, `exec`, `copy`, `kill`, `stats`, `image pull`, `network create/delete/list`, `registry login/logout`

**Do NOT call:** `pause`, `unpause`, `wait`, `commit`, `image push`, `top`, `restart` (use stop+start), `run --restart`

## Tests
```sh
make test               # unit, no CLI needed
make test-integration   # real containers, needs: container system start
make fmt                # gofmt + goimports — run before every commit
```

Sample stack: `testdata/docker-compose.yml` (nginx + postgres + redis, project `apple-compose`).

## PRs
1 commit per PR. Branch `<type>/<desc>`. Title `<type>: <subject>` ≤72 chars. Run `make fmt` first.

## Build
```sh
make build · make install · make release-dry
./apple-compose -f testdata/docker-compose.yml up --dry-run
```
